package content

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"encore.dev"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

var db = sqldb.NewDatabase("content", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})

// Initialize markdown parser with extensions
var md = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,         // GitHub Flavored Markdown
		extension.Typographer, // Smart quotes, dashes
	),
	goldmark.WithParserOptions(
		parser.WithAutoHeadingID(), // Auto-generate heading IDs
	),
	goldmark.WithRendererOptions(
		html.WithHardWraps(),
		html.WithXHTML(),
	),
)

// generateSlug creates a URL-friendly slug from a title
func generateSlug(title string) string {
	// Convert to lowercase
	slug := strings.ToLower(title)

	// Remove special characters, keep alphanumeric, spaces, and hyphens
	reg := regexp.MustCompile(`[^a-z0-9\s-]+`)
	slug = reg.ReplaceAllString(slug, "")

	// Replace spaces with hyphens
	slug = strings.TrimSpace(slug)
	slug = regexp.MustCompile(`\s+`).ReplaceAllString(slug, "-")

	// Remove multiple consecutive hyphens
	slug = regexp.MustCompile(`-+`).ReplaceAllString(slug, "-")

	// Trim hyphens from start and end
	slug = strings.Trim(slug, "-")

	return slug
}

// Article represents an article with content
type Article struct {
	ID          int64     `json:"id"`
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Content     string    `json:"content"` // Markdown content
	Author      string    `json:"author"`
	PublishedAt time.Time `json:"published_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ListArticlesResponse contains a list of articles
type ListArticlesResponse struct {
	Articles []Article `json:"articles"`
}

// CreateArticleParams contains the data for creating a new article
type CreateArticleParams struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"` // Markdown content
	Author      string `json:"author"`
}

