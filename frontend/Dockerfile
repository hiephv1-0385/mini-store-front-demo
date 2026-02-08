# Multi-stage Dockerfile for Next.js frontend
# Optimized for production with standalone output

# ============================================
# Dependencies Stage
# ============================================
FROM node:18-alpine AS deps

# Install libc6-compat for compatibility
RUN apk add --no-cache libc6-compat

WORKDIR /app

# Copy package files
COPY package*.json ./

# Install dependencies
RUN npm ci --only=production

# ============================================
# Builder Stage
# ============================================
FROM node:18-alpine AS builder

WORKDIR /app

# Copy package files
COPY package*.json ./

# Install all dependencies (including devDependencies)
RUN npm ci

# Copy source code
COPY . .

# Set build-time environment variable
ARG NEXT_PUBLIC_API_URL
ENV NEXT_PUBLIC_API_URL=${NEXT_PUBLIC_API_URL}

# Build Next.js app with standalone output
# This creates a minimal runtime with only required files
RUN npm run build

# ============================================
# Development Stage
# ============================================
FROM node:18-alpine AS development

RUN apk add --no-cache libc6-compat

WORKDIR /app

# Copy package files
COPY package*.json ./
RUN npm ci

# Copy source
COPY . .

EXPOSE 3000

# Development server with hot reload
CMD ["npm", "run", "dev"]

# ============================================
# Runner Stage (production)
# ============================================
FROM node:18-alpine AS production

RUN apk add --no-cache libc6-compat

# Create non-root user (Alpine Linux syntax)
RUN addgroup -g 1001 -S nodejs && \
    adduser -S nextjs -u 1001

WORKDIR /app

ENV NODE_ENV production

# Copy standalone output from builder
COPY --from=builder --chown=nextjs:nodejs /app/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/.next/static ./.next/static

# Copy public folder (ensure public directory exists in source)
COPY --from=builder --chown=nextjs:nodejs /app/public ./public

# Switch to non-root user
USER nextjs

EXPOSE 3000

ENV PORT 3000
ENV HOSTNAME "0.0.0.0"

# Run Next.js standalone server
CMD ["node", "server.js"]
