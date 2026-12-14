package wallet

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func (f *fixture) race(first, second Spend, bothFit bool) {
	f.t.Helper()
	tx, winner := f.pending(first)
	done := f.contender(second)
	f.blocked()
	must(f.t, tx.Commit(f.ctx))
	other := (<-done).want(f.t, bothFit)
	if winner.ID == other.ID {
		f.t.Fatal("distinct requests shared an ID")
	}
	if bothFit {
		f.check("A", 2000, 0, first, second)
	} else {
		if replay := f.submit(f.first, second).want(f.t, false); replay != other {
			f.t.Fatal("decline was not replayed")
		}
		f.check("A", 2000, 1, first)
	}
}

// 1–3: force overlapping writes, including both possible winners for a hold.
func TestCompetingStakes(t *testing.T) {
	f := setup(t)
	f.race(f.stake("one", 8000), f.stake("two", 8000), false)
}

func TestBothStakesFit(t *testing.T) {
	f := setup(t)
	f.race(f.stake("one", 4000), f.stake("two", 4000), true)
}

func TestStakeVsWithdrawalHold(t *testing.T) {
	f := setup(t)
	f.race(f.stake("stake", 8000), hold("hold", 8000), false)
	f = setup(t)
	f.race(hold("hold", 8000), f.stake("stake", 8000), false)
}

func TestConcurrentDuplicate(t *testing.T) {
	f := setup(t)
	s := f.stake("same", 4000) // a second debit would fit
	tx, original := f.pending(s)
	done := f.contender(s)
	f.blocked()
	must(t, tx.Commit(f.ctx))
	if got := (<-done).want(t, true); got != original {
		t.Fatalf("duplicate returned %+v, want %+v", got, original)
	}
	f.check("A", 6000, 0, s)
}

// Wait for a database deadline, never use a delay to infer lock ordering.
func (f *fixture) expire(at time.Time) {
	f.t.Helper()
	var now time.Time
	must(f.t, f.admin.QueryRow(f.ctx, "SELECT clock_timestamp()").Scan(&now))
	if !now.Before(at) {
		f.t.Fatal("fixture missed the pre-expiry window")
	}
	for now.Before(at) {
		select {
		case <-time.After(at.Sub(now)):
		case <-f.ctx.Done():
			f.t.Fatal(f.ctx.Err())
		}
		must(f.t, f.admin.QueryRow(f.ctx, "SELECT clock_timestamp()").Scan(&now))
	}
}

func TestLostResponse(t *testing.T) {
	f := setup(t)
	s := f.stake("timeout", 4000)
	s.Grant.Expires = f.now.Add(time.Second)
	// Discard the reply. The caller only knows the original request.
	_, err := Execute(f.ctx, f.first, s)
	must(t, err)
	f.exec("UPDATE market_gate SET state='CLOSED'")
	f.expire(s.Grant.Expires)
	var betID int64
	must(t, f.admin.QueryRow(f.ctx, "SELECT id FROM bets WHERE intent_id=$1", s.Intent).Scan(&betID))
	if got := f.submit(f.second, s).want(t, true); got.ID != betID {
		t.Fatalf("retry returned %d, want bet %d", got.ID, betID)
	}
	f.check("A", 6000, 0, s)
}

func TestChangedAmount(t *testing.T) {
	f := setup(t)
	s := f.stake("same", 4000)
	f.submit(f.first, s).want(t, true)
	changed := s
	changed.Minor++
	if got := f.submit(f.second, changed); !errors.Is(got.err, ErrKeyReuse) || got.result != (Result{}) {
		t.Fatalf("expected key conflict, got %+v", got)
	}
	f.check("A", 6000, 0, s)
}

// Fail the terminal response update, after the bet, transfer and outbox writes.
func (f *fixture) failLate(s Spend) {
	f.t.Helper()
	f.exec("ALTER TABLE requests ADD CONSTRAINT fail_response CHECK (accepted IS NOT TRUE)")
	got := f.submit(f.first, s)
	var e *pgconn.PgError
	if !errors.As(got.err, &e) || e.Code != "23514" || e.ConstraintName != "fail_response" || got.result != (Result{}) {
		f.t.Fatalf("expected injected check violation, got %+v: %v", got.result, got.err)
	}
	f.exec("ALTER TABLE requests DROP CONSTRAINT fail_response")
}

func TestLateFailure(t *testing.T) {
	f := setup(t)
	f.failLate(f.stake("failed", 4000))
	f.check("A", 10000, 0)
}

func TestRetryAfterRollback(t *testing.T) {
	f := setup(t)
	s := f.stake("retry", 4000)
	f.failLate(s)
	r := f.submit(f.second, s).want(t, true)
	if replay := f.submit(f.first, s).want(t, true); replay != r {
		t.Fatalf("retry changed from %+v to %+v", r, replay)
	}
	f.check("A", 6000, 0, s)
}

func TestIndependentWallets(t *testing.T) {
	for _, commit := range []bool{true, false} {
		f := setup(t)
		a, otherA, b := f.stake("one", 8000), f.stake("two", 8000), f.stake("three", 8000)
		b.Owner = "B"
		tx, _ := f.pending(a)
		done := f.contender(otherA)
		f.blocked()
		// A's first transaction is still open when B commits on the same market.
		f.exec("SET ROLE poster")
		f.submit(f.admin, b).want(t, true)
		f.exec("RESET ROLE")
		f.check("B", 2000, 0, b)
		f.blocked()
		if commit {
			must(t, tx.Commit(f.ctx))
			(<-done).want(t, false)
			f.check("A", 2000, 1, a)
		} else {
			must(t, tx.Rollback(f.ctx))
			(<-done).want(t, true)
			f.check("A", 2000, 0, otherA)
		}
	}
}

