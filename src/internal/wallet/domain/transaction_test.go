package domain

import (
	"errors"
	"testing"
)

func TestValidateTransaction(t *testing.T) {
	cases := []struct {
		name    string
		entries []Entry
		want    error
	}{
		{"$100 bet", []Entry{{"juan", -10000}, {"in_play", 10000}}, nil},
		{"three entries that sum to zero", []Entry{{"a", -500}, {"b", 200}, {"c", 300}}, nil},
		{"does not sum to zero: would create money", []Entry{{"juan", 10000}, {"in_play", -9999}}, ErrNotBalanced},
		{"a single entry", []Entry{{"juan", 0}}, ErrTooFewEntries},
		{"no entries", nil, ErrTooFewEntries},
		{"zero entry", []Entry{{"juan", 0}, {"in_play", 0}}, ErrZeroAmount},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := ValidateTransaction(c.entries); !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
		})
	}
}
