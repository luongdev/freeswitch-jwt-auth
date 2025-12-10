# FreeSWITCH JWT Auth Service (fsauth)

A lightweight middleware/adapter service built with Go and Chi router that bridges FreeSWITCH and authentication providers (OIDC, OAuth2, Custom API).

## Features

- **FreeSWITCH Integration**: XML directory responses for mod_xml_curl
- **Multi-Provider Support**: OIDC, OAuth2, Custom API, Mock
- **Multi-tenant Support**: Default provider with tenant overrides
- **Token Operations**: Verify, Create, Refresh tokens
- **JWKS Caching**: Background refresh with retry logic
- **Prometheus Metrics**: Request counts, latency, errors
- **Runtime Configuration**: Hot reload via API or SIGHUP
- **Debug Logging**: Detailed request logging when enabled

## Quick Start

```bash
# Build
go build -o bin/fsauth ./cmd

# Run with default config
./bin/fsauth serve

# Run with custom config
./bin/fsauth serve -c /path/to/config.yaml

# Validate config
./bin/fsauth config check -c config.yaml

# Health check
curl http://localhost:8081/health
```

## CLI Commands

```bash
fsauth serve              # Start the HTTP server
  -c, --config string     # Path to config file

fsauth config check       # Validate config file
  -c, --config string     # Path to config file (required)

fsauth config reload      # Reload config on running service
  -e, --endpoint string   # Service endpoint (default: http://localhost:8080)

fsauth config set         # Set runtime config value
  -e, --endpoint string   # Service endpoint
  -k, --key string        # Config key (e.g., debug.enabled, log.level)
  -v, --value string      # Config value
```

## API Endpoints

### FreeSWITCH Directory

**`GET/POST /directory`** - XML response for mod_xml_curl

| Parameter | Source | Description |
|-----------|--------|-------------|
| sip_auth_username | Form | SIP username |
| sip_auth_realm | Form | SIP domain (used as tenant ID) |
| X-Token | Form | JWT token for authentication |
| X-Tenant | Header | Optional tenant override |

### Token Verification

**`POST /auth/verify-token`** - JSON API for token verification

```bash
# Using Authorization header
curl -X POST http://localhost:8081/auth/verify-token \
  -H "Authorization: Bearer <token>"

# Using request body
curl -X POST http://localhost:8081/auth/verify-token \
  -H "Content-Type: application/json" \
  -d '{"token": "<token>"}'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "user_id": "user123",
    "extension": "1001",
    "name": "John Doe",
    "claims": {}
  }
}
```

### Token Creation

**`POST /auth/token`** - Create new token (password grant)

```bash
curl -X POST http://localhost:8081/auth/token \
  -H "Content-Type: application/json" \
  -d '{"username": "user", "password": "pass"}'
```

### Token Refresh

**`POST /auth/refresh`** - Refresh access token

```bash
curl -X POST http://localhost:8081/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "<refresh_token>"}'
```

### Admin Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/admin/config` | GET | Get current runtime config |
| `/admin/config/reload` | POST | Reload config from file |
| `/admin/config/{key}` | PUT | Set runtime config value |

### Health & Metrics

| Endpoint | Description |
|----------|-------------|
| `/health` | Health check with component status |
| `/metrics` | Prometheus metrics |

## Configuration

```yaml
server:
  port: 8081
  read_timeout: 10s
  write_timeout: 10s

debug:
  enabled: false

default_provider:
  type: "oidc"                    # oidc, oauth2, custom, mock
  issuer_url: "https://..."       # OIDC issuer URL
  client_id: "client-id"
  client_secret: "secret"
  jwks_cache_ttl: 3600            # seconds

tenant_overrides:
  - id: "tenant1"
    name: "Tenant One"
    provider:
      type: "custom"
      verify_token_url: "https://..."

rate_limiting:
  enabled: true
  requests_per_minute: 60

logging:
  level: "info"                   # debug, info, warn, error
  format: "json"

metrics:
  enabled: true
  path: "/metrics"
```

Environment variable substitution supported: `${VAR:-default}`

## Provider Types

| Type | Required Config | Description |
|------|-----------------|-------------|
| `oidc` | issuer_url, client_id | Full OIDC with discovery |
| `oauth2` | jwks_url or introspection_url | OAuth2 with JWKS/introspection |
| `custom` | verify_token_url | Custom API backend |
| `mock` | - | Testing with predefined tokens |

## Project Structure

```
├── cmd/
│   ├── main.go                 # Entry point
│   ├── root.go                 # Root command & version
│   ├── serve.go                # HTTP server command
│   └── config.go               # Config management commands
├── internal/
│   ├── config/
│   │   ├── config.go           # Config loading & validation
│   │   ├── logger.go           # Logger setup
│   │   └── runtime.go          # Runtime config management
│   ├── handler/
│   │   ├── verify.go           # FreeSWITCH XML endpoint
│   │   ├── verify_token.go     # JSON token verification
│   │   ├── token.go            # Token creation
│   │   ├── refresh.go          # Token refresh
│   │   ├── health.go           # Health check
│   │   └── admin.go            # Admin API
│   ├── jwks/
│   │   └── cache.go            # JWKS caching with background refresh
│   ├── metrics/
│   │   └── metrics.go          # Prometheus metrics
│   ├── middleware/
│   │   ├── debug.go            # Debug request logging
│   │   ├── logging.go          # Structured logging
│   │   ├── metrics.go          # Metrics collection
│   │   └── requestid.go        # Request ID tracking
│   ├── provider/
│   │   ├── factory.go          # Provider factory
│   │   ├── manager.go          # Provider management
│   │   ├── oidc.go             # OIDC provider
│   │   ├── oauth2.go           # OAuth2 provider
│   │   ├── custom.go           # Custom API provider
│   │   ├── mock.go             # Mock provider for testing
│   │   └── retry.go            # Retry wrapper
│   ├── tenant/
│   │   └── manager.go          # Multi-tenant management
│   └── xml/
│       └── generator.go        # FreeSWITCH XML generation
└── pkg/
    └── types/
        └── types.go            # Shared types & interfaces
```

## Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| MISSING_TOKEN | 400 | No token provided |
| INVALID_TOKEN | 401 | Token invalid or expired |
| INVALID_REFRESH_TOKEN | 401 | Refresh token invalid |
| AUTHENTICATION_FAILED | 401 | Invalid credentials |
| NO_EXTENSION | 403 | User has no SIP extension |
| PROVIDER_UNAVAILABLE | 503 | Auth provider timeout/error |

## Prometheus Metrics

| Metric | Type | Labels |
|--------|------|--------|
| fsauth_requests_total | Counter | endpoint, method, status, tenant |
| fsauth_request_duration_seconds | Histogram | endpoint, method, tenant |
| fsauth_provider_latency_seconds | Histogram | provider_type, operation, tenant |
| fsauth_errors_total | Counter | endpoint, error_type, tenant |
| fsauth_active_requests | Gauge | - |
| fsauth_jwks_cache_hits_total | Counter | - |
| fsauth_jwks_cache_misses_total | Counter | - |