// ListArticles returns all articles (JSON API)
//
//encore:api public method=GET path=/api/articles
func ListArticles(ctx context.Context) (*ListArticlesResponse, error) {
	rows, err := db.Query(ctx, `
		SELECT id, slug, title, description, content, author, published_at, created_at, updated_at
		FROM articles
		ORDER BY published_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []Article
	for rows.Next() {
		var a Article
		if err := rows.Scan(&a.ID, &a.Slug, &a.Title, &a.Description, &a.Content, &a.Author, &a.PublishedAt, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}

	return &ListArticlesResponse{Articles: articles}, nil
}

// GetArticle returns a single article by slug (JSON API)
//
//encore:api public method=GET path=/api/articles/:slug
func GetArticle(ctx context.Context, slug string) (*Article, error) {
	var article Article
	err := db.QueryRow(ctx, `
		SELECT id, slug, title, description, content, author, published_at, created_at, updated_at
		FROM articles
		WHERE slug = $1
	`, slug).Scan(&article.ID, &article.Slug, &article.Title, &article.Description, &article.Content, &article.Author, &article.PublishedAt, &article.CreatedAt, &article.UpdatedAt)

	if err != nil {
		if err == sqldb.ErrNoRows {
			return nil, &errs.Error{
				Code:    errs.NotFound,
				Message: fmt.Sprintf("article with slug %q not found", slug),
			}
		}
		return nil, err
	}

	return &article, nil
}

// CreateArticle creates a new article
//
//encore:api public method=POST path=/api/articles
func CreateArticle(ctx context.Context, params *CreateArticleParams) (*Article, error) {
	// Generate slug from title
	slug := generateSlug(params.Title)

	var article Article
	err := db.QueryRow(ctx, `
		INSERT INTO articles (slug, title, description, content, author, published_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, slug, title, description, content, author, published_at, created_at, updated_at
	`, slug, params.Title, params.Description, params.Content, params.Author).Scan(
		&article.ID, &article.Slug, &article.Title, &article.Description, &article.Content,
		&article.Author, &article.PublishedAt, &article.CreatedAt, &article.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &article, nil
}

// ListArticlesHTML returns articles as HTML fragment for HTMX
//
//encore:api public raw method=GET path=/htmx/articles
func ListArticlesHTML(w http.ResponseWriter, req *http.Request) {
	rows, err := db.Query(req.Context(), `
		SELECT id, slug, title, description, author, published_at
		FROM articles
		ORDER BY published_at DESC
	`)
	if err != nil {
		http.Error(w, "Failed to load articles", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	html := ""
	for rows.Next() {
		var id int64
		var slug, title, description, author string
		var publishedAt time.Time

		if err := rows.Scan(&id, &slug, &title, &description, &author, &publishedAt); err != nil {
			continue
		}

		html += fmt.Sprintf(`
		<div class="article-card" 
		     hx-get="/htmx/articles/%s" 
		     hx-target="#article-detail" 
		     hx-swap="innerHTML"
		     preload="mouseover">
			<h3>%s</h3>
			<p>%s</p>
		</div>
		`, template.URLQueryEscaper(slug), template.HTMLEscapeString(title), template.HTMLEscapeString(description))
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

// GetArticleHTML returns a single article as HTML fragment for HTMX
//
//encore:api public raw method=GET path=/htmx/articles/:slug
func GetArticleHTML(w http.ResponseWriter, req *http.Request) {
	// Get slug from path parameter using Encore's current request API
	rpcReq := encore.CurrentRequest()
	if rpcReq == nil {
		http.Error(w, "Request context not available", http.StatusInternalServerError)
		return
	}

	slug := rpcReq.PathParams.Get("slug")
	if slug == "" {
		http.Error(w, "Invalid article slug", http.StatusBadRequest)
		return
	}

	// Find the article
	var article Article
	err := db.QueryRow(req.Context(), `
		SELECT id, slug, title, description, content, author, published_at
		FROM articles
		WHERE slug = $1
	`, slug).Scan(&article.ID, &article.Slug, &article.Title, &article.Description, &article.Content, &article.Author, &article.PublishedAt)

	if err != nil {
		if err == sqldb.ErrNoRows {
			http.Error(w, "Article not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to load article", http.StatusInternalServerError)
		return
	}

	// Convert markdown to HTML
	var buf []byte
	var htmlContent bytes.Buffer
	if err := md.Convert([]byte(article.Content), &htmlContent); err != nil {
		http.Error(w, "Failed to render markdown", http.StatusInternalServerError)
		return
	}
	buf = htmlContent.Bytes()

	// Generate a placeholder image URL (you can replace this with actual image URLs from your database)
	imageURL := fmt.Sprintf("https://picsum.photos/seed/%d/1200/600", article.ID)

	html := fmt.Sprintf(`
		<div class="article-header">
			<h2>%s</h2>
			<p class="article-description">%s</p>
			<div class="article-meta">
				<span>%s</span>
				<span>%s</span>
				<span>5 min</span>
			</div>
		</div>
		<div class="article-image">
			<img src="%s" alt="%s" loading="lazy">
		</div>
		<div class="article-content markdown-content">
			%s
		</div>
	`, template.HTMLEscapeString(article.Title),
		template.HTMLEscapeString(article.Description),
		template.HTMLEscapeString(article.Author),
		article.PublishedAt.Format("Jan 2, 2006"),
		imageURL,
		template.HTMLEscapeString(article.Title),
		string(buf))

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

// ShowCreateForm returns the article creation form
//
//encore:api public raw method=GET path=/htmx/articles-new
func ShowCreateForm(w http.ResponseWriter, req *http.Request) {
	// Read the form template from file
	templatePath := filepath.Join("content", "templates", "create-article-form.html")
	htmlBytes, err := os.ReadFile(templatePath)
	if err != nil {
		http.Error(w, "Failed to load form template", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(htmlBytes)
}

// CreateArticleHTML handles article creation from the form
//
//encore:api public raw method=POST path=/htmx/articles/create
func CreateArticleHTML(w http.ResponseWriter, req *http.Request) {
	// Parse multipart form data
	if err := req.ParseMultipartForm(10 << 20); err != nil {
		// If multipart fails, try regular form parsing
		if err := req.ParseForm(); err != nil {
			fmt.Printf("Form parsing error: %v\n", err)
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}
	}

	title := req.FormValue("title")
	description := req.FormValue("description")
	content := req.FormValue("content")
	author := req.FormValue("author")

	// Debug logging
	fmt.Printf("Form submission received:\n")
	fmt.Printf("  Title: %q\n", title)
	fmt.Printf("  Description: %q\n", description)
	fmt.Printf("  Author: %q\n", author)
	fmt.Printf("  Content length: %d\n", len(content))
	fmt.Printf("  Request Method: %s\n", req.Method)
	fmt.Printf("  Content-Type: %s\n", req.Header.Get("Content-Type"))

	// Validate fields
	if title == "" || description == "" || content == "" || author == "" {
		http.Error(w, "All fields are required", http.StatusBadRequest)
		return
	}

	// Generate slug from title
	slug := generateSlug(title)

	// Insert into database
	var article Article
	err := db.QueryRow(req.Context(), `
		INSERT INTO articles (slug, title, description, content, author, published_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, slug, title, description, content, author, published_at
	`, slug, title, description, content, author).Scan(
		&article.ID, &article.Slug, &article.Title, &article.Description, &article.Content,
		&article.Author, &article.PublishedAt,
	)

	if err != nil {
		fmt.Printf("Database error: %v\n", err)
		http.Error(w, "Failed to create article", http.StatusInternalServerError)
		return
	}

	fmt.Printf("Article created successfully with ID: %d\n", article.ID)

	// Convert markdown to HTML
	var htmlContent bytes.Buffer
	if err := md.Convert([]byte(article.Content), &htmlContent); err != nil {
		http.Error(w, "Failed to render markdown", http.StatusInternalServerError)
		return
	}

	// Generate a placeholder image URL
	imageURL := fmt.Sprintf("https://picsum.photos/seed/%d/1200/600", article.ID)

	// Return the article HTML and trigger list refresh
	html := fmt.Sprintf(`
		<div class="article-header">
			<h2>%s</h2>
			<p class="article-description">%s</p>
			<div class="article-meta">
				<span>%s</span>
				<span>%s</span>
				<span>5 min</span>
			</div>
		</div>
		<div class="article-image">
			<img src="%s" alt="%s" loading="lazy">
		</div>
		<div class="article-content markdown-content">
			%s
		</div>
	`, template.HTMLEscapeString(article.Title),
		template.HTMLEscapeString(article.Description),
		template.HTMLEscapeString(article.Author),
		article.PublishedAt.Format("Jan 2, 2006"),
		imageURL,
		template.HTMLEscapeString(article.Title),
		htmlContent.String())

	// Trigger the article list to refresh
	w.Header().Set("HX-Trigger", "articleCreated")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}
