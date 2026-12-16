package wallet

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Reconcile runs the basic checks of H1.5 and returns every mismatch.
// It only reads: it never fixes anything.
func Reconcile(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	checks := []struct {
		name, query string
	}{
		{"transaction that does not sum to zero",
			`SELECT transaction_id::text FROM entries GROUP BY transaction_id HAVING SUM(amount) <> 0`},
		{"balance differs from the sum of its entries",
			`SELECT a.id::text FROM accounts a LEFT JOIN entries e ON e.account_id = a.id
			 WHERE a.type = 'USER' GROUP BY a.id, a.balance HAVING a.balance <> COALESCE(SUM(e.amount), 0)`},
		{"version differs from the number of transactions",
			`SELECT a.id::text FROM accounts a LEFT JOIN entries e ON e.account_id = a.id
			 WHERE a.type = 'USER' GROUP BY a.id, a.version HAVING a.version <> COUNT(DISTINCT e.transaction_id)`},
		{"transaction without its outbox event",
			`SELECT t::text FROM (SELECT DISTINCT transaction_id AS t FROM entries) x
			 WHERE NOT EXISTS (SELECT 1 FROM outbox o WHERE o.payload->>'transaction_id' = x.t::text)`},
		{"event without its transaction",
			`SELECT o.id::text FROM outbox o
			 WHERE NOT EXISTS (SELECT 1 FROM entries e WHERE e.transaction_id::text = o.payload->>'transaction_id')`},
	}
	var mismatches []string
	for _, c := range checks {
		rows, err := pool.Query(ctx, c.query)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", c.name, err)
		}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return nil, err
			}
			mismatches = append(mismatches, fmt.Sprintf("%s: %s", c.name, id))
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return mismatches, nil
}
