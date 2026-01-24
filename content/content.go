package content

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"encore.dev"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

//go:embed assets/*
var assetsFS embed.FS

var db = sqldb.NewDatabase("content", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})

// renderedArticleCache stores fully rendered HTML for articles
var (
	renderedArticleCache      = make(map[string]string)
	renderedArticleCacheMutex sync.RWMutex
)

// Initialize markdown parser with extensions
var md = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,         // GitHub Flavored Markdown
		extension.Typographer, // Smart quotes, dashes
		NewIconExtension(),    // Custom inline icons
		NewMermaidExtension(), // Mermaid diagrams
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

// Stamp represents a graffiti stamp on an article
type Stamp struct {
	ID        int64     `json:"id"`
	ArticleID int64     `json:"article_id"`
	Alias     string    `json:"alias"`
	Icon      string    `json:"icon"`
	Color     string    `json:"color"`
	Style     string    `json:"style"`
	Border    string    `json:"border"`
	Shape     string    `json:"shape"`
	PosX      float64   `json:"pos_x"`
	PosY      float64   `json:"pos_y"`
	CreatedAt time.Time `json:"created_at"`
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

// ClearArticleCache clears the rendered article cache
func ClearArticleCache() {
	renderedArticleCacheMutex.Lock()
	defer renderedArticleCacheMutex.Unlock()
	renderedArticleCache = make(map[string]string)

	// Also clear diagram cache since articles may have changed
	ClearDiagramCache()
}

// ClearCacheResponse indicates cache was cleared
type ClearCacheResponse struct {
	Message string `json:"message"`
}

// ClearCache manually clears all caches (articles and diagrams)
//
//encore:api public method=POST path=/api/cache/clear
func ClearCache(ctx context.Context) (*ClearCacheResponse, error) {
	ClearArticleCache()
	return &ClearCacheResponse{
		Message: "All caches cleared successfully",
	}, nil
}

// ServeAssets serves static assets (icons and flags) for use in diagrams
//
//encore:api public raw method=GET path=/assets/*path
func ServeAssets(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path[len("/assets/"):]

	// Read the file from embedded assets
	data, err := assetsFS.ReadFile("assets/" + path)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	// Set content type based on extension
	ext := path[strings.LastIndex(path, "."):]
	switch ext {
	case ".svg":
		w.Header().Set("Content-Type", "image/svg+xml")
	case ".png":
		w.Header().Set("Content-Type", "image/png")
	case ".jpg", ".jpeg":
		w.Header().Set("Content-Type", "image/jpeg")
	default:
		w.Header().Set("Content-Type", "application/octet-stream")
	}

	w.Write(data)
}

// SaveArticleRequest contains the article data to save
type SaveArticleRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
	Content     string `json:"content"`
}

// SaveArticleResponse contains the saved article details
type SaveArticleResponse struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`
}

// SaveArticle creates a new article
//
//encore:api public raw method=POST path=/api/articles
func SaveArticle(w http.ResponseWriter, req *http.Request) {
	// Parse form data
	if err := req.ParseForm(); err != nil {
		http.Error(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(req.FormValue("title"))
	description := strings.TrimSpace(req.FormValue("description"))
	author := strings.TrimSpace(req.FormValue("author"))
	content := strings.TrimSpace(req.FormValue("content"))

	if title == "" || content == "" {
		http.Error(w, fmt.Sprintf("Title and content are required. Got title: '%s', content length: %d", title, len(content)), http.StatusBadRequest)
		return
	}

	// Use "Anonymous" if no author provided
	if author == "" {
		author = "Anonymous"
	}

	// Generate slug from title
	slug := generateSlug(title)

	// Insert article
	var id int64
	err := db.QueryRow(req.Context(), `
		INSERT INTO articles (slug, title, description, content, author, published_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id
	`, slug, title, description, content, author).Scan(&id)

	if err != nil {
		http.Error(w, "Failed to save article: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Clear caches since we added a new article
	ClearArticleCache()

	// Return success
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"id": %d, "slug": "%s"}`, id, slug)
}

