# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.version=$(git describe --tags --always --dirty 2>/dev/null || echo 'dev')" \
    -o /app/bin/fsauth \
    ./cmd

# Runtime stage
FROM alpine:3.19

WORKDIR /app

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Create non-root user
RUN addgroup -g 1000 fsauth && \
    adduser -u 1000 -G fsauth -s /bin/sh -D fsauth

# Copy binary from builder
COPY --from=builder /app/bin/fsauth /usr/local/bin/fsauth

# Copy default config
COPY --from=builder /app/config.yaml /etc/fsauth/config.yaml

# Set ownership
RUN chown -R fsauth:fsauth /etc/fsauth

# Switch to non-root user
USER fsauth

# Expose port
EXPOSE 8081

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8/health || exit 1

# Default command
ENTRYPOINT ["fsauth"]
CMD ["serve", "-c", "/etc/fsauth/config.yaml"]
