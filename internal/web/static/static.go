package static

import (
	"embed"
	"net/http"
)

//go:embed *.js
var files embed.FS

func Handler() http.Handler {
	return http.StripPrefix("/static/", http.FileServerFS(files))
}
