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
//encore:api public raw method=GET path=/!fallback
func Serve(w http.ResponseWriter, req *http.Request) {
	// Serve the root path
	if req.URL.Path == "/" || req.URL.Path == "" {
		serveFile(w, req, "static/index.html")
		return
	}

	// In development, serve from filesystem for hot reload
	// In production, serve from embedded files
	if encore.Meta().Environment.Type == encore.EnvDevelopment {
		// Serve from filesystem in development
		// For paths like /static/styles.css, we need to read from frontend/static/styles.css
		filePath := filepath.Join("frontend", req.URL.Path)
		data, err := os.ReadFile(filePath)
		if err != nil {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}

		// Set content type based on file extension
		ext := filepath.Ext(filePath)
		if ext == ".html" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		} else if ext == ".css" {
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		} else if ext == ".js" {
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		}

		w.Write(data)
	} else {
		// Serve from embedded files in production
		http.FileServer(http.FS(static)).ServeHTTP(w, req)
	}
}

func serveFile(w http.ResponseWriter, req *http.Request, path string) {
	// In development, read from filesystem
	if encore.Meta().Environment.Type == encore.EnvDevelopment {
		absPath := filepath.Join("frontend", path)
		data, err := os.ReadFile(absPath)
		if err != nil {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}

		// Set content type based on file extension
		if filepath.Ext(path) == ".html" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		} else if filepath.Ext(path) == ".css" {
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		} else if filepath.Ext(path) == ".js" {
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		}

		w.Write(data)
		return
	}

	// In production, read from embedded files
	data, err := static.ReadFile(path)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	// Set content type based on file extension
	if filepath.Ext(path) == ".html" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	} else if filepath.Ext(path) == ".css" {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	} else if filepath.Ext(path) == ".js" {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	}

	w.Write(data)
}
