# Docker Deployment Guide

This document provides comprehensive instructions for deploying the Mini Storefront application using Docker containers.

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Quick Start](#quick-start)
- [Container Services](#container-services)
- [Configuration](#configuration)
- [Development Workflow](#development-workflow)
- [Production Deployment](#production-deployment)
- [Monitoring & Health Checks](#monitoring--health-checks)
- [Troubleshooting](#troubleshooting)

---

## Architecture Overview

The application consists of three containerized services:

```
┌─────────────────────────────────────────────────────┐
│                   Docker Host                        │
│                                                      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────┐  │
│  │   Frontend   │  │   Backend    │  │ API Docs │  │
│  │  (Next.js)   │  │   (Go/Fiber) │  │(Swagger) │  │
│  │   Port 3000  │  │  Port 8080   │  │Port 8081 │  │
│  └──────┬───────┘  └──────┬───────┘  └────────── ┘  │
│         │                 │                          │
│         │    Internal     │                          │
│         │    Network      │                          │
│         └─────────────────┘                          │
│                  │                                   │
│         ┌────────▼─────────┐                         │
│         │  SQLite Database │                         │
│         │   (Volume Mount) │                         │
│         └──────────────────┘                         │
└─────────────────────────────────────────────────────┘
```

---

## Quick Start

### Prerequisites

- Docker Desktop 20.10+ or Docker Engine + Docker Compose 2.0+
- 2GB free disk space
- Ports 3000, 8080, 8081 available

### Start All Services

```bash
# Clone repository
git clone <repository-url>
cd mini-storefront-demo

# Start all containers
docker compose up -d

# Check status
docker compose ps

# View logs
docker compose logs -f
```

### Access Services

| Service | URL | Description |
|---------|-----|-------------|
| Frontend | http://localhost:3000 | Web application |
| Backend API | http://localhost:8080/api/v1 | REST API |
| API Docs | http://localhost:8081 | Interactive API documentation |
| Health Check | http://localhost:8080/health | Backend health endpoint |

---

## Container Services

### Backend Container

**Image**: Custom Go application  
**Base**: `golang:1.21-alpine` (build), `alpine:latest` (runtime)  
**Size**: ~30MB (optimized)

**Features**:
- Multi-stage build for minimal size
- CGO enabled for SQLite support
- Health check endpoint
- Non-root user execution
- Persistent volume for database

**Environment Variables**:
```env
PORT=8080
DB_PATH=/app/db/store.db
CORS_ORIGIN=http://localhost:3000
GIN_MODE=release
```

### Frontend Container

**Image**: Custom Next.js application  
**Base**: `node:18-alpine`  
**Size**: ~150MB (standalone output)

**Features**:
- Next.js standalone output
- Production optimizations
- Depends on backend health
- Environment-aware configuration

**Environment Variables**:
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
NODE_ENV=production
```

### API Documentation Container

**Image**: `swaggerapi/swagger-ui:latest`  
**Size**: ~50MB

**Features**:
- Pre-built Swagger UI
- Volume mount for specifications
- Multi-spec support
- Zero custom code

---

## Configuration

### Docker Compose Files

**`docker-compose.yml`**: Production configuration
- Optimized builds
- Health checks
- Restart policies
- Minimal volumes

**`docker-compose.dev.yml`**: Development overrides
- Volume mounts for hot reload
- Debug logging
- Development commands
- Faster iteration

### Environment Variables

Create `.env` file in project root:

```env
# Backend
PORT=8080
DB_PATH=/app/db/store.db
CORS_ORIGIN=http://localhost:3000

# Frontend
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1

# Docker
COMPOSE_PROJECT_NAME=storefront
```

### Port Customization

Edit `docker-compose.yml` to change ports:

```yaml
services:
  frontend:
    ports:
      - "3001:3000"  # Host:Container
```

---

## Development Workflow

### Start Development Environment

```bash
# Start with hot reload
docker compose -f docker-compose.yml -f docker-compose.dev.yml up

# Or in background
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d
```

### Make Code Changes

**Frontend** (auto-reloads):
1. Edit files in `frontend/`
2. Changes appear immediately via Next.js Fast Refresh

**Backend** (manual restart):
1. Edit files in `backend/`
2. Restart container: `docker compose restart backend`
3. Or use Air for auto-reload (configured in dev mode)

### View Logs

```bash
# All services
docker compose logs -f

# Specific service
docker compose logs -f backend
docker compose logs -f frontend

# Last 100 lines
docker compose logs --tail=100 backend
```

### Execute Commands Inside Containers

```bash
# Open shell in backend
docker compose exec backend sh

# Open shell in frontend
docker compose exec frontend sh

# Run Go commands
docker compose exec backend go test ./...

# Run npm commands
docker compose exec frontend npm run lint
```

### Database Access

```bash
# Access SQLite database
docker compose exec backend sqlite3 /app/db/store.db

# View all products
docker compose exec backend sqlite3 /app/db/store.db "SELECT * FROM products;"

# Backup database
docker compose exec backend cat /app/db/store.db > backup.db

# Restore database
cat backup.db | docker compose exec -T backend tee /app/db/store.db > /dev/null
```

---

## Production Deployment

### Build Production Images

```bash
# Build all images
docker compose build

# Build specific service
docker compose build backend

# Build without cache
docker compose build --no-cache
```

### Start Production Services

```bash
# Start all services
docker compose up -d

# Start specific service
docker compose up -d backend

# Scale services (if stateless)
docker compose up -d --scale frontend=3
```

### Update Deployment

```bash
# Pull latest code
git pull

# Rebuild and restart
docker compose down
docker compose build
docker compose up -d
```

### Resource Limits

Add to `docker-compose.yml`:

```yaml
services:
  backend:
    deploy:
      resources:
        limits:
          cpus: '1'
          memory: 512M
        reservations:
          cpus: '0.5'
          memory: 256M
```

---

## Monitoring & Health Checks

### Service Health

```bash
# Check all services
docker compose ps

# Check backend health
curl http://localhost:8080/health

# View health check logs
docker compose logs backend | grep health
```

### Container Stats

```bash
# Live resource usage
docker stats

# Specific container
docker stats storefront-backend

# One-time snapshot
docker stats --no-stream
```

### Disk Usage

```bash
# Check Docker disk usage
docker system df

# Detailed view
docker system df -v

# Clean unused resources
docker system prune -a
```

---

## Troubleshooting

### Container Won't Start

```bash
# View detailed logs
docker compose logs backend

# Inspect container
docker inspect storefront-backend

# Check exit code
docker compose ps
```

### Port Conflicts

```bash
# Find process using port
lsof -i :8080

# Change port in docker-compose.yml
ports:
  - "8081:8080"
```

### Database Issues

```bash
# Reset database
docker compose down -v
docker compose up -d

# View database logs
docker compose exec backend ls -la /app/db/

# Check permissions
docker compose exec backend stat /app/db/store.db
```

### Network Issues

```bash
# Test internal networking
docker compose exec frontend wget -O- http://backend:8080/health

# Recreate network
docker compose down
docker network prune
docker compose up -d
```

### Build Failures

```bash
# Clear build cache
docker builder prune -a

# Build with verbose output
docker compose build --progress=plain backend

# Build specific stage
docker build --target=builder -t test-backend ./backend
```

### Performance Issues

```bash
# Check resource usage
docker stats

# Analyze image layers
docker history storefront-backend

# Profile container
docker compose exec backend top
```

---

## Maintenance

### Update Base Images

```bash
# Pull latest base images
docker compose pull

# Rebuild with new bases
docker compose build --pull
```

### Backup & Restore

**Backup**:
```bash
# Backup database
docker compose cp backend:/app/db/store.db ./backups/store-$(date +%Y%m%d).db

# Backup volumes
docker run --rm -v storefront_storefront-data:/data -v $(pwd):/backup alpine tar czf /backup/volume-backup.tar.gz -C /data .
```

**Restore**:
```bash
# Restore database
docker compose cp ./backups/store-20260208.db backend:/app/db/store.db

# Restore volume
docker run --rm -v storefront_storefront-data:/data -v $(pwd):/backup alpine tar xzf /backup/volume-backup.tar.gz -C /data
```

### Cleanup

```bash
# Stop and remove containers
docker compose down

# Remove volumes
docker compose down -v

# Remove images
docker rmi storefront-backend storefront-frontend

# Complete cleanup
docker system prune -a --volumes
```

---

## Advanced Configuration

### Custom Dockerfile

Modify `backend/Dockerfile` or `frontend/Dockerfile` for custom requirements:

```dockerfile
# Add custom package
RUN apk add --no-cache postgresql-client

# Custom build args
ARG BUILD_VERSION
ENV APP_VERSION=${BUILD_VERSION}
```

### Multi-Stage Builds

Current Dockerfiles use multi-stage builds:
- **builder**: Compiles code with all dependencies
- **runtime**: Minimal image with only essentials

### Security Hardening

- Non-root users in containers
- Minimal base images (Alpine)
- No secrets in images
- Regular base image updates
- Resource limits

---

## CI/CD Integration

### GitHub Actions Example

```yaml
name: Build and Push
on: [push]
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Build images
        run: docker compose build
      - name: Run tests
        run: docker compose up -d && sleep 10 && curl http://localhost:8080/health
```

### GitLab CI Example

```yaml
build:
  stage: build
  script:
    - docker compose build
    - docker compose push
```

---

## Additional Resources

- [Docker Compose Documentation](https://docs.docker.com/compose/)
- [Dockerfile Best Practices](https://docs.docker.com/develop/develop-images/dockerfile_best-practices/)
- [Multi-Stage Builds](https://docs.docker.com/build/building/multi-stage/)
- [Docker Security](https://docs.docker.com/engine/security/)

---

**Last Updated**: 2026-02-08  
**Version**: 1.0.0