// UpdateArticle updates an existing article
//
//encore:api public raw method=PUT path=/api/articles/:slug
func UpdateArticle(w http.ResponseWriter, req *http.Request) {
	// Get slug from path parameter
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

	// Parse form data
	if err := req.ParseForm(); err != nil {
		http.Error(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(req.FormValue("title"))
	description := strings.TrimSpace(req.FormValue("description"))
	author := strings.TrimSpace(req.FormValue("author"))
	content := strings.TrimSpace(req.FormValue("content"))

	if title == "" || content == "" {
		http.Error(w, "Title and content are required", http.StatusBadRequest)
		return
	}

	// Use "Anonymous" if no author provided
	if author == "" {
		author = "Anonymous"
	}

	// Update article
	result, err := db.Exec(req.Context(), `
		UPDATE articles 
		SET title = $1, description = $2, content = $3, author = $4, updated_at = NOW()
		WHERE slug = $5
	`, title, description, content, author, slug)

	if err != nil {
		http.Error(w, "Failed to update article: "+err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Article not found", http.StatusNotFound)
		return
	}

	// Clear caches since we updated an article
	ClearArticleCache()

	// Return success
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"slug": "%s"}`, slug)
}

// DeleteArticle deletes an existing article
//
//encore:api public raw method=DELETE path=/api/articles/:slug
func DeleteArticle(w http.ResponseWriter, req *http.Request) {
	// Get slug from path parameter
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

	// Delete article
	result, err := db.Exec(req.Context(), `
		DELETE FROM articles 
		WHERE slug = $1
	`, slug)

	if err != nil {
		http.Error(w, "Failed to delete article: "+err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Article not found", http.StatusNotFound)
		return
	}

	// Clear caches since we deleted an article
	ClearArticleCache()

	// Return success
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"success": true}`))
}

