---
description: Set up Azath for Go projects with modules, vendoring, and best practices for secret management.
keywords: go secret scanner, golang security, azath go, go modules security
---

# Tutorial: Go Project Setup

Learn how to integrate Azath into your Go projects with proper module management and security practices.

## Prerequisites

- Go 1.21+ installed
- Git installed
- Basic knowledge of Go modules

## Quick Start

```bash
# 1. Install Azath
curl -sSL https://azath.sh/install.sh | sh

# 2. Create a Go project
mkdir my-go-project
cd my-go-project
go mod init github.com/yourusername/my-go-project

# 3. Initialize git and Azath
git init
azath init

# 4. Configure Azath for Go
cat > .azath.yml << 'EOF'
ignore:
  - "vendor/**"
  - "**/testdata/**"
  - "**/*_test.go"
  - "**/go.sum"
  - "**/go.mod"
EOF
```

## Project Structure

```
my-go-project/
├── .git/
├── .gitignore
├── .azath.yml           # Azath configuration
├── go.mod
├── go.sum
├── main.go
├── config/
│   └── config.go        # Configuration management
├── internal/
│   └── api/
│       └── client.go
└── cmd/
    └── server/
        └── main.go
```

## Configuration Management

### Using Environment Variables

```go
// config/config.go
package config

import (
    "os"
    "fmt"
)

type Config struct {
    DatabaseURL string
    APIKey      string
    JWTSecret   string
    Port        string
}

func Load() (*Config, error) {
    cfg := &Config{
        DatabaseURL: getEnv("DATABASE_URL", ""),
        APIKey:      getEnv("API_KEY", ""),
        JWTSecret:   getEnv("JWT_SECRET", ""),
        Port:        getEnv("PORT", "8080"),
    }
    
    if cfg.APIKey == "" {
        return nil, fmt.Errorf("API_KEY is required")
    }
    
    return cfg, nil
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}
```

### Using Viper (Advanced)

```go
// config/config.go
package config

import (
    "github.com/spf13/viper"
)

type Config struct {
    DatabaseURL string `mapstructure:"database_url"`
    APIKey      string `mapstructure:"api_key"`
}

func Load() (*Config, error) {
    viper.SetConfigFile(".env")
    viper.AutomaticEnv()
    
    if err := viper.ReadInConfig(); err != nil {
        // .env file is optional
    }
    
    var cfg Config
    if err := viper.Unmarshal(&cfg); err != nil {
        return nil, err
    }
    
    return &cfg, nil
}
```

## Secure Coding Examples

### HTTP Client

```go
// internal/api/client.go
package api

import (
    "net/http"
    "os"
)

type Client struct {
    apiKey string
    client *http.Client
}

func NewClient() *Client {
    // ✅ GOOD: Read from environment
    apiKey := os.Getenv("API_KEY")
    
    // ❌ BAD: Hardcoded secret
    // apiKey := "sk_live_abc123"
    
    return &Client{
        apiKey: apiKey,
        client: &http.Client{},
    }
}

func (c *Client) Request() (*http.Response, error) {
    req, _ := http.NewRequest("GET", "https://api.example.com", nil)
    req.Header.Set("Authorization", "Bearer "+c.apiKey)
    return c.client.Do(req)
}
```

### Database Connection

```go
// internal/db/db.go
package db

import (
    "database/sql"
    "fmt"
    "os"
    
    _ "github.com/lib/pq"
)

func Connect() (*sql.DB, error) {
    // ✅ GOOD: Connection string from env
    connStr := os.Getenv("DATABASE_URL")
    
    // ❌ BAD: Hardcoded credentials
    // connStr := "postgres://user:password@localhost/db"
    
    return sql.Open("postgres", connStr)
}
```

## Azath Configuration

### .azath.yml

```yaml
# Azath configuration for Go projects

ignore:
  # Dependencies
  - "vendor/**"
  - "go.mod"
  - "go.sum"
  
  # Generated files
  - "**/generated/**"
  - "**/mocks/**"
  - "**/mock/**"
  
  # Test data
  - "**/testdata/**"
  - "**/*_test.go"
  - "**/fixtures/**"
  
  # Build output
  - "bin/**"
  - "dist/**"
  - "tmp/**"
  
  # IDE
  - ".idea/**"
  - ".vscode/**"

# Allow test/example patterns
allowlist:
  - "test-key-"
  - "example-token"
  - "mock-secret"
  - "sk-test-"  # Stripe test keys
```

