package migrations

import "embed"

// Files contains all database migrations.
//
//go:embed *.sql
var Files embed.FS
