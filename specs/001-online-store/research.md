# Research: Mini Storefront - Online Store

**Feature**: 001-online-store  
**Created**: 2026-02-08  
**Status**: Complete

## Overview

This document consolidates research findings for implementing an e-commerce storefront with Go/Fiber backend, Next.js frontend, and SQLite storage. All technical unknowns from the implementation plan have been resolved.

## Technology Decisions

### Backend Framework: Go + Fiber

**Decision**: Use Go 1.21+ with Fiber v2 web framework

**Rationale**:
- **Performance**: Fiber is built on fasthttp, providing excellent throughput (100k+ req/s) with low memory footprint, easily meeting <200ms p95 requirement
- **Simplicity**: Express-like API reduces learning curve, minimal boilerplate for REST endpoints
- **Type Safety**: Go's static typing prevents runtime errors, enhances maintainability
- **Concurrency**: Go's goroutines handle multiple requests efficiently with minimal overhead
- **Ecosystem**: Mature libraries for SQLite (GORM), testing (testify), and middleware

**Alternatives Considered**:
- **Node.js + Express**: Rejected due to single-threaded limitations and higher memory usage under load
- **Gin**: Rejected because Fiber has better performance benchmarks and more modern API
- **Echo**: Rejected in favor of Fiber's better documentation and community adoption

**Best Practices**:
- Use middleware for CORS, logging, and error handling
- Implement repository pattern for data access abstraction
- Use dependency injection for testability
- Structure handlers as thin controllers, business logic in services
- Use context for request-scoped values and cancellation

### Frontend Framework: Next.js 14 + shadcn/ui

**Decision**: Use Next.js 14 with app router, shadcn/ui (Tailwind CSS + Radix UI)

**Rationale**:
- **Performance**: App router with React Server Components reduces client bundle size, achieves <2s TTI
- **SEO**: Server-side rendering improves search engine visibility for product pages
- **Developer Experience**: File-based routing, automatic code splitting, hot module replacement
- **Design System**: shadcn/ui provides accessible, customizable components built on Radix UI primitives
- **Accessibility**: Radix UI ensures WCAG 2.1 AA compliance out of the box
- **Styling**: Tailwind CSS utility-first approach with zero runtime, optimized bundle size

**Alternatives Considered**:
- **Create React App**: Rejected due to lack of SSR/SSG capabilities
- **Remix**: Rejected due to less mature ecosystem compared to Next.js
- **Material-UI**: Rejected in favor of shadcn/ui's smaller bundle size and easier customization
- **Chakra UI**: Rejected due to larger runtime bundle compared to Radix UI

**Best Practices**:
- Use server components for data fetching (categories, products)
- Use client components only when interactivity needed (cart, forms)
- Implement optimistic UI updates for cart operations
- Use Next.js Image component for optimized image loading
- Leverage route prefetching for instant navigation
- Use React Query for API state management and caching

### Database: SQLite

**Decision**: Use SQLite with GORM as ORM

**Rationale**:
- **Simplicity**: Single file database, zero configuration, no separate server process
- **Performance**: Excellent read performance (<100ms queries) for catalog data, sufficient for 100 concurrent users
- **Portability**: Database file can be version-controlled with seed data
- **Cost**: No hosting costs for database server
- **ACID Compliance**: Full transactional support for order creation

**Alternatives Considered**:
- **PostgreSQL**: Rejected as overkill for read-heavy workload with fixed product data
- **MySQL**: Rejected for same reasons as PostgreSQL
- **In-memory store (Redis)**: Rejected due to lack of persistence guarantees

**Best Practices**:
- Use GORM migrations for schema management
- Enable WAL mode for better concurrent read performance
- Create indexes on foreign keys and frequently queried fields
- Use transactions for order creation to ensure data consistency
- Regular database backups even though data is pre-populated

### Cart Management: Browser localStorage

**Decision**: Store cart in browser localStorage, no backend persistence

**Rationale**:
- **Simplicity**: No backend sessions, reduces server complexity
- **Stateless API**: Backend remains stateless, easier to scale horizontally
- **Performance**: Instant cart updates without network requests
- **User Experience**: Cart persists across browser sessions automatically

