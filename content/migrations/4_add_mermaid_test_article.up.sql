-- Add comprehensive Mermaid diagram test article
INSERT INTO articles (title, description, content, author, slug, created_at) VALUES (
    'Flowchart Diagrams with Mermaid',
    'Creating beautiful flowcharts with pure Go rendering',
    '# Flowchart Diagrams with Mermaid

Create beautiful flowcharts using simple Mermaid syntax, rendered server-side as SVG with zero JavaScript!

## Basic Flowchart

The simplest flowchart with rectangular nodes:

```mermaid
graph TD
    A[Start] --> B[Process Data]
    B --> C[Save to Database]
    C --> D[End]
```

## Decision Trees

Use diamond shapes for decision points:

```mermaid
graph TD
    A[Start Application] --> B{User Logged In?}
    B -->|Yes| C[Load Dashboard]
    B -->|No| D[Show Login Page]
    D --> E[User Enters Credentials]
    E --> F{Valid Credentials?}
    F -->|Yes| C
    F -->|No| G[Show Error Message]
    G --> D
    C --> H[End]
```

## Complex Workflow

A more detailed business process flow:

```mermaid
graph TD
    A[Receive Order] --> B[Check Inventory]
    B --> C{Items Available?}
    C -->|Yes| D[Process Payment]
    C -->|No| E[Notify Customer]
    E --> F[Suggest Alternatives]
    F --> G{Customer Accepts?}
    G -->|Yes| D
    G -->|No| H[Cancel Order]
    D --> I{Payment Successful?}
    I -->|Yes| J[Ship Order]
    I -->|No| K[Contact Customer]
    K --> D
    J --> L[Send Confirmation]
    L --> M[End]
    H --> M
```

## Horizontal Layout

Use `graph LR` for left-to-right flow:

```mermaid
graph LR
    A[Input] --> B[Validation]
    B --> C[Processing]
    C --> D[Output]
```

## Development Pipeline

Visualizing a CI/CD pipeline:

```mermaid
graph TD
    A[Code Commit] --> B[Run Tests]
    B --> C{Tests Pass?}
    C -->|Yes| D[Build Application]
    C -->|No| E[Notify Developer]
    E --> A
    D --> F{Build Success?}
    F -->|Yes| G[Deploy to Staging]
    F -->|No| E
    G --> H[Run Integration Tests]
    H --> I{Tests Pass?}
    I -->|Yes| J[Deploy to Production]
    I -->|No| E
    J --> K[Monitor Metrics]
```

## Rounded Nodes

Use parentheses for rounded rectangle nodes:

```mermaid
graph TD
    A(Start) --> B(Initialize)
    B --> C(Execute)
    C --> D(Complete)
```

## Multi-path Flow

Showing multiple execution paths:

```mermaid
graph TD
    A[Request] --> B{Route}
    B -->|API| C[API Handler]
    B -->|Static| D[Static Files]
    B -->|404| E[Error Page]
    C --> F[Database]
    F --> G[Response]
    D --> G
    E --> G
    G --> H[End]
```

## Implementation Notes

All diagrams are rendered **server-side in pure Go** with:
- Zero external dependencies
- No Node.js or Chromium required
- Fast rendering with automatic layout
- Clean SVG output
- Fully styled with CSS

Perfect for documentation, technical blogs, and visual storytelling!',
    'Jakob Nordfeldt',
    'flowchart-diagrams-guide',
    NOW()
);
