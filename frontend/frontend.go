package frontend

import (
	"embed"
	"net/http"
	"os"
	"path/filepath"

	"encore.dev"
)

//go:embed static/*
var static embed.FS

// Serve serves the static frontend files
//
//encore:api public raw path=/!fallback
func Serve(w http.ResponseWriter, req *http.Request) {
	// Serve the root path
	if req.URL.Path == "/" || req.URL.Path == "" {
		serveFile(w, req, "static/home.html")
		return
	}

	// Serve the blog page
	if req.URL.Path == "/blog" {
		serveFile(w, req, "static/index.html")
		return
	}

	// Serve the preview page
	if req.URL.Path == "/preview" {
		serveFile(w, req, "static/preview.html")
		return
	}

	// In development, serve from filesystem for hot reload
	// In production, serve from embedded files
	if encore.Meta().Environment.Type == encore.EnvDevelopment {
		// Serve from filesystem in development
		// Working directory is project root, so prepend "frontend/"
		filePath := req.URL.Path
		if filePath[0] == '/' {
			filePath = filePath[1:] // Remove leading slash
		}
		filePath = filepath.Join("frontend", filePath)

		data, err := os.ReadFile(filePath)
		if err != nil {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}

		// Set content type based on file extension
		setContentType(w, filePath)
		w.Write(data)
	} else {
		// Serve from embedded files in production
		http.FileServer(http.FS(static)).ServeHTTP(w, req)
	}
}

func serveFile(w http.ResponseWriter, req *http.Request, path string) {
	// In development, read from filesystem
	if encore.Meta().Environment.Type == encore.EnvDevelopment {
		// Working directory is project root, so prepend "frontend/"
		filePath := filepath.Join("frontend", path)
		data, err := os.ReadFile(filePath)
		if err != nil {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}

		setContentType(w, path)
		w.Write(data)
		return
	}

	// In production, read from embedded files
	data, err := static.ReadFile(path)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	setContentType(w, path)
	w.Write(data)
}

func setContentType(w http.ResponseWriter, path string) {
	ext := filepath.Ext(path)
	switch ext {
	case ".html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	case ".css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case ".js":
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	}
}