### .gitignore

```gitignore
# Go
*.exe
*.exe~
*.dll
*.so
*.dylib
*.test
*.out
vendor/

# Environment
.env
.env.local

# Build
bin/
dist/
tmp/

# IDE
.idea/
.vscode/

# OS
.DS_Store
```

## Testing

### Test with Mock Secrets

```go
// internal/api/client_test.go
package api

import (
    "os"
    "testing"
)

func TestClient(t *testing.T) {
    // Set mock API key
    os.Setenv("API_KEY", "test-key-12345")
    defer os.Unsetenv("API_KEY")
    
    client := NewClient()
    
    if client.apiKey != "test-key-12345" {
        t.Errorf("expected test key, got %s", client.apiKey)
    }
}
```

### Integration with CI

```go
// Test that fails if secrets detected
func TestNoSecrets(t *testing.T) {
    // This is handled by Azath in CI
    t.Skip("Azath handles secret scanning")
}
```

## CI/CD Integration

### GitHub Actions

```yaml
# .github/workflows/security.yml
name: Security

on: [push, pull_request]

jobs:
  scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.21'
      
      - name: Install Azath
        uses: azathsh/azath-action@v1
      
      - name: Download dependencies
        run: go mod download
      
      - name: Scan for secrets
        run: azath scan-all --summary
      
      - name: Run tests
        run: go test ./...
```

### GitLab CI

```yaml
# .gitlab-ci.yml
stages:
  - test
  - security

test:
  stage: test
  image: golang:1.21
  script:
    - go test ./...

secret_scan:
  stage: security
  image: golang:1.21
  before_script:
    - curl -sSL https://azath.sh/install.sh | sh
    - export PATH="$HOME/.local/bin:$PATH"
  script:
    - azath scan-all
```

## Makefile Integration

```makefile
# Makefile
.PHONY: all test build scan clean

all: scan test build

test:
	go test -v ./...

build:
	go build -o bin/server ./cmd/server

scan:
	azath scan-all --summary

scan-strict:
	azath scan-all --strict

watch:
	azath watch --ext .go

clean:
	rm -rf bin/
	go clean
```

## Docker Integration

### Dockerfile Security

```dockerfile
# Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Scan for secrets before building
RUN wget -qO- https://azath.sh/install.sh | sh && \
    /root/.local/bin/azath scan-all --strict

# Build
RUN CGO_ENABLED=0 go build -o server ./cmd/server

# Final image
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/server .
CMD ["./server"]
```

### docker-compose.yml

```yaml
version: '3.8'

services:
  app:
    build: .
    environment:
      - DATABASE_URL=${DATABASE_URL}
      - API_KEY=${API_KEY}
      - JWT_SECRET=${JWT_SECRET}
    env_file:
      - .env
```

## Common Issues

### Vendor Directory

```yaml
# .azath.yml - Always ignore vendor
ignore:
  - "vendor/**"
```

### Test Data False Positives

```yaml
# .azath.yml
ignore:
  - "**/testdata/**"
  
allowlist:
  - "test-token"
```

### Binary Files

Azath automatically skips binary files, but you can explicitly ignore:

```yaml
ignore:
  - "bin/**"
  - "*.exe"
```

## Best Practices

1. **Use `os.Getenv` for all secrets**
2. **Validate required env vars at startup**
3. **Use different keys per environment**
4. **Never log secrets**
5. **Rotate keys regularly**

## Summary

Your Go project now has:

- ✅ Module-based project structure
- ✅ Environment-based configuration
- ✅ Azath secret scanning
- ✅ CI/CD integration
- ✅ Docker security scanning

## Next Steps

- [Learn about Go modules](https://go.dev/ref/mod)
- [Set up advanced CI/CD](../ci-cd/)
- [Explore Pro/Enterprise features](../configuration.md)
