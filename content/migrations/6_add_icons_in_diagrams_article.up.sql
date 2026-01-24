-- Add article demonstrating icons and flags in diagrams
INSERT INTO articles (title, description, content, author, slug, created_at) VALUES (
    'Using Icons and Flags in Diagrams',
    'Embed country flags and custom icons directly in your Mermaid and D2 diagrams',
    '# Using Icons and Flags in Diagrams

Enhance your diagrams with inline icons and country flags using simple syntax. Both Mermaid and D2 diagrams support embedding visual elements directly in node labels!

## Icon Syntax

Use the `:icon-name:` syntax within diagram labels:

- **Country Flags**: `:country-se:`, `:country-us:`, `:country-gb:`
- **Custom Icons**: `:concert-icon:`, or any icon from your assets
- **Company Logos**: `:logo-github.com:`, `:logo-google.com:`

## Mermaid Examples

### Basic Flow with Country Flags

```mermaid
graph TD
    A[:country-se: Sweden Office] --> B[:country-us: US Headquarters]
    B --> C[:country-gb: London Branch]
    C --> D[:country-de: Berlin Office]
```

### Decision Flow with Icons

```mermaid
graph TD
    Start[:concert-icon: Start Concert] --> Check{:country-se: Check Venue}
    Check -->|Available| Book[:country-se: Book Swedish Venue]
    Check -->|Full| Alternative[:country-no: Try Norway]
    Book --> Confirm[:concert-icon: Confirm Booking]
    Alternative --> Confirm
```

### Multi-Region Deployment

```mermaid
graph LR
    Deploy[Deploy Application] --> US[:country-us: US East]
    Deploy --> EU[:country-gb: EU West]
    Deploy --> Asia[:country-jp: Asia Pacific]
    US --> Monitor[Monitor Performance]
    EU --> Monitor
    Asia --> Monitor
```

### Service Architecture with Logos

```mermaid
graph TD
    Client[Client App] --> API[:logo-github.com: GitHub API]
    API --> DB[:logo-postgresql.org: PostgreSQL]
    API --> Cache[:logo-redis.io: Redis]
    DB --> Backup[:country-us: US Backup]
    DB --> Replica[:country-eu: EU Replica]
```

## D2 Examples

### Global Network Architecture

```d2
headquarters: :country-us: US Headquarters
europe: :country-de: European Office
asia: :country-jp: Asian Office
australia: :country-au: Australia Branch

headquarters -> europe: Data Sync
headquarters -> asia: Data Sync
headquarters -> australia: Data Sync
europe -> asia: Backup Route
```

### Multi-Cloud Deployment

```d2
aws_us: :country-us: AWS US-East {
  web: Web Servers
  api: API Gateway
}

gcp_eu: :country-gb: GCP Europe {
  web: Web Servers
  api: API Gateway
}

azure_asia: :country-sg: Azure Singapore {
  web: Web Servers
  api: API Gateway
}

cdn: Global CDN

cdn -> aws_us.web
cdn -> gcp_eu.web
cdn -> azure_asia.web
```

### International E-commerce Flow

```d2
customer: :country-se: Swedish Customer

order_system: Order Processing {
  receive: Receive Order
  validate: Validate Payment
  fulfill: :country-se: Local Fulfillment
}

logistics: Shipping {
  local: :country-se: PostNord
  international: :country-de: DHL Express
}

customer -> order_system.receive
order_system.receive -> order_system.validate
order_system.validate -> order_system.fulfill
order_system.fulfill -> logistics.local: Domestic
order_system.fulfill -> logistics.international: International
```

### Service Dependencies with Tech Logos

```d2
frontend: :logo-react.dev: React Frontend
api: :logo-node.js.org: Node.js API
database: :logo-postgresql.org: PostgreSQL
cache: :logo-redis.io: Redis Cache
search: :logo-elasticsearch.co: Elasticsearch

frontend -> api: HTTP/REST
api -> database: SQL Queries
api -> cache: Fast Lookups
api -> search: Full-text Search
```

### Global Content Delivery

```d2
origin: :country-us: Origin Server {
  shape: cylinder
}

cdn: Content Delivery Network {
  us_edge: :country-us: US Edge Servers
  eu_edge: :country-de: EU Edge Servers
  asia_edge: :country-jp: Asia Edge Servers
  au_edge: :country-au: AU Edge Servers
}

users: Global Users {
  us_users: :country-us: US Users
  eu_users: :country-gb: EU Users
  asia_users: :country-cn: Asia Users
  au_users: :country-au: AU Users
}

origin -> cdn.us_edge
origin -> cdn.eu_edge
origin -> cdn.asia_edge
origin -> cdn.au_edge

cdn.us_edge -> users.us_users
cdn.eu_edge -> users.eu_users
cdn.asia_edge -> users.asia_users
cdn.au_edge -> users.au_users
```

### Microservices with Regional Deployment

```d2
api_gateway: API Gateway

services: Microservices {
  auth: :country-us: Auth Service
  users: :country-us: User Service
  orders: :country-eu: Order Service
  inventory: :country-eu: Inventory Service
  payments: :country-us: Payment Service
}

databases: Data Layer {
  auth_db: :country-us: Auth DB {
    shape: cylinder
  }
  users_db: :country-us: Users DB {
    shape: cylinder
  }
  orders_db: :country-eu: Orders DB {
    shape: cylinder
  }
}

api_gateway -> services.auth
api_gateway -> services.users
api_gateway -> services.orders
api_gateway -> services.inventory
api_gateway -> services.payments

services.auth -> databases.auth_db
services.users -> databases.users_db
services.orders -> databases.orders_db
```

## Implementation Details

Icons and flags are embedded using:
- **SVG files** for flags and vector icons
- **Data URLs** for bitmap images
- **foreignObject** elements in the rendered SVG for proper HTML embedding

The icons are automatically sized and positioned within the diagram labels, creating professional-looking technical diagrams with clear visual indicators.

## Best Practices

1. **Use flags sparingly** - Too many can clutter the diagram
2. **Consistent sizing** - Icons are automatically sized to match text
3. **Meaningful placement** - Use icons to highlight important nodes
4. **Color coding** - Combine with D2''s styling for maximum clarity

Create more expressive and informative diagrams with inline icons and flags!',
    'Jakob Nordfeldt',
    'icons-flags-in-diagrams',
    NOW()
);
