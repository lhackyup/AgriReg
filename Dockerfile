# STAGE 1: Build Frontend Vue 3 App
FROM node:20-alpine AS frontend-builder
WORKDIR /app
COPY frontend/package*.json ./
RUN npm install
COPY frontend/ ./
RUN npm run build

# STAGE 2: Build Backend Go App
FROM golang:alpine AS backend-builder
WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o server main.go

# STAGE 3: Final Production Image
FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata curl
WORKDIR /app

# Copy binary from backend builder
COPY --from=backend-builder /app/server .
# Copy migrations from backend builder to run auto-migrations
COPY --from=backend-builder /app/migrations ./migrations
# Copy sample data CSV
COPY --from=backend-builder /app/data ./data

# Copy built frontend assets to 'public' folder served by Go server
COPY --from=frontend-builder /app/dist ./public

EXPOSE 8080
ENV PORT=8080

CMD ["./server"]
