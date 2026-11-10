# STAGE 1: Build Frontend Vue 3 App
FROM node:22-alpine AS frontend-builder
WORKDIR /app
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# STAGE 2: Build Backend Go App
FROM golang:1.26-alpine AS backend-builder
WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-w -s" -o server main.go

# STAGE 3: Final Production Image
FROM alpine:3.21

# Create unprivileged user and group for running the service safely
RUN addgroup -g 10001 -S agrireg && \
    adduser -u 10001 -S agrireg -G agrireg && \
    apk --no-cache add ca-certificates tzdata curl

WORKDIR /app

# Copy binary from backend builder
COPY --from=backend-builder --chown=10001:10001 /app/server .
# Copy migrations from backend builder to run auto-migrations
COPY --from=backend-builder --chown=10001:10001 /app/migrations ./migrations
# Copy sample data CSV
COPY --from=backend-builder --chown=10001:10001 /app/data ./data
# Copy built frontend assets to 'public' folder served by Go server
COPY --from=frontend-builder --chown=10001:10001 /app/dist ./public

# Drop privileges to numeric non-root user
USER 10001:10001

EXPOSE 8080
ENV PORT=8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD ["curl", "-f", "http://localhost:8080/health"]

CMD ["./server"]
