# Multi-stage Dockerfile for Go backend
# Optimized for minimal image size and security

# ============================================
# Build Stage
# ============================================
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache \
    git \
    gcc \
    musl-dev \
    sqlite-dev

WORKDIR /app

# Copy dependency files first (better caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
# CGO_ENABLED=1 is required for SQLite support
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o server \
    ./cmd/server/main.go

# ============================================
# Development Stage (for hot reload)
# ============================================
FROM golang:1.21-alpine AS development

RUN apk add --no-cache \
    git \
    gcc \
    musl-dev \
    sqlite-dev

# Install air for hot reload
RUN go install github.com/cosmtrek/air@latest

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Expose port
EXPOSE 8080

# Air will be started via command in docker-compose.dev.yml
CMD ["air", "-c", ".air.toml"]

# ============================================
# Runtime Stage (production)
# ============================================
FROM alpine:latest AS production

# Install runtime dependencies
RUN apk --no-cache add \
    ca-certificates \
    sqlite \
    wget \
    tzdata

# Create non-root user for security
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

WORKDIR /app

# Copy binary from builder
COPY --from=builder --chown=appuser:appuser /app/server .

# Create directories with proper permissions
RUN mkdir -p /app/db /app/migrations && \
    chown -R appuser:appuser /app

# Copy migrations and seed data
COPY --chown=appuser:appuser migrations/ ./migrations/

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --spider -q http://localhost:8080/health || exit 1

# Run the application
CMD ["./server"]
