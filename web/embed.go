package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed index.html
var Files embed.FS

func registerStaticRoutes(mux *http.ServeMux) {
	subFs, err := fs.Sub(Files, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /", http.FileServer(http.FS(subFs)))
}