// SaveStamp saves a new stamp for an article
//
//encore:api public raw method=POST path=/api/articles/:slug/stamps
func SaveStamp(w http.ResponseWriter, req *http.Request) {
	// Get slug from path parameter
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

	// Parse form data
	if err := req.ParseForm(); err != nil {
		http.Error(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	alias := strings.TrimSpace(req.FormValue("alias"))
	icon := req.FormValue("icon")
	color := req.FormValue("color")
	style := req.FormValue("style")
	border := req.FormValue("border")
	shape := req.FormValue("shape")
	posX := req.FormValue("pos_x")
	posY := req.FormValue("pos_y")

	if alias == "" {
		http.Error(w, "Alias is required", http.StatusBadRequest)
		return
	}

	// Get article ID from slug
	var articleID int64
	err := db.QueryRow(req.Context(), "SELECT id FROM articles WHERE slug = $1", slug).Scan(&articleID)
	if err != nil {
		if err == sqldb.ErrNoRows {
			http.Error(w, "Article not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to find article", http.StatusInternalServerError)
		return
	}

	// Convert position values
	x, err := strconv.ParseFloat(posX, 64)
	if err != nil {
		http.Error(w, "Invalid pos_x value", http.StatusBadRequest)
		return
	}
	y, err := strconv.ParseFloat(posY, 64)
	if err != nil {
		http.Error(w, "Invalid pos_y value", http.StatusBadRequest)
		return
	}

	// Insert stamp
	var id int64
	err = db.QueryRow(req.Context(), `
		INSERT INTO article_stamps (article_id, alias, icon, color, style, border, shape, pos_x, pos_y)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`, articleID, alias, icon, color, style, border, shape, x, y).Scan(&id)

	if err != nil {
		http.Error(w, "Failed to save stamp: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Clear article cache
	ClearArticleCache()

	// Return success
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"id": %d, "success": true}`, id)
}

// generateGraffitiGrid creates a subtle grid pattern for the graffiti wall
func generateGraffitiGrid() string {
	return ""
}

// generateSlug creates a URL-friendly slug from a title
func generateSlug(title string) string {
	// If title is empty, use a default
	if title == "" {
		return fmt.Sprintf("untitled-%d", time.Now().Unix())
	}

	// Convert to lowercase
	slug := strings.ToLower(title)

	// Replace spaces and special characters with hyphens
	reg := regexp.MustCompile(`[^a-z0-9]+`)
	slug = reg.ReplaceAllString(slug, "-")

	// Remove leading/trailing hyphens
	slug = strings.Trim(slug, "-")

	// If slug is empty after cleaning, use default
	if slug == "" {
		return fmt.Sprintf("untitled-%d", time.Now().Unix())
	}

	// Add timestamp to ensure uniqueness
	slug = fmt.Sprintf("%s-%d", slug, time.Now().Unix())

	return slug
}

// PreviewMarkdown renders markdown to HTML for preview
//
//encore:api public raw method=POST path=/api/preview
func PreviewMarkdown(w http.ResponseWriter, req *http.Request) {
	// Parse form data
	if err := req.ParseForm(); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	title := req.FormValue("title")
	description := req.FormValue("description")
	author := req.FormValue("author")
	imageURL := req.FormValue("image_url")
	markdown := req.FormValue("markdown")

	if markdown == "" {
		// Return empty if no content
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(""))
		return
	}

	// Render markdown to HTML
	var buf bytes.Buffer
	if err := md.Convert([]byte(markdown), &buf); err != nil {
		http.Error(w, "Failed to render markdown", http.StatusInternalServerError)
		return
	}

	// Process title through markdown for icon support (inline elements only)
	var titleBuffer bytes.Buffer
	if title != "" {
		if err := md.Convert([]byte(title), &titleBuffer); err == nil {
			// Remove the <p> tags that goldmark adds
			titleHTML := strings.TrimPrefix(titleBuffer.String(), "<p>")
			title = strings.TrimSuffix(titleHTML, "</p>\n")
		}
	}

	// Use author from form, default to "Anonymous" if empty
	if author == "" {
		author = "Anonymous"
	}

	// Always build the article-style HTML with header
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
	`, title, template.HTMLEscapeString(description), template.HTMLEscapeString(author), time.Now().Format("Jan 2, 2006"))

	if imageURL != "" {
		html += fmt.Sprintf(`
		<div class="article-image">
			<img src="%s" alt="Article image" loading="lazy">
		</div>
		`, template.HTMLEscapeString(imageURL))
	}

	html += fmt.Sprintf(`
	<div class="article-content markdown-content">
		%s
	</div>
	`, buf.String())

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func getBorderStyle(border string) string {
	switch border {
	case "solid":
		return "border-style: solid;"
	case "dashed":
		return "border-style: dashed;"
	case "none":
		return "border-style: none;"
	default:
		return "border-style: solid;"
	}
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

		// Process title through markdown for icon support
		var titleBuffer bytes.Buffer
		if err := md.Convert([]byte(title), &titleBuffer); err == nil {
			// Remove the <p> tags that goldmark adds
			titleHTML := strings.TrimPrefix(titleBuffer.String(), "<p>")
			titleHTML = strings.TrimSuffix(titleHTML, "</p>\n")
			title = titleHTML
		}

		html += fmt.Sprintf(`
		<div class="article-card" 
		     hx-get="/htmx/articles/%s" 
		     hx-target="#article-detail" 
		     hx-swap="innerHTML"
		     preload="mouseover">
			<h3>%s</h3>
			<div class="article-actions">
				<a href="/preview?edit=%s" class="edit-btn" title="Edit article" onclick="event.stopPropagation()">
					<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
						<path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"></path>
						<path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"></path>
					</svg>
				</a>
				<button class="delete-btn" title="Delete article" onclick="confirmDelete(event, '%s', '%s')">
					<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
						<polyline points="3 6 5 6 21 6"></polyline>
						<path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
						<line x1="10" y1="11" x2="10" y2="17"></line>
						<line x1="14" y1="11" x2="14" y2="17"></line>
					</svg>
				</button>
			</div>
		</div>
		`, template.URLQueryEscaper(slug), title, template.URLQueryEscaper(slug), template.JSEscapeString(slug), template.JSEscapeString(title))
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

	// Check if we have a cached rendered version
	renderedArticleCacheMutex.RLock()
	cachedHTML, hasCached := renderedArticleCache[slug]
	renderedArticleCacheMutex.RUnlock()

	if hasCached {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(cachedHTML))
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

	// Process title through markdown for icon support (inline elements only)
	var titleBuffer bytes.Buffer
	if err := md.Convert([]byte(article.Title), &titleBuffer); err != nil {
		http.Error(w, "Failed to render title", http.StatusInternalServerError)
		return
	}
	// Remove the <p> tags that goldmark adds
	titleHTML := strings.TrimPrefix(titleBuffer.String(), "<p>")
	titleHTML = strings.TrimSuffix(titleHTML, "</p>\n")

	// Generate a placeholder image URL (you can replace this with actual image URLs from your database)
	imageURL := fmt.Sprintf("https://picsum.photos/seed/%d/1200/600", article.ID)

	// Get stamps for this article
	stampsRows, err := db.Query(req.Context(), `
		SELECT id, alias, icon, color, style, border, shape, pos_x, pos_y, created_at
		FROM article_stamps
		WHERE article_id = $1
		ORDER BY created_at ASC
	`, article.ID)

	var stamps []Stamp
	if err == nil {
		defer stampsRows.Close()
		for stampsRows.Next() {
			var stamp Stamp
			stamp.ArticleID = article.ID
			if err := stampsRows.Scan(&stamp.ID, &stamp.Alias, &stamp.Icon, &stamp.Color, &stamp.Style, &stamp.Border, &stamp.Shape, &stamp.PosX, &stamp.PosY, &stamp.CreatedAt); err == nil {
				stamps = append(stamps, stamp)
			}
		}
	}

	// Build stamps HTML
	iconSVGs := map[string]string{
		"heart":     `<path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"></path>`,
		"star":      `<polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"></polygon>`,
		"lightning": `<polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"></polygon>`,
		"smile":     `<circle cx="12" cy="12" r="10"></circle><path d="M8 14s1.5 2 4 2 4-2 4-2"></path><line x1="9" y1="9" x2="9.01" y2="9"></line><line x1="15" y1="9" x2="15.01" y2="9"></line>`,
		"fire":      `<path d="M8.5 14.5A2.5 2.5 0 0 0 11 12c0-1.38-.5-2-1-3-1.072-2.143-.224-4.054 2-6 .5 2.5 2 4.9 4 6.5 2 1.6 3 3.5 3 5.5a7 7 0 1 1-14 0c0-1.153.433-2.294 1-3a2.5 2.5 0 0 0 2.5 2.5z"></path>`,
		"sparkles":  `<path d="M12 2l2.5 7.5L22 12l-7.5 2.5L12 22l-2.5-7.5L2 12l7.5-2.5L12 2z"></path><path d="M18 3l1 3 3 1-3 1-1 3-1-3-3-1 3-1 1-3z"></path>`,
	}

	stampsHTML := ""
	for _, stamp := range stamps {
		aliasUpper := strings.ToUpper(template.HTMLEscapeString(stamp.Alias))

		// Generate icon HTML (SVG or flag image)
		var iconHTML string
		if strings.HasPrefix(stamp.Icon, "flag:") {
			// Extract flag code (e.g., "flag:us" -> "us")
			flagCode := strings.TrimPrefix(stamp.Icon, "flag:")
			iconHTML = fmt.Sprintf(`<img src="/assets/flags/1x1/%s.svg" alt="%s flag" style="width: 100%%; height: 100%%; object-fit: cover;">`,
				template.HTMLEscapeString(flagCode), template.HTMLEscapeString(flagCode))
		} else {
			svgContent := iconSVGs[stamp.Icon]
			fillStyle := "none"
			strokeStyle := stamp.Color
			if stamp.Style == "filled" {
				fillStyle = stamp.Color
				strokeStyle = "none"
			}
			iconHTML = fmt.Sprintf(`<svg class="stamp-icon stamp-style-%s" viewBox="0 0 24 24" width="32" height="32" 
				     style="fill: %s; stroke: %s; stroke-width: 2;">
					%s
				</svg>`,
				template.HTMLEscapeString(stamp.Style), fillStyle, strokeStyle, svgContent)
		}

		// Generate alias HTML (SVG textPath for circle, regular div for others)
		var aliasHTML string
		if stamp.Shape == "circle" {
			// Use SVG textPath for arcing text on circles - arc goes along bottom of circle
			aliasHTML = fmt.Sprintf(`<svg class="stamp-alias-svg" viewBox="0 0 100 100" style="position: absolute; top: 0; left: 0; width: 100%%; height: 100%%; pointer-events: none;">
				<defs>
					<path id="alias-path-%d" d="M 20,75 A 30,30 0 0,0 80,75" />
				</defs>
				<text style="fill: %s; font-size: 7px; font-weight: 800; letter-spacing: 0.2em; text-transform: uppercase; text-anchor: middle;">
					<textPath href="#alias-path-%d" startOffset="50%%">%s</textPath>
				</text>
			</svg>`, stamp.ID, template.HTMLEscapeString(stamp.Color), stamp.ID, aliasUpper)
		} else {
			aliasHTML = fmt.Sprintf(`<div class="stamp-alias" style="color: %s;">%s</div>`,
				template.HTMLEscapeString(stamp.Color), aliasUpper)
		}

		stampsHTML += fmt.Sprintf(`
			<div class="graffiti-stamp stamp-shape-%s stamp-border-%s" 
			     style="left: %f%%; top: %f%%;"
			     title="%s">
				<div class="stamp-badge" style="border-color: %s; %s position: relative;">
					<div class="stamp-icon-container" style="border-color: %s; %s">
						%s
					</div>
					%s
				</div>
			</div>
		`, template.HTMLEscapeString(stamp.Shape),
			template.HTMLEscapeString(stamp.Border),
			stamp.PosX, stamp.PosY,
			template.HTMLEscapeString(stamp.Alias),
			template.HTMLEscapeString(stamp.Color),
			getBorderStyle(stamp.Border),
			template.HTMLEscapeString(stamp.Color),
			getBorderStyle(stamp.Border),
			iconHTML,
			aliasHTML)
	}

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
		<div class="article-divider"></div>
		<div class="graffiti-wall-section">
			<div class="graffiti-wall-header">
				<h3>Graffiti Wall</h3>
				<button type="button" class="customize-stamp-btn" onclick="document.getElementById('stamp-dialog').showModal()">
					<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
						<path d="M20 14.66V20a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h5.34"></path>
						<polygon points="18 2 22 6 12 16 8 16 8 12 18 2"></polygon>
					</svg>
					Customize Stamp
				</button>
			</div>
			<div class="graffiti-wall" onclick="placeStamp(event)" data-article-slug="%s" onmousemove="updateStampCursor(event)" onmouseenter="showStampCursor()" onmouseleave="hideStampCursor()">
				<div class="stamp-cursor stamp-shape-circle stamp-border-solid" id="stamp-cursor">
					<div class="stamp-cursor-badge" style="border-color: #ff6b9d; border-style: solid;">
						<div class="stamp-cursor-icon-container" style="border-color: #ff6b9d; border-style: solid;">
							<svg class="stamp-icon stamp-style-filled" viewBox="0 0 24 24" width="32" height="32" style="fill: #ff6b9d; stroke: none;">
								<path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"></path>
							</svg>
						</div>
					</div>
				</div>
				<div class="graffiti-wall-hint">Customize your stamp, then click anywhere to place it!</div>
				<div class="graffiti-grid">
					%s
				</div>
				%s
			</div>
		</div>
	`, titleHTML,
		template.HTMLEscapeString(article.Description),
		template.HTMLEscapeString(article.Author),
		article.PublishedAt.Format("Jan 2, 2006"),
		imageURL,
		template.HTMLEscapeString(article.Title),
		string(buf),
		template.JSEscapeString(slug),
		generateGraffitiGrid(),
		stampsHTML)

	// Cache the rendered HTML for future requests
	renderedArticleCacheMutex.Lock()
	renderedArticleCache[slug] = html
	renderedArticleCacheMutex.Unlock()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

// GetLatestArticleHTML returns the latest article as a preview card for HTMX
//
//encore:api public raw method=GET path=/htmx/latest-article
func GetLatestArticleHTML(w http.ResponseWriter, req *http.Request) {
	rows, err := db.Query(req.Context(), `
		SELECT id, slug, title, published_at
		FROM articles
		ORDER BY published_at DESC
		LIMIT 4
	`)
	if err != nil {
		http.Error(w, "Failed to load latest articles", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var articles []struct {
		ID          int64
		Slug        string
		Title       string
		PublishedAt time.Time
	}

	for rows.Next() {
		var a struct {
			ID          int64
			Slug        string
			Title       string
			PublishedAt time.Time
		}
		if err := rows.Scan(&a.ID, &a.Slug, &a.Title, &a.PublishedAt); err != nil {
			continue
		}
		articles = append(articles, a)
	}

	if len(articles) == 0 {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<div class="no-articles">No articles yet. Check back soon!</div>`))
		return
	}

	html := `<div class="article-cards-container">`

	for i, article := range articles {
		// Process title through markdown for icon support
		var titleBuffer bytes.Buffer
		titleHTML := article.Title
		if err := md.Convert([]byte(article.Title), &titleBuffer); err == nil {
			titleHTML = strings.TrimPrefix(titleBuffer.String(), "<p>")
			titleHTML = strings.TrimSuffix(titleHTML, "</p>\n")
		}

		html += fmt.Sprintf(`
			<a href="/blog?article=%s" class="article-preview-card" data-index="%d">
				<h3>%s</h3>
				<span class="article-date">%s</span>
			</a>
		`, template.URLQueryEscaper(article.Slug),
			i,
			titleHTML,
			article.PublishedAt.Format("Jan 2, 2006"))
	}

	html += `</div>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}
