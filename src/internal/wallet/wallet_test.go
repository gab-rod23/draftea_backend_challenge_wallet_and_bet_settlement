package wallet

// Integration tests against a real PostgreSQL. Each test tries to break the balance
// and ends with reconciliation: if anything does not add up, it fails.
// Synchronization uses channels, never time.Sleep (working rules).

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/gab-rod23/draftea-wallet/migrations"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type env struct {
	w     *Wallet
	app   *pgxpool.Pool // connected with the application role
	admin *pgxpool.Pool
}

// newEnv empties the database, applies the migration and opens a pool with the app role.
func newEnv(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set: run with docker compose run --rm tests")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	sql, err := migrations.Files.ReadFile("001_wallet.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`+string(sql)); err != nil {
		t.Fatal(err)
	}

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 32
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		_, err := c.Exec(ctx, `SET ROLE wallet_app`)
		return err
	}
	app, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)

	e := &env{w: New(app), app: app, admin: admin}
	t.Cleanup(func() { e.reconcile(t) }) // every test ends by reconciling
	return e
}

func (e *env) reconcile(t *testing.T) {
	t.Helper()
	diffs, err := Reconcile(context.Background(), e.admin)
	if err != nil {
		t.Fatalf("reconciliation: %v", err)
	}
	if len(diffs) > 0 {
		t.Fatalf("reconciliation found %d mismatches:\n%s", len(diffs), strings.Join(diffs, "\n"))
	}
}

func (e *env) userWithBalance(t *testing.T, balance int64) string {
	t.Helper()
	ctx := context.Background()
	var id string
	if err := e.admin.QueryRow(ctx, `SELECT gen_random_uuid()::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := e.w.CreateAccount(ctx, id); err != nil {
		t.Fatal(err)
	}
	if balance > 0 {
		if _, err := e.w.Apply(ctx, Request{Key: "deposit:initial-" + id, UserID: id,
			Operation: OpDeposit, Amount: balance, Reference: "initial"}); err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func (e *env) balance(t *testing.T, userID string) int64 {
	t.Helper()
	var b int64
	if err := e.admin.QueryRow(context.Background(),
		`SELECT balance FROM accounts WHERE user_id = $1`, userID).Scan(&b); err != nil {
		t.Fatal(err)
	}
	return b
}

func (e *env) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.admin.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func firstError(errs []error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// inParallel launches n functions that all start at the same time (a channel barrier).
func inParallel(n int, f func(i int)) {
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			f(i)
		}(i)
	}
	close(start)
	wg.Wait()
}

// Criterion 2 of H1.3: 50 concurrent debits of $10 on $100 → exactly 10.
func TestH1_3_C2_FiftyConcurrentDebits(t *testing.T) {
	e := newEnv(t)
	user := e.userWithBalance(t, 100_00)

	var mu sync.Mutex
	accepted, rejected := 0, 0
	inParallel(50, func(i int) {
		r, err := e.w.Apply(context.Background(), Request{
			Key: fmt.Sprintf("bet:%s:%d", user, i), UserID: user,
			Operation: OpBet, Amount: 10_00, Reference: fmt.Sprintf("bet-%d", i)})
		mu.Lock()
		defer mu.Unlock()
		switch {
		case err != nil:
			t.Errorf("request %d: %v", i, err)
		case r.Rejection == RejectInsufficientBalance:
			rejected++
		default:
			accepted++
		}
	})

	if accepted != 10 || rejected != 40 {
		t.Fatalf("accepted=%d rejected=%d; want 10 and 40", accepted, rejected)
	}
	if b := e.balance(t, user); b != 0 {
		t.Fatalf("final balance %d; want 0", b)
	}
}

// Criterion 3 of H1.3: the same request twice, one after the other.
func TestH1_3_C3_SameRequestInSeries(t *testing.T) {
	e := newEnv(t)
	user := e.userWithBalance(t, 100_00)
	r := Request{Key: "bet:" + user + ":abc", UserID: user, Operation: OpBet, Amount: 30_00, Reference: "a1"}

	r1, err := e.w.Apply(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := e.w.Apply(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	if r1 != r2 {
		t.Fatalf("different responses: %+v and %+v", r1, r2)
	}
	if b := e.balance(t, user); b != 70_00 {
		t.Fatalf("balance %d; want 7000 (a single debit)", b)
	}
}

// The client times out and retries while the first request is still running:
// identical copies arrive at the same time. All must get the same response and move money once.
func TestSameRequestAtTheSameTime(t *testing.T) {
	e := newEnv(t)
	// Several rounds: in a single one, the first copy may finish before the others arrive.
	const rounds, n = 30, 20
	for round := 0; round < rounds; round++ {
		user := e.userWithBalance(t, 100_00)
		r := Request{Key: fmt.Sprintf("bet:%s:%d", user, round), UserID: user,
			Operation: OpBet, Amount: 30_00, Reference: "a1"}

		responses := make([]Response, n)
		errs := make([]error, n)
		inParallel(n, func(i int) {
			responses[i], errs[i] = e.w.Apply(context.Background(), r)
		})

		var first *Response
		for i := 0; i < n; i++ {
			if errs[i] != nil {
				t.Fatalf("round %d: a retry returned an error instead of the stored response: %v", round, errs[i])
			}
			if first == nil {
				first = &responses[i]
			} else if responses[i] != *first {
				t.Fatalf("round %d: different responses: %+v and %+v", round, responses[i], *first)
			}
		}
		if b := e.balance(t, user); b != 70_00 {
			t.Fatalf("round %d: balance %d; want 7000 (a single debit)", round, b)
		}
	}
}

// A rejection is stored too: retrying it returns the same rejection without moving money.
func TestRejectionIsRepeated(t *testing.T) {
	e := newEnv(t)
	user := e.userWithBalance(t, 5_00)
	r := Request{Key: "bet:" + user + ":r", UserID: user, Operation: OpBet, Amount: 10_00, Reference: "r"}
	for i := 0; i < 2; i++ {
		resp, err := e.w.Apply(context.Background(), r)
		if err != nil || resp.Rejection != RejectInsufficientBalance {
			t.Fatalf("attempt %d: %+v, %v", i, resp, err)
		}
	}
	if n := e.count(t, `SELECT count(*) FROM entries WHERE reference = 'r'`); n != 0 {
		t.Fatalf("%d entries from a rejected request", n)
	}
}

// The connection drops right before the COMMIT: nothing is left half-done, and the retry
// with the same key is applied exactly once.
func TestCrashBeforeCommit(t *testing.T) {
	e := newEnv(t)
	user := e.userWithBalance(t, 100_00)
	r := Request{Key: "bet:" + user + ":crash", UserID: user, Operation: OpBet, Amount: 40_00, Reference: "crash"}

	e.w.beforeCommit = func(ctx context.Context, tx pgx.Tx) error {
		var pid int
		if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
			return err
		}
		_, err := e.admin.Exec(ctx, `SELECT pg_terminate_backend($1)`, pid)
		return err
	}
	if _, err := e.w.Apply(context.Background(), r); err == nil {
		t.Fatal("want an error: the connection dropped before the commit")
	}
	if b := e.balance(t, user); b != 100_00 {
		t.Fatalf("balance %d after the crash; want 10000 untouched", b)
	}
	if n := e.count(t, `SELECT count(*) FROM idempotency_keys WHERE key = $1`, r.Key); n != 0 {
		t.Fatal("the key of an uncommitted request was stored")
	}

	e.w.beforeCommit = nil
	for i := 0; i < 2; i++ {
		if _, err := e.w.Apply(context.Background(), r); err != nil {
			t.Fatalf("retry %d: %v", i, err)
		}
	}
	if b := e.balance(t, user); b != 60_00 {
		t.Fatalf("balance %d; want 6000", b)
	}
}

// Rule 2: the application role cannot modify or delete entries.
func TestH1_3_C4_EntriesAreInsertOnly(t *testing.T) {
	e := newEnv(t)
	e.userWithBalance(t, 10_00)
	for _, sql := range []string{`UPDATE entries SET amount = amount * 2`, `DELETE FROM entries`} {
		_, err := e.app.Exec(context.Background(), sql)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "42501" { // insufficient_privilege
			t.Fatalf("%q: want permission denied, got %v", sql, err)
		}
	}
}

// Random mix: deposits and bets from several users, with repeated retries sent
// in parallel. Each user's final balance must match what was accepted.
func TestRandomMixWithRetries(t *testing.T) {
	e := newEnv(t)
	const users, requests, retries = 4, 200, 3
	ids := make([]string, users)
	for i := range ids {
		ids[i] = e.userWithBalance(t, 50_00)
	}

	rnd := rand.New(rand.NewSource(42))
	list := make([]Request, requests)
	for i := range list {
		u := ids[rnd.Intn(users)]
		op, amount := OpBet, int64(1_00+rnd.Intn(20_00))
		if rnd.Intn(3) == 0 {
			op = OpDeposit
		}
		list[i] = Request{Key: fmt.Sprintf("%s:%s:%d", strings.ToLower(string(op)), u, i),
			UserID: u, Operation: op, Amount: amount, Reference: fmt.Sprint(i)}
	}

	// Each request is sent 3 times, all mixed and at the same time.
	responses := make([]Response, requests*retries)
	errs := make([]error, requests*retries)
	inParallel(requests*retries, func(i int) {
		responses[i], errs[i] = e.w.Apply(context.Background(), list[i%requests])
	})
	failed := 0
	for _, err := range errs {
		if err != nil {
			failed++
		}
	}
	if failed > 0 {
		t.Fatalf("%d of %d sends returned an error instead of the response (first error: %v)",
			failed, len(errs), firstError(errs))
	}

	want := map[string]int64{}
	for _, id := range ids {
		want[id] = 50_00
	}
	for i, r := range list {
		for k := 1; k < retries; k++ {
			if responses[i+k*requests] != responses[i] {
				t.Errorf("request %d: retries with different responses", i)
			}
		}
		if responses[i].Rejection != "" {
			continue
		}
		if r.Operation == OpBet {
			want[r.UserID] -= r.Amount
		} else {
			want[r.UserID] += r.Amount
		}
	}
	for _, id := range ids {
		if b := e.balance(t, id); b != want[id] {
			t.Errorf("user %s: balance %d; want %d", id, b, want[id])
		}
		if b := e.balance(t, id); b < 0 {
			t.Errorf("user %s: negative balance %d", id, b)
		}
	}
}

// Criterion 2 of H1.5: reconciliation detects hand-tampered data and says which.
func TestH1_5_C2_ReconciliationDetectsTamperedData(t *testing.T) {
	e := newEnv(t)
	user := e.userWithBalance(t, 100_00)
	ctx := context.Background()

	// Someone changes the balance without an entry behind it.
	if _, err := e.admin.Exec(ctx, `UPDATE accounts SET balance = balance + 1 WHERE user_id = $1`, user); err != nil {
		t.Fatal(err)
	}
	// And someone inserts a loose entry that creates money.
	if _, err := e.admin.Exec(ctx,
		`INSERT INTO entries (transaction_id, account_id, amount, type, reference)
		 SELECT gen_random_uuid(), id, 500, 'DEPOSIT', 'loose' FROM accounts WHERE type = 'HOUSE_RESULT'`); err != nil {
		t.Fatal(err)
	}

	diffs, err := Reconcile(ctx, e.admin)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(diffs, "\n")
	for _, want := range []string{"balance differs from the sum of its entries", "transaction that does not sum to zero", "transaction without its outbox event"} {
		if !strings.Contains(text, want) {
			t.Errorf("reconciliation did not detect %q; it reported:\n%s", want, text)
		}
	}

	// Undo the tampering so the test's final reconciliation gives zero.
	if _, err := e.admin.Exec(ctx, `UPDATE accounts SET balance = balance - 1 WHERE user_id = $1;`, user); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `DELETE FROM entries WHERE reference = 'loose'`); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidRequests(t *testing.T) {
	e := newEnv(t)
	user := e.userWithBalance(t, 10_00)
	cases := map[string]Request{
		"no key":            {UserID: user, Operation: OpBet, Amount: 1_00},
		"no user":           {Key: "k1", Operation: OpBet, Amount: 1_00},
		"zero amount":       {Key: "k2", UserID: user, Operation: OpBet},
		"negative amount":   {Key: "k3", UserID: user, Operation: OpDeposit, Amount: -1_00},
		"unknown operation": {Key: "k4", UserID: user, Operation: "GIFT", Amount: 1_00},
	}
	for name, r := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := e.w.Apply(context.Background(), r); !errors.Is(err, ErrInvalidRequest) {
				t.Fatalf("want ErrInvalidRequest, got %v", err)
			}
		})
	}
	if b := e.balance(t, user); b != 10_00 {
		t.Fatalf("an invalid request moved money: balance %d", b)
	}
}

func TestUnknownAccount(t *testing.T) {
	e := newEnv(t)
	_, err := e.w.Apply(context.Background(), Request{Key: "k", UserID: "00000000-0000-0000-0000-000000000001",
		Operation: OpDeposit, Amount: 1_00, Reference: "x"})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("want a failure for an unknown account, got %v", err)
	}
	if n := e.count(t, `SELECT count(*) FROM idempotency_keys`); n != 0 {
		t.Fatal("the key of a failed request was stored")
	}
}
