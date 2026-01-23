-- Add D2 syntax guide article
INSERT INTO articles (title, description, content, author, slug, created_at) VALUES (
    'Using D2 Syntax Directly',
    'Create diagrams with native D2 syntax for more control and flexibility',
    '# Using D2 Syntax Directly

While Mermaid syntax is convenient, you can also use **D2 syntax directly** for more powerful diagramming capabilities. D2 offers cleaner syntax and more control over your diagram layout.

## What is D2?

D2 is a modern diagram scripting language that turns text into diagrams. It''s designed to be more intuitive than traditional diagram tools while being powerful enough for complex visualizations.

## Basic D2 Syntax

The simplest D2 diagram connects nodes with arrows:

```d2
Start -> Process Data -> Save to Database -> End
```

## Defining Node Labels

Use colons to add labels to nodes:

```d2
server: Web Server
database: PostgreSQL
cache: Redis

server -> database: Queries
server -> cache: Fast Lookups
```

## Shapes and Styles

D2 supports various shapes for different purposes:

```d2
start: {
  label: Begin Process
  shape: oval
}

process: Process Data {
  shape: rectangle
}

decision: Is Valid? {
  shape: diamond
}

cloud_service: API Gateway {
  shape: cloud
}

start -> process -> decision
decision -> cloud_service: Yes
```

## Nested Containers

One of D2''s most powerful features is nested containers:

```d2
aws: Amazon Web Services {
  vpc: Virtual Private Cloud {
    web_tier: Web Servers {
      nginx: NGINX
      app: Application
    }
    
    data_tier: Data Layer {
      postgres: PostgreSQL
      redis: Redis Cache
    }
  }
}

aws.vpc.web_tier.nginx -> aws.vpc.web_tier.app
aws.vpc.web_tier.app -> aws.vpc.data_tier.postgres
aws.vpc.web_tier.app -> aws.vpc.data_tier.redis
```

## Complex Workflow Example

Here''s a more detailed workflow using D2:

```d2
user: Customer

order_system: Order Processing {
  receive: Receive Order
  inventory: Check Inventory
  payment: Process Payment
  shipping: Ship Order
}

notification: Notification Service
warehouse: Warehouse System

user -> order_system.receive
order_system.receive -> order_system.inventory

order_system.inventory -> order_system.payment: Items Available
order_system.inventory -> notification: Out of Stock

order_system.payment -> order_system.shipping: Payment Success
order_system.payment -> notification: Payment Failed

order_system.shipping -> warehouse
order_system.shipping -> notification: Order Shipped
```

## Bidirectional Connections

D2 makes bidirectional relationships clear:

```d2
client: Mobile App
server: API Server
cache: Redis

client <-> server: REST API
server <-> cache: Read/Write
```

## Labels on Connections

Add context to your connections:

```d2
frontend: React App
backend: Go API
database: PostgreSQL

frontend -> backend: HTTP Requests\nJSON Responses
backend -> database: SQL Queries\nPrepared Statements
```

## Multiple Paths

Show complex routing logic:

```d2
request: Incoming Request

router: Request Router {
  api_route: /api/*
  static_route: /static/*
  admin_route: /admin/*
}

api_handler: API Handler
file_server: Static Files
admin_panel: Admin Dashboard

request -> router
router.api_route -> api_handler
router.static_route -> file_server
router.admin_route -> admin_panel

database: Database
auth: Auth Service

api_handler -> database
api_handler -> auth
admin_panel -> database
admin_panel -> auth
```

## Advanced Shapes

D2 supports many specialized shapes for different diagram types:

```d2
user: End User {
  shape: person
}

database: Main Database {
  shape: cylinder
  style.multiple: true
}

cache: Cache Layer {
  shape: stored_data
}

web_ui: Web Interface {
  shape: hexagon
}

docs: Documentation {
  shape: page
  style.multiple: true
}

cloud: Cloud Storage {
  shape: cloud
}

user -> web_ui
web_ui -> cache
web_ui -> database
web_ui -> docs: reference
cache -> database
database -> cloud: backup
```

## Styling and Customization

Control the appearance of your diagram elements:

```d2
important_node: Critical Service {
  style.stroke: "#d63031"
  style.fill: "#fab1a0"
  style.stroke-width: 3
}

optional_connection: Optional Path {
  style.stroke-dash: 3
  style.opacity: 0.5
}

main_server: Main Server {
  width: 200
  height: 100
}

important_node -> main_server: High Priority
main_server -> optional_connection: Low Priority
```

## Complex Network Example

Here''s a real-world network architecture diagram:

```d2
network: {
  cell_tower: Cell Tower {
    satellites: Satellites {
      shape: stored_data
      style.multiple: true
    }

    transmitter: Signal Transmitter

    satellites -> transmitter: send signal
  }

  online_portal: Web Portal {
    ui: User Interface {
      shape: hexagon
    }
  }

  data_processor: Data Center {
    storage: Storage Array {
      shape: cylinder
      style.multiple: true
    }
  }

  cell_tower.transmitter -> data_processor.storage: phone logs
}

user: Mobile User {
  shape: person
  width: 130
}

api_server: API Server
logs: System Logs {
  shape: page
  style.multiple: true
}

user -> network.cell_tower: make call
user -> network.online_portal.ui: access portal {
  style.stroke-dash: 3
}

api_server -> network.online_portal.ui: render UI
api_server -> logs: persist data
network.data_processor -> api_server: process data
```

## Adding Code Blocks

You can include code snippets in your diagrams:

```d2
explanation: |go
  // Initialize AWS session from request context
  awsSession := From(c.Request.Context())
  client := s3.New(awsSession)

  // Set timeout for S3 operations
  ctx, cancelFn := context.WithTimeout(
    c.Request.Context(), 
    AWS_TIMEOUT
  )
  defer cancelFn()
|

api: API Handler -> s3: S3 Storage
explanation -> api: implements
```

## Why Use D2?

**Advantages over Mermaid:**

1. **Cleaner Syntax** - More intuitive and readable
2. **Container Support** - Nest elements for better organization
3. **Rich Shape Library** - Person, cylinder, cloud, hexagon, and more
4. **Advanced Styling** - Colors, dash patterns, opacity, dimensions
5. **Better for Architecture** - Ideal for system diagrams
6. **Code Integration** - Include code blocks in diagrams
7. **Native Support** - Rendered directly without conversion

**When to Use Each:**

- **Mermaid**: Familiar syntax, flowcharts, simple diagrams
- **D2**: Complex systems, nested structures, architectural diagrams, styled visualizations

## Available Shapes

D2 includes these shapes and more:
- `rectangle` (default)
- `square`
- `circle`
- `oval`
- `diamond`
- `hexagon`
- `cylinder` - Perfect for databases
- `stored_data` - Data storage
- `person` - User/actor representation
- `page` - Documents
- `cloud` - Cloud services
- `queue` - Message queues
- `package` - Software packages
- `step` - Process steps

## Implementation

Both Mermaid and D2 diagrams are:
- ✅ Rendered server-side in pure Go
- ✅ Zero JavaScript required
- ✅ Fast and efficient
- ✅ Styled consistently with your theme
- ✅ Fully accessible as SVG

Try both syntaxes and use whichever fits your needs best!',
    'Jakob Nordfeldt',
    'd2-syntax-guide',
    NOW()
);
