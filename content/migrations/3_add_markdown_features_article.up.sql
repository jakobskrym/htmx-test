-- Add article showcasing markdown features including tables and country flags
INSERT INTO articles (title, description, content, author, slug, created_at) VALUES (
    'Markdown Features :country-se:',
    'Exploring markdown tables and country flag icons',
    '# Exploring Markdown Tables and Flags

This article demonstrates various markdown features including tables and country flag icons.

## Country Flags

You can use country flags inline like this: :country-se: :country-us: :country-gb: :country-de: :country-fr:

Or use 1x1 format: :country-se-1x1: :country-us-1x1: :country-gb-1x1:

## Markdown Tables

Here''s a comparison table of Nordic countries:

| Country | Capital | Population (millions) | Flag |
|---------|---------|----------------------|------|
| Sweden | Stockholm | 10.5 | :country-se: |
| Norway | Oslo | 5.5 | :country-no: |
| Denmark | Copenhagen | 5.9 | :country-dk: |
| Finland | Helsinki | 5.6 | :country-fi: |
| Iceland | Reykjavik | 0.4 | :country-is: |

## Features Showcase

### Regular Icons

You can still use regular icons: :star: :heart: :fire:

### Company Logos

Display company logos inline: :logo-google.com: :logo-github.com: :logo-microsoft.com: :logo-apple.com:

### Mixed Content Table

| Feature | Supported | Icon |
|---------|-----------|------|
| Tables | Yes | :star: |
| Flags | Yes | :country-se: |
| Inline Icons | Yes | :heart: |
| Code Blocks | Yes | :fire: |

## Code Example

```javascript
// Country flags work great in documentation
const countries = {
  sweden: "se",
  norway: "no",
  denmark: "dk"
};
```

## Mermaid Diagrams

You can create flowcharts and diagrams:

```mermaid
graph TD
    A[Start] --> B{Is it working?}
    B -->|Yes| C[Great!]
    B -->|No| D[Debug]
    D --> B
    C --> E[Deploy]
```

And sequence diagrams:

```mermaid
sequenceDiagram
    participant User
    participant Frontend
    participant Backend
    participant Database
    
    User->>Frontend: Request article
    Frontend->>Backend: GET /articles
    Backend->>Database: Query
    Database-->>Backend: Article data
    Backend-->>Frontend: JSON response
    Frontend-->>User: Render article
```

## Conclusion

The combination of markdown tables and inline icons (including country flags) creates rich, visual content that''s still easy to write and maintain.',
    'Jakob Nordfeldt',
    'markdown-features',
    NOW()
);
