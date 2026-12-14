package wallet

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

//go:embed schema.sql
var schema string

type fixture struct {
	t                    *testing.T
	ctx                  context.Context
	admin, first, second *pgx.Conn
	workers              sync.WaitGroup
	now                  time.Time
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func setup(t *testing.T) *fixture {
	t.Helper()
	port := os.Getenv("WALLET_TEST_PORT")
	if port == "" {
		t.Fatal("missing disposable PostgreSQL; run ./test.sh")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	connect := func() *pgx.Conn {
		c, err := pgx.Connect(ctx, fmt.Sprintf("postgres://postgres:%s@127.0.0.1:%s/postgres?sslmode=disable",
			os.Getenv("POSTGRES_PASSWORD"), port))
		must(t, err)
		t.Cleanup(func() { c.Close(context.Background()) })
		return c
	}

	// Every case (including repetitions) owns a new schema until Docker exits.
	f := &fixture{t: t, ctx: ctx, admin: connect(), first: connect(), second: connect()}
	// Even a failed assertion must not close a connection under a blocked query.
	t.Cleanup(f.workers.Wait)
	name := fmt.Sprintf("proof_%d", f.admin.PgConn().PID())
	f.exec("CREATE SCHEMA " + name + "; GRANT USAGE ON SCHEMA " + name + " TO poster; SET search_path TO " + name)
	f.exec(schema)
	f.exec(`
		INSERT INTO market_gate VALUES ('match', 'OPEN', 1);
		INSERT INTO wallets(owner_id, currency, available_minor, wallet_seq)
			VALUES ('A','MXN',10000,1), ('B','MXN',10000,1);
		INSERT INTO transfers(owner_id,currency,wallet_seq,debit,credit,amount_minor)
			SELECT owner_id,currency,1,'clearing','available',available_minor FROM wallets`)
	for _, c := range []*pgx.Conn{f.first, f.second} {
		_, err := c.Exec(ctx, "SET ROLE poster; SET search_path TO "+name)
		must(t, err)
	}
	must(t, f.admin.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&f.now))
	return f
}

func (f *fixture) exec(sql string) {
	f.t.Helper()
	_, err := f.admin.Exec(f.ctx, sql)
	must(f.t, err)
}

func (f *fixture) stake(key string, minor int64) Spend {
	return Spend{Owner: "A", Operation: "stake", Key: key, Intent: "intent-" + key, Currency: "MXN", Minor: minor,
		Grant: Grant{Reservation: "grant-" + key, Market: "match", Selection: "home",
			Version: 1, OddsMilli: 2000, Expires: f.now.Add(time.Minute)}}
}

func hold(key string, minor int64) Spend {
	return Spend{Owner: "A", Operation: "hold", Key: key, Intent: "intent-" + key, Currency: "MXN", Minor: minor}
}

func (f *fixture) begin(c *pgx.Conn) pgx.Tx {
	f.t.Helper()
	tx, err := c.BeginTx(f.ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	must(f.t, err)
	return tx
}

// Pause after the real posting SQL, but before COMMIT releases its locks.
func (f *fixture) pending(s Spend) (pgx.Tx, Result) {
	f.t.Helper()
	tx := f.begin(f.first)
	r, err := apply(f.ctx, tx, s)
	must(f.t, err)
	if !r.Accepted {
		f.t.Fatalf("expected pending acceptance, got %+v", r)
	}
	return tx, r
}

type outcome struct {
	result Result
	err    error
}

func (o outcome) want(t *testing.T, accepted bool) Result {
	t.Helper()
	must(t, o.err)
	if o.result.ID <= 0 || o.result.Accepted != accepted {
		t.Fatalf("expected accepted=%v with a saved ID, got %+v", accepted, o.result)
	}
	return o.result
}

func (f *fixture) submit(c *pgx.Conn, s Spend) outcome {
	r, err := Execute(f.ctx, c, s)
	return outcome{r, err}
}

func (f *fixture) contender(s Spend) <-chan outcome {
	done := make(chan outcome, 1)
	f.workers.Go(func() { done <- f.submit(f.second, s) })
	return done
}

// Observe the actual blocker, not merely the goroutine starting. Bound the
// observation even if a regression lets the other session finish immediately.
func (f *fixture) blocked() {
	f.t.Helper()
	ctx, cancel := context.WithTimeout(f.ctx, 3*time.Second)
	defer cancel()
	for {
		var waiting bool
		err := f.admin.QueryRow(ctx, "SELECT $1 = ANY(pg_blocking_pids($2))",
			f.first.PgConn().PID(), f.second.PgConn().PID()).Scan(&waiting)
		if err != nil {
			f.t.Fatalf("did not observe lock wait: %v", err)
		}
		if waiting {
			return
		}
	}
}

// Check the projection and the committed effects, not just the API response.
// Opening funds are sequence 1; only accepted spends may advance it.
func (f *fixture) check(owner string, balance int64, declines int, accepted ...Spend) {
	f.t.Helper()
	var available, seq int64
	var requests, rejected, transfers, bets, events int
	err := f.admin.QueryRow(f.ctx, `
		SELECT available_minor, wallet_seq,
			(SELECT count(*) FROM requests WHERE owner_id=$1),
			(SELECT count(*) FROM requests WHERE owner_id=$1 AND accepted IS FALSE),
			(SELECT count(*) FROM transfers WHERE owner_id=$1),
			(SELECT count(*) FROM bets JOIN requests USING(id) WHERE owner_id=$1),
			(SELECT count(*) FROM outbox o JOIN requests r ON r.id=o.request_id WHERE owner_id=$1)
		FROM wallets WHERE owner_id=$1 AND currency='MXN'`, owner).
		Scan(&available, &seq, &requests, &rejected, &transfers, &bets, &events)
	must(f.t, err)
	if rejected != declines {
		f.t.Fatalf("%s: got %d stored declines, want %d", owner, rejected, declines)
	}
	wantBets := 0
	for i, s := range accepted {
		credit := "held"
		if s.Operation == "stake" {
			credit = "stakes"
			wantBets++
		}
		var ok bool
		err := f.admin.QueryRow(f.ctx, `
			SELECT r.accepted AND r.terms=$2::jsonb AND x.owner_id=r.owner_id
				AND x.currency='MXN' AND x.debit='available' AND x.credit=$3
				AND x.amount_minor=$4 AND x.wallet_seq=$5
				AND (b.id IS NOT NULL) = (r.operation='stake')
			FROM requests r JOIN transfers x ON x.request_id=r.id LEFT JOIN bets b ON b.id=r.id
			WHERE r.owner_id=$1 AND r.operation=$6 AND r.request_key=$7`,
			owner, s, credit, s.Minor, i+2, s.Operation, s.Key).Scan(&ok)
		must(f.t, err)
		if !ok {
			f.t.Fatalf("incorrect posting for %s", s.Key)
		}
	}
	n := len(accepted)
	if available != balance || seq != int64(n+1) || requests != n+declines ||
		transfers != n+1 || bets != wantBets || events != 3*n+wantBets {
		f.t.Fatalf("%s: (balance seq requests transfers bets events) got (%d %d %d %d %d %d), want (%d %d %d %d %d %d)",
			owner, available, seq, requests, transfers, bets, events, balance, n+1, n+declines, n+1, wantBets, 3*n+wantBets)
	}
}
