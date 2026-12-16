// Package domain holds the money rules, with no database.
package domain

import "errors"

var (
	ErrTooFewEntries = errors.New("a transaction needs at least two entries")
	ErrZeroAmount    = errors.New("an entry cannot have a zero amount")
	ErrNotBalanced   = errors.New("the entries of a transaction must sum to zero")
)

// Entry is one line of double-entry bookkeeping: positive goes into the account, negative leaves it.
type Entry struct {
	AccountID string
	Amount    int64 // cents
}

// ValidateTransaction enforces rule 2: every accounting transaction sums to zero.
func ValidateTransaction(entries []Entry) error {
	if len(entries) < 2 {
		return ErrTooFewEntries
	}
	var sum int64
	for _, e := range entries {
		if e.Amount == 0 {
			return ErrZeroAmount
		}
		sum += e.Amount
	}
	if sum != 0 {
		return ErrNotBalanced
	}
	return nil
}
