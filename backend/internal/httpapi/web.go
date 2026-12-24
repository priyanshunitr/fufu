package httpapi

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"io"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed web.zip
var webBundle []byte

// Build the index once. Only public Vite output is packaged in this archive.
func webHandler() http.Handler {
	archive, err := zip.NewReader(bytes.NewReader(webBundle), int64(len(webBundle)))
	if err != nil {
		panic(err)
	}
	files := make(map[string][]byte, len(archive.File))
	for _, file := range archive.File {
		reader, err := file.Open()
		if err != nil {
			panic(err)
		}
		data, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			panic(err)
		}
		files[file.Name] = data
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		root, _, _ := strings.Cut(name, "/")
		if root == "api" || root == "health" || (r.Method != "GET" && r.Method != "HEAD") {
			http.NotFound(w, r)
			return
		}
		if name == "" || (root != "assets" && path.Ext(name) == "" && strings.Contains(r.Header.Get("Accept"), "text/html")) {
			name = "index.html"
		}
		data, ok := files[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if root == "assets" {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
	})
}
