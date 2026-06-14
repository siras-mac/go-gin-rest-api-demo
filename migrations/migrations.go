package migrations

import "embed"

// Files holds the SQL migration scripts, embedded into the binary at build time.
//
//go:embed *.sql
var Files embed.FS
