package dbmigrations

import "embed"

// FS SQL файлы миграций лежат в этой же папке что и embed.go.
//
//go:embed *.sql
var FS embed.FS
