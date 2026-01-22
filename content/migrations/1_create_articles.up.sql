CREATE TABLE articles (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    content TEXT NOT NULL,
    author TEXT NOT NULL,
    published_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Create an index for faster queries
CREATE INDEX idx_articles_published_at ON articles(published_at DESC);

-- Insert some sample articles with markdown content
INSERT INTO articles (title, description, content, author, published_at) VALUES
(
    'Getting Started with HTMX',
    'Learn the basics of building dynamic web applications with HTMX',
    '# Introduction to HTMX

HTMX is a **powerful library** that allows you to access modern browser features directly from HTML, without writing JavaScript.

## Key Features

- AJAX requests via HTML attributes
- CSS transitions
- WebSockets support
- Server-Sent Events

## Why HTMX?

HTMX makes it incredibly easy to build dynamic, interactive web applications while keeping your code simple and maintainable.

```html
<button hx-get="/api/data" hx-target="#result">
    Load Data
</button>
```

This approach keeps your frontend code _clean_ and _declarative_.',
    'Jane Doe',
    NOW() - INTERVAL '24 hours'
),
(
    'Building Backend Services with Encore',
    'A comprehensive guide to building scalable backend services',
    '# Encore Backend Framework

Encore is a **modern backend framework** that simplifies building distributed systems and microservices.

## Core Benefits

1. Automatic API documentation
2. Built-in infrastructure provisioning
3. Distributed tracing out of the box
4. Type-safe service communication

## Getting Started

```go
//encore:api public method=GET path=/hello/:name
func Hello(ctx context.Context, name string) (*Response, error) {
    return &Response{Message: "Hello " + name}, nil
}
```

The framework uses **static analysis** to understand your application structure and automatically provisions resources like:

- Databases
- Caches
- Pub/Sub topics

> Focus on writing business logic instead of boilerplate code!',
    'John Smith',
    NOW() - INTERVAL '48 hours'
),
(
    'The Power of Progressive Enhancement',
    'Why starting with HTML makes better web applications',
    '# Progressive Enhancement Philosophy

Progressive enhancement is a design philosophy that emphasizes building a solid foundation with HTML and CSS, then layering on JavaScript to enhance the user experience.

## The Three Layers

### 1. HTML (Content)
The foundation - semantic markup that works everywhere.

### 2. CSS (Presentation)
Visual styling that enhances the experience.

### 3. JavaScript (Behavior)
Interactive enhancements for capable browsers.

## Why It Matters

This approach ensures that your application works for **everyone**, regardless of their:

- Browser capabilities
- Network conditions
- Device limitations
- Accessibility needs

HTMX perfectly embodies this philosophy by allowing you to add interactivity through HTML attributes while maintaining a functional baseline experience.

_Build for the web, not against it._',
    'Alice Johnson',
    NOW() - INTERVAL '72 hours'
);