**Alternatives Considered**:
- **Backend sessions**: Rejected due to added complexity and session management overhead
- **Database cart storage**: Rejected as unnecessary without user accounts
- **Cookies**: Rejected due to 4KB size limit, insufficient for multiple cart items

**Best Practices**:
- Implement cart validation on checkout (verify product IDs, prices)
- Handle localStorage not available (privacy mode)
- Provide fallback to sessionStorage if localStorage full
- Sync cart state with React Context for global access
- Implement cart expiration (e.g., 30 days) to prevent stale data

## API Design Patterns

### RESTful Endpoints

**Decision**: Standard REST conventions with JSON responses

**Rationale**:
- **Familiarity**: REST is well-understood, easy for frontend to consume
- **Tooling**: Excellent support in Fiber and Next.js fetch
- **Simplicity**: No need for GraphQL complexity given straightforward data requirements

**Endpoint Structure**:
```
GET    /api/v1/categories           # List all categories
GET    /api/v1/categories/:id       # Get category details
GET    /api/v1/products              # List products (with category filter)
GET    /api/v1/products/:id          # Get product details
POST   /api/v1/orders                # Create order (checkout)
GET    /api/v1/orders/:id            # Get order details (confirmation)
```

**Best Practices**:
- Version API with `/v1` prefix for future compatibility
- Use HTTP status codes correctly (200, 201, 400, 404, 500)
- Return consistent error format: `{"error": {"code": "...", "message": "..."}}`
- Use pagination for product lists (query params: `?page=1&limit=20`)
- Include CORS headers for frontend origin

## Testing Strategy

### Backend Testing

**Unit Tests** (Go testing + testify):
- Service layer business logic (cart calculations, order validation)
- Repository methods with mock database
- Utility functions and helpers
- Target: 80% coverage

**Integration Tests**:
- API endpoints with test database
- Full request/response cycle
- Database interactions with real SQLite (in-memory)
- Middleware behavior

**Tools**:
- `testing` package (built-in)
- `testify/assert` for assertions
- `testify/mock` for mocking dependencies
- `sqlmock` for database mocking

### Frontend Testing

**Unit Tests** (Jest + React Testing Library):
- Component rendering with various props
- Cart management functions
- Form validation logic
- API client functions (mocked)
- Target: 80% coverage

**E2E Tests** (Playwright):
- Complete purchase journey (browse → cart → checkout → confirmation)
- Category navigation and product filtering
- Cart operations (add, update quantity, remove)
- Form validation and error handling
- Responsive design across viewports

**Tools**:
- Jest for unit tests
- React Testing Library for component testing
- Playwright for E2E tests
- MSW (Mock Service Worker) for API mocking

## Performance Optimization

### Backend Optimizations

1. **Database Indexing**:
   - Index on `products.category_id` for category filtering
   - Index on `products.id` (primary key, automatic)
   - Composite index on `order_items(order_id, product_id)`

2. **Query Optimization**:
   - Use GORM `Preload` for eager loading relationships
   - Implement pagination to limit result sets
   - Use `Select` to fetch only needed columns

3. **Caching** (future enhancement):
   - Cache product/category lists in-memory (Redis if needed)
   - Cache invalidation not needed (fixed data)

### Frontend Optimizations

1. **Next.js Features**:
   - Static generation (SSG) for homepage and category pages
   - Server components for data fetching (zero client JS)
   - Dynamic imports for heavy components
   - Image optimization with `next/image`

2. **Bundle Optimization**:
   - Tree shaking via ES modules
   - Code splitting by route
   - Dynamic imports for cart/checkout (not needed on homepage)
   - Minimize external dependencies

3. **Perceived Performance**:
   - Skeleton screens during loading
   - Optimistic UI updates for cart
   - Prefetch product pages on hover
   - Progressive image loading

## Docker Containerization

### Container Strategy

**Decision**: Docker Compose with three containers (backend, frontend, API docs)

**Rationale**:
- **Consistency**: Eliminates "works on my machine" issues across team
- **Isolation**: Each service runs in isolated environment with own dependencies
- **Portability**: Deploy anywhere Docker runs (local, staging, production, cloud)
- **Simplicity**: Single `docker-compose up` command starts entire stack
- **Development Parity**: Production-like environment locally reduces deployment surprises

