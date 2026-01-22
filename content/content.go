package content

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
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

// Article represents an article with content
type Article struct {
	ID          int64     `json:"id"`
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
//encore:api public method=GET path=/content/articles
func ListArticles(ctx context.Context) (*ListArticlesResponse, error) {
	rows, err := db.Query(ctx, `
		SELECT id, title, description, content, author, published_at, created_at, updated_at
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
		if err := rows.Scan(&a.ID, &a.Title, &a.Description, &a.Content, &a.Author, &a.PublishedAt, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}

	return &ListArticlesResponse{Articles: articles}, nil
}

// GetArticle returns a single article by ID (JSON API)
//
//encore:api public method=GET path=/content/articles/:id
func GetArticle(ctx context.Context, id int64) (*Article, error) {
	var article Article
	err := db.QueryRow(ctx, `
		SELECT id, title, description, content, author, published_at, created_at, updated_at
		FROM articles
		WHERE id = $1
	`, id).Scan(&article.ID, &article.Title, &article.Description, &article.Content, &article.Author, &article.PublishedAt, &article.CreatedAt, &article.UpdatedAt)

	if err != nil {
		if err == sqldb.ErrNoRows {
			return nil, &errs.Error{
				Code:    errs.NotFound,
				Message: fmt.Sprintf("article with ID %d not found", id),
			}
		}
		return nil, err
	}

	return &article, nil
}

// CreateArticle creates a new article
//
//encore:api public method=POST path=/content/articles
func CreateArticle(ctx context.Context, params *CreateArticleParams) (*Article, error) {
	var article Article
	err := db.QueryRow(ctx, `
		INSERT INTO articles (title, description, content, author, published_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING id, title, description, content, author, published_at, created_at, updated_at
	`, params.Title, params.Description, params.Content, params.Author).Scan(
		&article.ID, &article.Title, &article.Description, &article.Content,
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
		SELECT id, title, description, author, published_at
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
		var title, description, author string
		var publishedAt time.Time

		if err := rows.Scan(&id, &title, &description, &author, &publishedAt); err != nil {
			continue
		}

		html += fmt.Sprintf(`
		<div class="article-card" 
		     hx-get="/htmx/articles/%d" 
		     hx-target="#article-detail" 
		     hx-swap="innerHTML">
			<h3>%s</h3>
			<p>%s</p>
		</div>
		`, id, template.HTMLEscapeString(title), template.HTMLEscapeString(description))
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

// GetArticleHTML returns a single article as HTML fragment for HTMX
//
//encore:api public raw method=GET path=/htmx/articles/:id
func GetArticleHTML(w http.ResponseWriter, req *http.Request) {
	// Get ID from path parameter using Encore's current request API
	rpcReq := encore.CurrentRequest()
	if rpcReq == nil {
		http.Error(w, "Request context not available", http.StatusInternalServerError)
		return
	}

	idStr := rpcReq.PathParams.Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid article ID", http.StatusBadRequest)
		return
	}

	// Find the article
	var article Article
	err = db.QueryRow(req.Context(), `
		SELECT id, title, description, content, author, published_at
		FROM articles
		WHERE id = $1
	`, id).Scan(&article.ID, &article.Title, &article.Description, &article.Content, &article.Author, &article.PublishedAt)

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

	html := fmt.Sprintf(`
		<div class="article-header">
			<h2>%s</h2>
			<div class="article-meta">
				<span>✍️ By %s</span>
				<span>📅 %s</span>
			</div>
		</div>
		<div class="article-content markdown-content">
			%s
		</div>
	`, template.HTMLEscapeString(article.Title), template.HTMLEscapeString(article.Author),
		article.PublishedAt.Format("January 2, 2006"), string(buf))

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

// ShowCreateForm returns the article creation form
//
//encore:api public raw method=GET path=/htmx/articles-new
func ShowCreateForm(w http.ResponseWriter, req *http.Request) {
	html := `
		<div class="article-form">
			<h2>Create New Article</h2>
			<form hx-post="/htmx/articles/create" 
			      hx-target="#article-detail"
			      hx-swap="innerHTML">
				<div class="form-group">
					<label for="title">Title</label>
					<input type="text" id="title" name="title" required 
					       placeholder="Enter article title">
				</div>
				
				<div class="form-group">
					<label for="description">Description</label>
					<input type="text" id="description" name="description" required
					       placeholder="Brief description">
				</div>
				
				<div class="form-group">
					<label for="author">Author</label>
					<input type="text" id="author" name="author" required
					       placeholder="Your name">
				</div>
				
				<div class="form-group">
					<label for="content">Content (Markdown)</label>
					<textarea id="content" name="content" rows="20" required
					          placeholder="Write your article using markdown...

# Main Heading

## Subheading

**Bold text** and *italic text*

- List item 1
- List item 2

> Quote

` + "```" + `
code block
` + "```" + `"></textarea>
				</div>
				
				<div class="form-actions">
					<button type="submit" class="btn-primary">Create Article</button>
					<button type="button" class="btn-secondary" 
					        hx-get="/htmx/articles" 
					        hx-target=".article-list"
					        onclick="document.querySelector('#article-detail').innerHTML = '<div class=\'placeholder\'><h2>👈 Select an article</h2><p>Choose an article from the list to start reading</p></div>'">
						Cancel
					</button>
				</div>
			</form>
		</div>
	`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

// CreateArticleHTML handles article creation from the form
//
//encore:api public raw method=POST path=/htmx/articles/create
func CreateArticleHTML(w http.ResponseWriter, req *http.Request) {
	if err := req.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	title := req.FormValue("title")
	description := req.FormValue("description")
	content := req.FormValue("content")
	author := req.FormValue("author")

	// Insert into database
	var id int64
	err := db.QueryRow(req.Context(), `
		INSERT INTO articles (title, description, content, author, published_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING id
	`, title, description, content, author).Scan(&id)

	if err != nil {
		http.Error(w, "Failed to create article", http.StatusInternalServerError)
		return
	}

	// Return success message and trigger refresh
	html := fmt.Sprintf(`
		<div class="success-message">
			<h2>✅ Article Created!</h2>
			<p>Your article "<strong>%s</strong>" has been published successfully.</p>
			<button hx-get="/htmx/articles/%d" 
			        hx-target="#article-detail"
			        hx-swap="innerHTML"
			        class="btn-primary">
				View Article
			</button>
			<button hx-get="/htmx/articles" 
			        hx-target=".article-list"
			        class="btn-secondary">
				Back to List
			</button>
		</div>
	`, template.HTMLEscapeString(title), id)

	// Also trigger a refresh of the article list
	w.Header().Set("HX-Trigger", "articleCreated")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}
