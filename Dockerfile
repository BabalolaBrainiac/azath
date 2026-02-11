# Build stage
FROM golang:1.23-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates

# Set working directory
WORKDIR /build

# Copy go module files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w \
    -X github.com/azathsh/azath/internal/version.Version=dev \
    -X github.com/azathsh/azath/internal/version.Commit=$(git rev-parse --short HEAD) \
    -X github.com/azathsh/azath/internal/version.Date=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
    -X github.com/azathsh/azath/internal/version.BuiltBy=docker" \
    -trimpath \
    -o azath \
    ./cmd/azath

# Runtime stage
FROM gcr.io/distroless/static:nonroot

# Labels
LABEL org.opencontainers.image.title="Azath"
LABEL org.opencontainers.image.description="Protect your secrets from leaking into git"
LABEL org.opencontainers.image.source="https://github.com/azathsh/azath"
LABEL org.opencontainers.image.licenses="MIT"

# Copy binary from builder
COPY --from=builder /build/azath /usr/local/bin/azath

# Copy CA certificates
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Use non-root user
USER nonroot:nonroot

# Set working directory
WORKDIR /code

# Entry point
ENTRYPOINT ["azath"]
CMD ["--help"]