**Architecture**:

1. **Backend Container** (`storefront-backend`)
   - Multi-stage build: golang:1.21-alpine (build) → alpine:latest (runtime)
   - Image optimization: ~800MB → ~30MB final size
   - Includes SQLite database with pre-populated seed data
   - CGO_ENABLED=1 required for SQLite C bindings
   - Health check endpoint for dependency orchestration
   - Volume mount for database persistence

2. **Frontend Container** (`storefront-frontend`)
   - Base image: node:18-alpine throughout
   - Next.js standalone output (excludes unused dependencies)
   - Production optimizations: minification, tree-shaking
   - Environment variables for API URL configuration
   - Depends on backend health check before starting

3. **API Documentation Container** (`storefront-docs`)
   - Official image: swaggerapi/swagger-ui:latest (~50MB)
   - Volume mount for OpenAPI specifications
   - Multi-spec support via URLS environment variable
   - Zero custom code, pure configuration approach
   - Accessible at http://localhost:8081

**Alternatives Considered**:
- **Kubernetes**: Overkill for this scale, adds unnecessary complexity and learning curve
- **Single Container with Supervisord**: Violates single-responsibility principle, harder to debug
- **Manual Deployment**: Error-prone, not reproducible, environment drift issues
- **VM-based**: Heavier resource usage (~GB) vs containers (~MB), slower startup

**Networking**:
- Internal Docker network: `storefront-network`
- Services communicate via service names (e.g., `http://backend:8080`)
- External access via published ports: 3000 (frontend), 8080 (backend), 8081 (docs)
- No exposed database port (SQLite is file-based, accessed via volume)

**Data Persistence**:
- Volume mount: `./backend/db:/app/db`
- SQLite database survives container restarts
- Seed data included in Docker image for fresh deployments
- Development: direct file mount for live editing
- Production: named volume `storefront-data` for managed persistence

**Image Optimization Techniques**:
- Multi-stage builds separate build dependencies from runtime
- Alpine Linux base (~5MB) vs standard images (~200MB+)
- Static Go binary with no runtime dependencies
- Next.js standalone output removes node_modules duplication
- .dockerignore excludes test files, docs, and git metadata

**Development vs Production**:
- Development: `docker-compose.dev.yml` with volume mounts for hot-reload
- Production: `docker-compose.yml` with optimized builds, no source code mounts
- Compose override pattern allows shared base configuration
- Development enables debug logging and ports

## API Documentation Hosting

### Swagger UI Solution

**Decision**: Swagger UI container serving OpenAPI 3.0 specifications

**Rationale**:
- **Interactive Testing**: "Try It Out" functionality tests APIs directly from browser
- **Standards Compliance**: OpenAPI 3.0 is industry standard, widely adopted
- **Client Generation**: Can auto-generate SDKs in various languages from specs
- **Self-Documenting**: Existing contract files serve dual purpose
- **Zero Maintenance**: Pre-built Docker image, no custom code to maintain
- **Version Control**: API specs are versioned alongside code

**Alternatives Considered**:
- **Redoc**: Beautiful rendering but read-only, lacks interactive testing
- **Stoplight Elements**: Requires npm dependency, adds frontend bundle size
- **Custom Documentation**: High maintenance overhead, reinventing the wheel
- **Postman Collections**: Not browsable, requires Postman installation

**Implementation**:
```yaml
api-docs:
  image: swaggerapi/swagger-ui:latest
  ports:
    - "8081:8080"
  volumes:
    - ./specs/001-online-store/contracts:/usr/share/nginx/html/api
  environment:
    - URLS=[{"url":"/api/products-api.yaml","name":"Products API"},{"url":"/api/orders-api.yaml","name":"Orders API"}]
```

**Features**:
- Multi-specification support (Products API + Orders API)
- Syntax highlighting for request/response examples
- Authentication testing (when added later)
- Schema validation display
- Example generation from schemas

## Accessibility Implementation

### WCAG 2.1 Level AA Requirements

**Keyboard Navigation**:
- All interactive elements focusable
- Logical tab order
- Skip to content link
- Focus indicators (visible outline)

