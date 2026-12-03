// Package migrations embeds the SQL migration files into the binary so the
// container image needs no extra files at runtime.
package migrations

import "embed"

// FS contains all *.sql migration files.
//
//go:embed *.sql
var FS embed.FS
