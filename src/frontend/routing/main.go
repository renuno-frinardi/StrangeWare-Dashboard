// Package main runs the StrangeWare Dashboard frontend router.
package main

// Import packages for logger and other module
import (
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

// Main entry point for frontend
func main() {
	backendURL := os.Getenv("SW_API_URL")
	if backendURL == "" {
		backendURL = "http://127.0.0.1:8080"
	}
	backend, err := url.Parse(backendURL)
	if err != nil || backend.Hostname() == "" || (backend.Scheme != "http" && backend.Scheme != "https") || (backend.Path != "" && backend.Path != "/") || backend.RawQuery != "" || backend.ForceQuery || backend.Fragment != "" || backend.User != nil {
		log.Fatal("[Dashboard FE] (ERROR) SW_API_URL must be an HTTP or HTTPS origin, such as http://127.0.0.1:8080")
	}

	addr := os.Getenv("SW_FRONTEND_ADDR")
	if addr == "" {
		addr = "127.0.0.1:3000"
	}
	staticDir := os.Getenv("SW_FRONTEND_DIR")
	if staticDir == "" {
		staticDir = ".."
	}
	root, err := os.OpenRoot(staticDir)
	if err != nil {
		log.Fatalf("[Dashboard FE] (ERROR) Cannot open SW_FRONTEND_DIR %q: %v", staticDir, err)
	}
	site := root.FS()
	info, err := fs.Stat(site, "index.html")
	if err != nil || !info.Mode().IsRegular() {
		log.Fatalf("[Dashboard FE] (ERROR) SW_FRONTEND_DIR %q must contain an index.html file", staticDir)
	}

	server := &http.Server{
		Addr:         addr,
		Handler:      routes(backend, site),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	log.Printf("[Dashboard FE] StrangeWare frontend listening on %s", server.Addr)
	err = server.ListenAndServe()
	root.Close()
	log.Fatal(err)
}

// Routing function for pages
func routes(backend *url.URL, site fs.FS) http.Handler {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(req *httputil.ProxyRequest) {
			req.SetURL(backend)
		},
	}
	files := http.FileServerFS(site)
	assets := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info, err := fs.Stat(site, strings.TrimPrefix(r.URL.Path, "/"))
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		files.ServeHTTP(w, r)
	})

	mux := http.NewServeMux()
	mux.Handle("/api", proxy)
	mux.Handle("/api/", proxy)
	mux.Handle("GET /{$}", files)
	mux.Handle("GET /index.html", files)
	mux.Handle("GET /assets/", assets)
	mux.Handle("GET /css/", assets)
	mux.Handle("GET /js/", assets)
	return mux
}
