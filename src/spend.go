// Package wallet models only the local, already-authorized spend boundary.
package wallet

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	ErrInvalid   = errors.New("invalid spend")
	ErrKeyReuse  = errors.New("request key reused with different terms")
	ErrAdmission = errors.New("market or reservation no longer valid")
)

// Grant is a synthetic verified reservation, not a client assertion.
type Grant struct {
	Reservation, Market, Selection string
	Version, OddsMilli             int64
	Expires                        time.Time
}

// Owner comes from the authenticated principal. Intent IDs are globally unique.
type Spend struct {
	Owner, Operation, Key, Intent, Currency string
	Minor                                   int64
	Grant                                   Grant // absent for a withdrawal hold
}

type Result struct {
	ID       int64 // stable request ID; also bet or hold ID on acceptance
	Accepted bool
}

func Execute(ctx context.Context, conn *pgx.Conn, s Spend) (Result, error) {
	if s.Owner == "" || s.Key == "" || s.Intent == "" || s.Currency != "MXN" || s.Minor <= 0 {
		return Result{}, ErrInvalid
	}
	g := s.Grant
	switch s.Operation {
	case "stake":
		if g.Reservation == "" || g.Market == "" || g.Selection == "" || g.Version <= 0 || g.OddsMilli <= 1000 || g.Expires.IsZero() {
			return Result{}, ErrInvalid
		}
	case "hold":
		if g != (Grant{}) {
			return Result{}, ErrInvalid
		}
	default:
		return Result{}, ErrInvalid
	}

	var result Result
	err := pgx.BeginTxFunc(ctx, conn, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var err error
		result, err = apply(ctx, tx, s)
		return err
	})
	if err != nil {
		// A lost COMMIT response is not a decline. Resolve with the same key.
		return Result{}, err
	}
	return result, nil
}

// apply leaves commit to its caller. All SQL runs on the same connection.
func apply(ctx context.Context, tx pgx.Tx, s Spend) (Result, error) {
	var r Result
	args := []any{s.Owner, s.Operation, s.Key, s}
	err := tx.QueryRow(ctx, `INSERT INTO requests(owner_id,operation,request_key,terms)
        VALUES ($1,$2,$3,$4) ON CONFLICT (owner_id,operation,request_key)
        DO NOTHING RETURNING id`, args...).Scan(&r.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		// A separate Read Committed statement sees the winning claim after a wait.
		var same bool
		err = tx.QueryRow(ctx, `SELECT id, accepted, terms = $4::jsonb FROM requests
            WHERE owner_id=$1 AND operation=$2 AND request_key=$3`, args...).Scan(&r.ID, &r.Accepted, &same)
		if err == nil && !same {
			return Result{}, ErrKeyReuse
		}
		return r, err
	}
	if err != nil {
		return Result{}, err
	}

	var seq int64
	err = tx.QueryRow(ctx, `UPDATE wallets
        SET available_minor=available_minor-$3, wallet_seq=wallet_seq+1
        WHERE owner_id=$1 AND currency=$2 AND status='ACTIVE' AND available_minor >= $3 AND $3 > 0
        RETURNING wallet_seq`, s.Owner, s.Currency, s.Minor).Scan(&seq)
	switch {
	case err == nil:
		if err = post(ctx, tx, s, r.ID, seq); err != nil {
			return Result{}, err
		}
		r.Accepted = true
	case errors.Is(err, pgx.ErrNoRows):
		// Save the generic decline, not a guessed reason.
	default:
		return Result{}, err
	}
	_, err = tx.Exec(ctx, `UPDATE requests SET accepted=$2 WHERE id=$1`, r.ID, r.Accepted)
	return r, err
}

func post(ctx context.Context, tx pgx.Tx, s Spend, id, seq int64) error {
	credit := "held"
	facts := []string{"WalletPostingRecorded", "WalletBalanceChanged", "WalletRefreshRequested"}
	if s.Operation == "stake" {
		g := s.Grant
		var open bool
		err := tx.QueryRow(ctx, `SELECT state='OPEN' AND opening_version=$2
            FROM market_gate WHERE market_id=$1 FOR SHARE`, g.Market, g.Version).Scan(&open)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !open) {
			return ErrAdmission
		}
		if err != nil {
			return err
		}
		// Sample database time after both wallet and market lock waits.
		var at time.Time
		if err = tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&at); err != nil {
			return err
		}
		if !at.Before(g.Expires) {
			return ErrAdmission
		}
		_, err = tx.Exec(ctx, `INSERT INTO bets(id,market_id,intent_id,reservation_id,admitted_at)
            VALUES ($1,$2,$3,$4,$5)`, id, g.Market, s.Intent, g.Reservation, at)
		if err != nil {
			return err
		}
		credit = "stakes"
		facts = append(facts, "BetAccepted")
	}

	_, err := tx.Exec(ctx, `INSERT INTO transfers(owner_id,currency,wallet_seq,request_id,debit,credit,amount_minor)
        VALUES ($1,$2,$3,$4,'available',$5,$6)`, s.Owner, s.Currency, seq, id, credit, s.Minor)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO outbox(request_id,fact) SELECT $1, unnest($2::text[])`, id, facts)
	return err
}
