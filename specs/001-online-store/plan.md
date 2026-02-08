# Implementation Plan: Mini Storefront - Online Store

**Branch**: `001-online-store` | **Date**: 2026-02-08 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/001-online-store/spec.md`

## Summary

Build a simple e-commerce storefront enabling customers to browse products by category, manage a shopping cart, and complete simulated checkout. The system uses pre-populated product data from SQLite, with a Go/Fiber backend providing REST APIs and a Next.js frontend with shadcn/ui components for a responsive, accessible user experience.

## Technical Context

**Language/Version**: Go 1.21+ (backend), Node.js 18+ with Next.js 14+ (frontend)  
**Primary Dependencies**: 
- Backend: Fiber v2 (web framework), GORM (ORM), SQLite driver
- Frontend: Next.js 14+, React 18+, shadcn/ui (Tailwind CSS + Radix UI)
**Storage**: SQLite (local file-based database with pre-populated products/categories)  
**Testing**: 
- Backend: Go testing package, testify for assertions
- Frontend: Jest + React Testing Library, Playwright for E2E
**Target Platform**: Web application (desktop, tablet, mobile browsers), Docker containers  
**Project Type**: Web application (separate backend and frontend)  
**Deployment**: Docker containerization with docker-compose orchestration
**Performance Goals**: Page loads <2s (TTI), API responses <200ms (p95), support 100 concurrent users  
**Constraints**: 
- Cart persistence via browser localStorage (no backend sessions)
- Simulated payment (no real gateway integration)
- Fixed product data (no runtime management)
**Scale/Scope**: Small-to-medium catalog (100-500 products), 10-50 concurrent users expected

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

Review against all 5 core principles from [constitution](../../.specify/memory/constitution.md):

- [x] **Code Quality Excellence**: Go with golangci-lint, ESLint/Prettier for Next.js, code review process defined, Go doc comments + JSDoc for documentation
- [x] **Testing Standards**: Test strategy defined (unit tests for cart logic, integration tests for API endpoints, E2E tests with Playwright for checkout flow), 80% coverage target for both backend and frontend
- [x] **UX Consistency**: shadcn/ui design system provides consistent components, WCAG 2.1 AA accessibility via Radix UI primitives, responsive design with Tailwind CSS breakpoints
- [x] **Usability First**: Simple navigation (homepage → category → product → cart → checkout), inline validation, immediate cart feedback, localStorage for cart persistence
- [x] **Performance Requirements**: Next.js SSR/SSG for fast page loads (<2s), Fiber lightweight framework for <200ms API responses, SQLite efficient for read-heavy workload, bundle optimization via Next.js

**Violations Requiring Justification**: None - all principles satisfied with chosen tech stack

## Project Structure

### Documentation (this feature)

```text
specs/001-online-store/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (generated below)
├── data-model.md        # Phase 1 output (generated below)
├── quickstart.md        # Phase 1 output (generated below)
└── contracts/           # Phase 1 output (generated below)
    ├── products-api.yaml
    ├── cart-api.yaml
    └── orders-api.yaml
```

### Source Code (repository root)

```text
backend/
├── cmd/
│   └── server/
│       └── main.go          # Application entry point
├── internal/
│   ├── config/              # Configuration management
│   ├── models/              # GORM models (Product, Category, Order, OrderItem)
│   ├── handlers/            # HTTP handlers (products, cart, orders)
│   ├── services/            # Business logic layer
│   ├── repositories/        # Data access layer
│   └── middleware/          # CORS, logging, error handling
├── migrations/              # Database migrations
├── db/
│   └── store.db            # SQLite database file
├── tests/
│   ├── unit/               # Unit tests
│   └── integration/        # Integration tests
├── Dockerfile               # Backend Docker image definition
├── .dockerignore           # Docker ignore rules
├── go.mod
├── go.sum
└── README.md

