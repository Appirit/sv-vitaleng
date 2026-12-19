package web

import (
	"embed"
	"io/fs"
)

// UI embarquée dans le binaire : gabarits HTMX (rendus par internal/api)
// et fichiers statiques (htmx, script, feuille de style)

//go:embed templates/*.html
var Templates embed.FS

//go:embed static
var static embed.FS

// Static : fichiers servis sous /static/
var Static = mustSub(static, "static")

func mustSub(f fs.FS, dir string) fs.FS {
	s, err := fs.Sub(f, dir)
	if err != nil {
		panic(err)
	}
	return s
}
