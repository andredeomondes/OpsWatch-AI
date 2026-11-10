package httpapi

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
)

func frontend(dir string) http.HandlerFunc {
	files := os.DirFS(dir)
	assets := http.FileServerFS(files)
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			fail(w, http.StatusNotFound, "not_found", "Rota não encontrada.")
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "" {
			if info, err := fs.Stat(files, name); err == nil && info.Mode().IsRegular() && name != "index.html" {
				assets.ServeHTTP(w, r)
				return
			}
			if path.Ext(name) != "" && name != "index.html" {
				http.NotFound(w, r)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, dir+"/index.html")
	}
}