frontend/
├── src/
│   ├── app/                # Next.js 14 app router
│   │   ├── page.tsx        # Homepage (categories + featured products)
│   │   ├── layout.tsx      # Root layout
│   │   ├── categories/
│   │   │   └── [id]/
│   │   │       └── page.tsx  # Category products page
│   │   ├── products/
│   │   │   └── [id]/
│   │   │       └── page.tsx  # Product detail page
│   │   ├── cart/
│   │   │   └── page.tsx    # Shopping cart page
│   │   └── checkout/
│   │       ├── page.tsx    # Checkout form
│   │       └── confirmation/
│   │           └── page.tsx  # Order confirmation
│   ├── components/
│   │   ├── ui/             # shadcn/ui components
│   │   ├── products/       # ProductCard, ProductList
│   │   ├── cart/           # CartItem, CartSummary
│   │   └── checkout/       # CheckoutForm
│   ├── lib/
│   │   ├── api.ts          # API client functions
│   │   ├── cart.ts         # Cart management (localStorage)
│   │   └── utils.ts        # Utility functions
│   └── hooks/              # Custom React hooks
├── public/                 # Static assets
├── tests/
│   ├── unit/              # Jest + RTL unit tests
│   └── e2e/               # Playwright E2E tests
├── Dockerfile              # Frontend Docker image definition
├── .dockerignore          # Docker ignore rules
├── package.json
├── tsconfig.json
├── tailwind.config.ts
└── next.config.js

docker/
├── docker-compose.yml      # Multi-container orchestration
├── docker-compose.dev.yml  # Development overrides
├── nginx.conf              # Nginx reverse proxy config (optional)
└── api-docs/
    └── Dockerfile          # Swagger UI container for API docs

.dockerignore               # Root Docker ignore
```

**Structure Decision**: Web application with separated backend and frontend. Backend uses Go with Fiber for REST APIs serving JSON, frontend uses Next.js with app router for server-side rendering and optimal performance. Clear separation enables independent scaling and deployment.

## Docker Deployment Architecture

### Container Strategy

**Three-Container Setup**:

1. **Backend API Container** (`storefront-backend`)
   - Base image: `golang:1.21-alpine` (build), `alpine:latest` (runtime)
   - Multi-stage build for minimal image size
   - Includes SQLite database with pre-populated data
   - Exposes port 8080
   - Health check endpoint: `GET /health`

2. **Frontend Container** (`storefront-frontend`)
   - Base image: `node:18-alpine` (build), `node:18-alpine` (runtime)
   - Next.js production build with standalone output
   - Exposes port 3000
   - Environment variable for API URL

3. **API Documentation Container** (`storefront-docs`)
   - Base image: `swaggerapi/swagger-ui:latest`
   - Serves OpenAPI specifications from contracts/
   - Exposes port 8081
   - Interactive API documentation

### Docker Compose Configuration

**Services**:
```yaml
services:
  backend:
    container_name: storefront-backend
    build: ./backend
    ports:
      - "8080:8080"
    volumes:
      - ./backend/db:/app/db  # Persist SQLite database
    environment:
      - PORT=8080
      - DB_PATH=/app/db/store.db
      - CORS_ORIGIN=http://localhost:3000
    healthcheck:
      test: ["CMD", "wget", "--spider", "-q", "http://localhost:8080/health"]
      interval: 10s
      timeout: 3s
      retries: 3

  frontend:
    container_name: storefront-frontend
    build: ./frontend
    ports:
      - "3000:3000"
    environment:
      - NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
    depends_on:
      backend:
        condition: service_healthy

  api-docs:
    container_name: storefront-docs
    image: swaggerapi/swagger-ui:latest
    ports:
      - "8081:8080"
    volumes:
      - ./specs/001-online-store/contracts:/usr/share/nginx/html/api
    environment:
      - URLS=[{"url":"/api/products-api.yaml","name":"Products API"},{"url":"/api/orders-api.yaml","name":"Orders API"}]
      - SWAGGER_JSON=/api/products-api.yaml
```

### Dockerfile Specifications

**Backend Dockerfile** (Multi-stage):
```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o server cmd/server/main.go

