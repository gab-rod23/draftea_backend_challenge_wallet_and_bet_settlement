// Package migrations exposes the SQL files so the tests can apply them.
package migrations

import "embed"

//go:embed *.sql
var Files embed.FS
