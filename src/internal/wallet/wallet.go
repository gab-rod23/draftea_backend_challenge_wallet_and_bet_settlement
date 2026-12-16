// Package wallet implements the Apply use case of story H1.3:
// move money in one partition transaction, with idempotency.
package wallet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/gab-rod23/draftea-wallet/internal/wallet/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Operation is the kind of movement the client asks for.
type Operation string

const (
	OpDeposit Operation = "DEPOSIT" // house (deposits in transit) → user
	OpBet     Operation = "BET"     // user → house (bets in play)
)

// Business rejection: it is stored and repeated as-is on a retry.
const RejectInsufficientBalance = "INSUFFICIENT_BALANCE"

var ErrInvalidRequest = errors.New("invalid request")

// Request is what arrives from another module. Key is the idempotency key,
// for example "bet:{user}:{app code}".
type Request struct {
	Key       string
	UserID    string
	Operation Operation
	Amount    int64 // cents, always positive
	Reference string
}

// Response is what is returned and stored next to the key.
type Response struct {
	TransactionID string `json:"transaction_id,omitempty"`
	Balance       int64  `json:"balance"`
	Version       int64  `json:"version"`
	Rejection     string `json:"rejection,omitempty"`
}

// Wallet moves money in one partition.
type Wallet struct {
	pool    *pgxpool.Pool
	timeout time.Duration
	// beforeCommit lets the tests cause a crash right before the COMMIT.
	beforeCommit func(ctx context.Context, tx pgx.Tx) error
}

func New(pool *pgxpool.Pool) *Wallet {
	return &Wallet{pool: pool, timeout: 5 * time.Second}
}

// CreateAccount opens a user's account with a zero balance.
func (w *Wallet) CreateAccount(ctx context.Context, userID string) error {
	_, err := w.pool.Exec(ctx,
		`INSERT INTO accounts (user_id, type, balance, version) VALUES ($1, 'USER', 0, 0)`, userID)
	return err
}

// Apply runs the request exactly once, even if it arrives repeated or in parallel.
func (w *Wallet) Apply(ctx context.Context, r Request) (Response, error) {
	if r.Key == "" || r.UserID == "" || r.Amount <= 0 ||
		(r.Operation != OpDeposit && r.Operation != OpBet) {
		return Response{}, ErrInvalidRequest
	}
	ctx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()

	tx, err := w.pool.Begin(ctx)
	if err != nil {
		return Response{}, err
	}
	// If anything fails, everything is undone. After a COMMIT it does nothing, so its error is ignored.
	defer func() { _ = tx.Rollback(ctx) }()

	// 1. Lock the user's account: this serializes everything that touches their balance.
	var accountID string
	var balance, version int64
	err = tx.QueryRow(ctx,
		`SELECT id, balance, version FROM accounts
		 WHERE user_id = $1 AND type = 'USER' AND currency = 'MXN' FOR UPDATE`,
		r.UserID).Scan(&accountID, &balance, &version)
	if err != nil {
		return Response{}, fmt.Errorf("user account: %w", err)
	}

	// 2. Was this request already answered? Checked AFTER the lock: if two copies
	//    arrive together, the second waits for the first to commit and finds its
	//    response. Checking before, both saw "not found" and the second hit the
	//    unique key: the money stayed correct, but the retry got an error.
	if resp, ok, err := storedResponse(ctx, tx, r.Key); err != nil || ok {
		return resp, err
	}

	// 3. Validate and build the entries.
	var houseType string
	var userDelta int64
	switch r.Operation {
	case OpBet:
		if balance < r.Amount {
			resp := Response{Balance: balance, Version: version, Rejection: RejectInsufficientBalance}
			return resp, w.storeAndCommit(ctx, tx, r.Key, resp)
		}
		houseType, userDelta = "BETS_IN_PLAY", -r.Amount
	case OpDeposit:
		houseType, userDelta = "DEPOSITS_IN_TRANSIT", r.Amount
	}
	var houseAccount string
	if err := tx.QueryRow(ctx,
		`SELECT id FROM accounts WHERE type = $1 AND currency = 'MXN'`, houseType).Scan(&houseAccount); err != nil {
		return Response{}, fmt.Errorf("house account: %w", err)
	}
	entries := []domain.Entry{{AccountID: accountID, Amount: userDelta}, {AccountID: houseAccount, Amount: -userDelta}}
	if err := domain.ValidateTransaction(entries); err != nil {
		return Response{}, err
	}

	// 4. Insert the entries and update the balance copy. The house account is not
	//    updated (rule 8): its balance is computed by summing entries.
	var transactionID string
	if err := tx.QueryRow(ctx, `SELECT gen_random_uuid()::text`).Scan(&transactionID); err != nil {
		return Response{}, err
	}
	for _, e := range entries {
		if _, err := tx.Exec(ctx,
			`INSERT INTO entries (transaction_id, account_id, amount, type, reference) VALUES ($1, $2, $3, $4, $5)`,
			transactionID, e.AccountID, e.Amount, string(r.Operation), r.Reference); err != nil {
			return Response{}, err
		}
	}
	balance += userDelta
	version++
	if _, err := tx.Exec(ctx, `UPDATE accounts SET balance = $1, version = $2 WHERE id = $3`,
		balance, version, accountID); err != nil {
		return Response{}, err
	}

	// 5. Event in the outbox, in the same transaction (rule 6).
	payload, _ := json.Marshal(map[string]any{
		"user_id": r.UserID, "transaction_id": transactionID, "operation": r.Operation,
		"amount": r.Amount, "balance": balance, "sequence": version,
	})
	if _, err := tx.Exec(ctx,
		`INSERT INTO outbox (kafka_key, type, payload) VALUES ($1, 'BalanceChanged', $2)`,
		r.UserID, payload); err != nil {
		return Response{}, err
	}

	// 6. Store the key with the response and commit everything together (rule 4).
	resp := Response{TransactionID: transactionID, Balance: balance, Version: version}
	return resp, w.storeAndCommit(ctx, tx, r.Key, resp)
}

func storedResponse(ctx context.Context, tx pgx.Tx, key string) (Response, bool, error) {
	var raw []byte
	err := tx.QueryRow(ctx, `SELECT response FROM idempotency_keys WHERE key = $1`, key).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return Response{}, false, nil
	}
	if err != nil {
		return Response{}, false, err
	}
	var resp Response
	return resp, true, json.Unmarshal(raw, &resp)
}

func (w *Wallet) storeAndCommit(ctx context.Context, tx pgx.Tx, key string, resp Response) error {
	raw, _ := json.Marshal(resp)
	if _, err := tx.Exec(ctx, `INSERT INTO idempotency_keys (key, response) VALUES ($1, $2)`, key, raw); err != nil {
		return err
	}
	if w.beforeCommit != nil {
		if err := w.beforeCommit(ctx, tx); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
