# Build stage for frontend
FROM oven/bun:1 AS frontend-builder
WORKDIR /app/web
COPY web/package.json web/bun.lock* ./
RUN bun install --frozen-lockfile
COPY web/ ./
RUN bun run build

# Build stage for backend
FROM golang:1.26-alpine AS backend-builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-w -s" -o /out/server ./cmd/server && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-w -s" -o /out/cheese ./cmd/cheese

# Final runtime stage
FROM debian:bookworm-slim
WORKDIR /app

# Install ca-certificates for HTTPS
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*

# Copy backend binaries
COPY --from=backend-builder /out/server /app/server
COPY --from=backend-builder /out/cheese /usr/local/bin/cheese

# Copy frontend build
COPY --from=frontend-builder /app/web/dist /app/web/dist

# Create data directory for photos, thumbnails, previews and database
RUN mkdir -p /app/data/photos/thumbs /app/data/photos/previews

# Environment variables
ENV DATA_DIR=/app/data
ENV PORT=7070
ENV FRONTEND_DIR=/app/web/dist

# Expose port
EXPOSE 7070

# Volume for persistent data
VOLUME ["/app/data"]

# Run server
CMD ["/app/server"]