**Screen Reader Support**:
- Semantic HTML (`<nav>`, `<main>`, `<article>`)
- ARIA labels for icon buttons
- ARIA live regions for cart updates
- Alt text for images (product photos)

**Color Contrast**:
- 4.5:1 for normal text
- 3:1 for large text
- Use Tailwind's accessible color palette

**Radix UI Benefits**:
- Built-in keyboard navigation
- ARIA attributes automatically applied
- Focus management for modals/dialogs
- Roving tabindex for radio groups

### Testing Accessibility

- Use axe DevTools for automated scanning
- Manual keyboard navigation testing
- Screen reader testing (NVDA/JAWS)
- Color contrast verification with browser tools

## Security Considerations

### Input Validation

**Backend**:
- Validate all request payloads with struct tags
- Sanitize string inputs to prevent SQLi (GORM handles this)
- Validate product IDs exist before order creation
- Validate quantities (1-999 range)
- Validate email format

**Frontend**:
- Use Zod or Yup for form schema validation
- Client-side validation for immediate feedback
- Always validate on backend (never trust client)

### CORS Configuration

```go
app.Use(cors.New(cors.Config{
    AllowOrigins: "http://localhost:3000", // Frontend URL
    AllowMethods: "GET,POST,PUT,DELETE",
    AllowHeaders: "Content-Type",
}))
```

### Data Protection

- No sensitive data stored (no payment info)
- Simulated payment requires no credentials
- Order data includes email (not PII under GDPR with consent)
- SQLite file permissions (read/write for app only)

## Deployment Considerations

### Development Setup

**Backend**:
```bash
cd backend
go mod download
go run cmd/server/main.go
# Runs on http://localhost:8080
```

**Frontend**:
```bash
cd frontend
npm install
npm run dev
# Runs on http://localhost:3000
```

### Production Build

**Backend**:
- Compile static binary: `go build -o storefront-api cmd/server/main.go`
- Deploy to any server (Linux/Docker)
- Use systemd or Docker for process management
- Environment variables for configuration (port, DB path, CORS origin)

**Frontend**:
- Build: `npm run build`
- Deploy to Vercel, Netlify, or any static host
- Set API URL environment variable
- Enable CDN for static assets

### Environment Variables

**Backend** (`.env`):
```
PORT=8080
DB_PATH=./db/store.db
CORS_ORIGIN=http://localhost:3000
LOG_LEVEL=info
```

**Frontend** (`.env.local`):
```
NEXT_PUBLIC_API_URL=http://localhost:8080
```

## Migration Strategy

### Database Seeding

1. Create migration files for schema
2. Create seed data file (JSON or SQL)
3. Import seed data on first run
4. Provide sample products/categories for demo

**Sample Seed Data**:
```sql
-- Categories
INSERT INTO categories (id, name, description) VALUES
  (1, 'Electronics', 'Electronic devices and accessories'),
  (2, 'Clothing', 'Fashion and apparel'),
  (3, 'Books', 'Books and educational materials');

-- Products
INSERT INTO products (id, name, description, price, category_id) VALUES
  (1, 'Wireless Mouse', 'Ergonomic wireless mouse', 29.99, 1),
  (2, 'USB-C Cable', 'Fast charging USB-C cable', 12.99, 1),
  (3, 'Cotton T-Shirt', 'Comfortable cotton t-shirt', 19.99, 2);
```

## Summary of Decisions

| Area | Decision | Key Benefit |
|------|----------|-------------|
| Backend Framework | Go + Fiber | High performance, low latency |
| Frontend Framework | Next.js 14 | SSR/SSG, optimal performance |
| UI Library | shadcn/ui | Accessible, customizable, small bundle |
| Database | SQLite + GORM | Simple, fast reads, portable |
| Cart Storage | localStorage | Stateless API, instant updates |
| API Style | REST/JSON | Simple, familiar, well-tooled |
| Testing | Go testing, Jest, Playwright | Comprehensive coverage |
| Styling | Tailwind CSS | Utility-first, zero runtime |

All technical unknowns resolved. Ready for Phase 1: Design & Contracts.