func TestMarketClose(t *testing.T) {
	const closeSQL = "UPDATE market_gate SET state='CLOSED' WHERE market_id='match'"
	f := setup(t)
	s := f.stake("late", 4000)
	closeTx := f.begin(f.first)
	_, err := closeTx.Exec(f.ctx, closeSQL)
	must(t, err)
	done := f.contender(s)
	f.blocked()
	must(t, closeTx.Commit(f.ctx))
	if got := <-done; !errors.Is(got.err, ErrAdmission) {
		t.Fatalf("close first: %v", got.err)
	}
	f.exec("UPDATE market_gate SET state='OPEN', opening_version=2")
	if got := f.submit(f.first, s); !errors.Is(got.err, ErrAdmission) {
		t.Fatalf("old grant after reopen: %v", got.err)
	}
	f.check("A", 10000, 0)

	for _, commit := range []bool{true, false} {
		f := setup(t)
		s := f.stake("early", 4000)
		tx, r := f.pending(s)
		closed := make(chan error, 1)
		f.workers.Go(func() {
			_, err := f.second.Exec(f.ctx, closeSQL)
			closed <- err
		})
		f.blocked()
		var want []int64
		if commit {
			must(t, tx.Commit(f.ctx))
			want = []int64{r.ID}
		} else {
			must(t, tx.Rollback(f.ctx))
		}
		must(t, <-closed)
		var ids []int64
		must(t, f.admin.QueryRow(f.ctx, `SELECT ARRAY(SELECT id FROM bets WHERE market_id='match')
			FROM market_gate WHERE market_id='match' AND state='CLOSED'`).Scan(&ids))
		if !slices.Equal(ids, want) {
			t.Fatalf("post-close scan: got %v, want %v", ids, want)
		}
		if commit {
			f.check("A", 6000, 0, s)
		} else {
			f.check("A", 10000, 0)
		}
	}
}

func TestExpiryDuringWalletWait(t *testing.T) {
	f := setup(t)
	tx, _ := f.pending(f.stake("blocker", 1000))
	s := f.stake("expires", 4000)
	s.Grant.Expires = f.now.Add(time.Second)
	done := f.contender(s)
	f.blocked()
	f.expire(s.Grant.Expires)
	f.blocked()
	must(t, tx.Rollback(f.ctx))
	if got := <-done; !errors.Is(got.err, ErrAdmission) {
		t.Fatalf("expired: %v", got.err)
	}
	f.check("A", 10000, 0)
}

func TestInvalidSpend(t *testing.T) {
	f := setup(t)
	s := f.stake("bad", 4000)
	zero, negative, foreign, empty := s, s, s, s
	zero.Minor, negative.Minor, foreign.Currency, empty.Owner = 0, -1, "USD", ""
	for _, invalid := range []Spend{zero, negative, foreign, empty} {
		if got := f.submit(f.first, invalid); !errors.Is(got.err, ErrInvalid) {
			t.Fatalf("invalid %+v: got %v", invalid, got.err)
		}
	}
	missing := s
	missing.Owner = "missing"
	f.submit(f.first, missing).want(t, false)
	f.exec("UPDATE wallets SET status='FROZEN' WHERE owner_id='A'")
	f.submit(f.first, s).want(t, false)
	f.check("A", 10000, 1)
	f.check("B", 10000, 0)
}

func TestLedgerRebuild(t *testing.T) {
	f := setup(t)
	bet, withdrawal := f.stake("bet", 4000), hold("withdrawal", 1500)
	f.submit(f.first, bet).want(t, true)
	f.submit(f.second, withdrawal).want(t, true)
	f.submit(f.first, f.stake("over", 5000)).want(t, false)
	f.check("A", 4500, 1, bet, withdrawal)

	rows, err := f.admin.Query(f.ctx, `SELECT wallet_seq,debit,credit,amount_minor FROM transfers
		WHERE owner_id='A' AND currency='MXN' ORDER BY wallet_seq`)
	must(t, err)
	defer rows.Close()
	accounts := map[string]int64{}
	var seq int64
	for rows.Next() {
		var debit, credit string
		var n, amount int64
		must(t, rows.Scan(&n, &debit, &credit, &amount))
		seq++
		accounts[debit] -= amount
		accounts[credit] += amount
		if n != seq || accounts["available"] < 0 {
			t.Fatalf("invalid sequence %d: %v", n, accounts)
		}
	}
	must(t, rows.Err())
	if accounts["clearing"] != -10000 || accounts["available"] != 4500 ||
		accounts["stakes"] != 4000 || accounts["held"] != 1500 {
		t.Fatalf("unreconciled MXN accounts: %v", accounts)
	}
}

func TestOutboxFacts(t *testing.T) {
	f := setup(t)
	bet, h := f.stake("bet", 4000), hold("hold", 1500)
	f.failLate(bet)
	f.check("A", 10000, 0)
	for _, s := range []Spend{bet, h} {
		r := f.submit(f.first, s).want(t, true)
		f.submit(f.second, s).want(t, true)
		want := []string{"WalletBalanceChanged", "WalletPostingRecorded", "WalletRefreshRequested"}
		if s.Operation == "stake" {
			want = append([]string{"BetAccepted"}, want...)
		}
		var facts []string
		must(t, f.admin.QueryRow(f.ctx, `SELECT ARRAY(SELECT fact FROM outbox
			WHERE request_id=$1 ORDER BY fact)`, r.ID).Scan(&facts))
		if !slices.Equal(facts, want) {
			t.Fatalf("%s: got %v, want %v", s.Operation, facts, want)
		}
	}
	f.submit(f.first, f.stake("declined", 8000)).want(t, false)
	f.check("A", 4500, 1, bet, h)
}
