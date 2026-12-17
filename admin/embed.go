// Package admin embeds the templates and static files of the SEO admin.
package admin

import "embed"

//go:embed templates/*.html static/*
var Files embed.FS
