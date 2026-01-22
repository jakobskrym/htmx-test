# HTMX Article Explorer

A simple web application demonstrating HTMX with an Encore backend. Browse and read articles with dynamic content loading.

## Features

- 📚 Browse a list of articles
- 📖 Read article content dynamically
- ⚡ Fast, server-rendered HTML with HTMX
- 🎨 Clean, modern UI with responsive design

## Architecture

### Backend (Encore)
- **Content Service** (`/content`): Manages articles and provides both JSON and HTML endpoints
  - `/content/articles` - JSON API for listing articles
  - `/content/articles/:id` - JSON API for getting a single article
  - `/htmx/articles` - HTML fragment for article list
  - `/htmx/articles/:id` - HTML fragment for article detail

- **Frontend Service** (`/frontend`): Serves static HTML files
  - `/` - Main application page

### Frontend (HTMX)
- Static HTML with embedded styles
- HTMX for dynamic content loading
- No JavaScript framework required
- Progressive enhancement approach

## Running the Application

```bash
# Start the Encore application
encore run

# Or on a different port if 4000 is busy
encore run --port=4001
```

Visit `http://localhost:4000` (or the port you specified) in your browser.

## How It Works

1. **Initial Load**: The browser loads `index.html` from the frontend service
2. **Article List**: HTMX automatically fetches the article list from `/htmx/articles` on page load
3. **Article Selection**: Clicking an article triggers HTMX to fetch that article's content from `/htmx/articles/:id`
4. **Dynamic Updates**: HTMX swaps the HTML content without a full page refresh

## HTMX Attributes Used

- `hx-get`: Makes a GET request to the specified URL
- `hx-trigger`: Specifies when to trigger the request (e.g., "load" for page load)
- `hx-target`: Identifies where to place the response content
- `hx-swap`: Defines how to swap the content (e.g., "innerHTML")

## Customization

### Adding New Articles

Edit `content/content.go` and add new articles to the `articles` slice:

```go
{
    ID:          5,
    Title:       "Your Article Title",
    Description: "Brief description",
    Content:     "Full article content here...",
    Author:      "Your Name",
    PublishedAt: time.Now(),
}
```

### Styling

Modify the `<style>` section in `frontend/static/index.html` to customize the appearance.

## API Endpoints

### JSON Endpoints
```
GET /content/articles          - List all articles (JSON)
GET /content/articles/:id      - Get single article (JSON)
```

### HTMX Endpoints
```
GET /htmx/articles            - Article list HTML fragment
GET /htmx/articles/:id        - Article detail HTML fragment
```

## Technologies

- **[Encore](https://encore.dev)**: Backend framework for Go
- **[HTMX](https://htmx.org)**: High-power tools for HTML
- **Go**: Backend programming language
