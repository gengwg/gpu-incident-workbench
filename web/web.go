package web

import (
	"embed"
	"net/http"
)

//go:embed index.html favicon.svg app.js logic.mjs styles.css
var content embed.FS

func Assets() http.Handler {
	return http.FileServer(http.FS(content))
}
