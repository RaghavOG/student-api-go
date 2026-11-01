# ==============================================================================
# Build Stage
# ==============================================================================
FROM golang:1.22-alpine AS builder

# Install build essentials and certs
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Cache module dependencies
COPY go.mod ./
RUN go mod download 2>/dev/null || true

# Copy source code
COPY . .

# Build statically linked binary without debug symbols for minimal size
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -X 'student-api/internal/app.Version=1.0.0'" \
    -trimpath \
    -o /app/bin/server ./cmd/server

# ==============================================================================
# Production Runtime Stage
# ==============================================================================
FROM alpine:3.20

# Add ca-certificates and tzdata for TLS and timezone operations
RUN apk --no-cache add ca-certificates tzdata \
    && addgroup -S appgroup -g 10001 \
    && adduser -S appuser -u 10001 -G appgroup

WORKDIR /home/appuser

# Copy compiled binary from builder
COPY --from=builder --chown=appuser:appgroup /app/bin/server /usr/local/bin/server

# Run as non-root unprivileged user for container security
USER appuser:appgroup

# Service port
EXPOSE 8080

# Container liveness check
HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/healthz || exit 1

ENTRYPOINT ["/usr/local/bin/server"]
