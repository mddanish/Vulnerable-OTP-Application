// Package web holds the embedded templates and static assets for the
// platform UI, so the whole application ships as a single binary.
package web

import (
	"embed"
	"io/fs"
)

//go:embed templates/*.html
var tmplFS embed.FS

//go:embed static/*
var staticFS embed.FS

// Templates returns the embedded template filesystem.
func Templates() embed.FS { return tmplFS }

// Static returns the embedded static-asset filesystem rooted at /static.
func Static() (fs.FS, error) { return fs.Sub(staticFS, "static") }
