package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"os"
	"strings"
)

//go:embed static
var staticEmbed embed.FS

const defaultProjectURL = "https://github.com/DimitryusX/hozon"

// Mount registers the stub landing page on mux.
func Mount(mux *http.ServeMux) {
	static, err := fs.Sub(staticEmbed, "static")
	if err != nil {
		panic(err)
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(static, "index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		url := strings.TrimSpace(os.Getenv("HOZON_PROJECT_URL"))
		if url == "" {
			url = defaultProjectURL
		}
		html := strings.ReplaceAll(string(data), "{{HOZON_PROJECT_URL}}", url)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(html))
	})
	mux.HandleFunc("GET /app.css", func(w http.ResponseWriter, r *http.Request) {
		serveFile(w, r, static, "app.css", "text/css; charset=utf-8")
	})

	faviconFS, err := fs.Sub(static, "favicon")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /favicon/", http.StripPrefix("/favicon/", http.FileServer(http.FS(faviconFS))))

	ogFS, err := fs.Sub(static, "og")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /og/", http.StripPrefix("/og/", http.FileServer(http.FS(ogFS))))
}

func serveFile(w http.ResponseWriter, r *http.Request, fsys fs.FS, name, contentType string) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
