package web

import "embed"

// UI embarquée dans le binaire
//
//go:embed index.html app.js
var Files embed.FS
