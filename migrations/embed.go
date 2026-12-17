// Package migrations holds the goose migrations of the SEO bundle. The
// core applies them after its own set, with the version table
// goose_bundle_seo.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