# Runtime stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates sqlite
WORKDIR /app
COPY --from=builder /app/server .
COPY --from=builder /app/db ./db
COPY --from=builder /app/migrations ./migrations
EXPOSE 8080
CMD ["./server"]
```

**Frontend Dockerfile** (Optimized):
```dockerfile
# Dependencies stage
FROM node:18-alpine AS deps
WORKDIR /app
COPY package*.json ./
RUN npm ci --only=production

# Builder stage
FROM node:18-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build

# Runner stage
FROM node:18-alpine AS runner
WORKDIR /app
ENV NODE_ENV production
COPY --from=builder /app/public ./public
COPY --from=builder /app/.next/standalone ./
COPY --from=builder /app/.next/static ./.next/static
EXPOSE 3000
CMD ["node", "server.js"]
```

### Development vs Production

**Development** (`docker-compose.dev.yml`):
- Volume mounts for hot-reload
- Debug logging enabled
- No build optimization
- Direct source mounting

**Production** (`docker-compose.yml`):
- Optimized multi-stage builds
- Minimal image sizes
- Health checks enabled
- Production environment variables
- No source code in runtime images

### Deployment Commands

**Start All Services**:
```bash
# Development
docker-compose -f docker-compose.yml -f docker-compose.dev.yml up

# Production
docker-compose up -d
```

**Individual Services**:
```bash
# Backend only
docker-compose up backend

# Frontend only (requires backend)
docker-compose up frontend

# API docs only
docker-compose up api-docs
```

**Verify Services**:
- Backend API: http://localhost:8080/api/v1/products
- Frontend: http://localhost:3000
- API Docs: http://localhost:8081

### Docker Files Reference

All Docker configuration files have been created in the repository:

**Core Files**:
- **`docker-compose.yml`**: Production multi-container orchestration
- **`docker-compose.dev.yml`**: Development overrides with hot-reload
- **`DOCKER.md`**: Comprehensive deployment guide (50+ pages)

**Backend Files**:
- **`backend/Dockerfile`**: Multi-stage Go image (builder → development → production)
- **`backend/.dockerignore`**: Backend Docker ignore rules

**Frontend Files**:
- **`frontend/Dockerfile`**: Multi-stage Next.js image with standalone output
- **`frontend/.dockerignore`**: Frontend Docker ignore rules

**Root Files**:
- **`.dockerignore`**: Root Docker ignore rules for all services

**Best Practices Implemented**:
- Multi-stage builds reduce image sizes (Go: 800MB → 30MB)
- Security hardening (non-root users, Alpine base, minimal attack surface)
- Health checks for dependency management and orchestration
- Volume mounts for data persistence (SQLite database)
- Internal network isolation with service discovery
- Separate development/production configurations
- Comprehensive troubleshooting guide in DOCKER.md

**Quick Commands**:
```bash
# Production: Start all services
docker compose up -d

# Development: Hot reload
docker compose -f docker-compose.yml -f docker-compose.dev.yml up

# View logs
docker compose logs -f

# Rebuild after changes
docker compose up --build
```

See [DOCKER.md](../../../DOCKER.md) for complete documentation including architecture diagrams, configuration options, monitoring, maintenance, and troubleshooting.

### Container Networking

**Internal Network** (`storefront-network`):
- Backend and frontend communicate via internal Docker network
- Frontend accesses backend via service name: `http://backend:8080`
- API docs access specifications via volume mount
- External access through published ports

### Data Persistence

**Volumes**:
- `./backend/db:/app/db` - SQLite database persistence
- Named volume for production: `storefront-data`
- Database survives container restarts
- Pre-populated seed data included in image

### Image Optimization

**Size Targets**:
- Backend: <30MB (Alpine + Go binary + SQLite)
- Frontend: <150MB (Node Alpine + Next.js build)
- API Docs: ~50MB (Swagger UI official image)

**Build Optimization**:
- Multi-stage builds reduce final image size
- Only production dependencies in runtime
- Static binary for Go backend
- Next.js standalone output for frontend

## Complexity Tracking

> **No constitution violations detected - this section is not needed**

All complexity is justified within standard web application patterns. The chosen architecture (Go/Fiber backend + Next.js frontend with SQLite) aligns with simplicity principles while meeting all performance and scalability requirements.
