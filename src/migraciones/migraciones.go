// Package migraciones expone los archivos SQL para aplicarlos en los tests.
package migraciones

import "embed"

//go:embed *.sql
var Archivos embed.FS
