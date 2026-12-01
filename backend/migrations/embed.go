package migrations

import "embed"

// Files holds every *.sql migration for the embedded migrate source.
//
//go:embed *.sql
var Files embed.FS
