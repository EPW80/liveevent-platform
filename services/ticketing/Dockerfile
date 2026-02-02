# Build stage
FROM golang:1.21-alpine AS builder

# Disable Go workspace mode for Docker build
ENV GOWORK=off

# Install build dependencies
RUN apk add --no-cache git make

# Set working directory
WORKDIR /build

# Copy go.mod and go.sum for dependency caching
COPY go.work go.work.sum* ./
COPY services/ticketing/go.mod services/ticketing/go.sum ./services/ticketing/
COPY shared/go.mod shared/go.sum* ./shared/

# Download dependencies
WORKDIR /build/services/ticketing
RUN go mod download

# Copy the entire workspace
WORKDIR /build
COPY . .

# Build the application
WORKDIR /build/services/ticketing
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -o /build/bin/ticketing \
    ./cmd/server

# Final stage
FROM alpine:3.19

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/bin/ticketing /app/ticketing

# Copy .env.example as reference
COPY --from=builder /build/services/ticketing/.env.example /app/.env.example

# Change ownership
RUN chown -R appuser:appuser /app

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8082

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
ENTRYPOINT ["/app/ticketing"]
