# FreeSWITCH JWT Auth Service

A lightweight middleware/adapter service built with Go and Chi router that bridges FreeSWITCH and authentication providers (OIDC, OAuth2, Custom API).

## Features

- **FreeSWITCH Integration**: XML directory responses for mod_xml_curl
- **Generic Token Verification**: JSON API endpoint for other systems
- **Debug Logging**: Detailed request logging when enabled
- **Multi-tenant Support**: Default provider with tenant overrides
- **Provider-agnostic**: OIDC, OAuth2, Custom API (coming soon)
- **High Performance**: JWKS caching, connection pooling
- **Fail-safe**: Graceful degradation

## Endpoints

### 1. `/directory` (FreeSWITCH)
- **Method**: GET/POST
- **Response**: XML format for mod_xml_curl
- **Headers**: `X-Token` for authentication
- **Behavior**: Returns 403 if user has no extension

### 2. `/auth/verify-token` (Generic API)
- **Method**: POST
- **Response**: JSON format
- **Authentication**: 
  - Bearer token in `Authorization` header, OR
  - Token in request body: `{"token": "..."}`
- **Behavior**: Returns 200 even if user has no extension (unlike FreeSWITCH endpoint)

**Example requests:**

```bash
# Using Authorization header
curl -X POST http://localhost:8081/auth/verify-token \
  -H "Authorization: Bearer your-token-here"

# Using request body
curl -X POST http://localhost:8081/auth/verify-token \
  -H "Content-Type: application/json" \
  -d '{"token": "your-token-here"}'
```

**Success response:**
```json
{
  "success": true,
  "data": {
    "user_id": "user123",
    "extension": "1001",
    "email": "user@example.com",
    "name": "John Doe"
  }
}
```

**Error response:**
```json
{
  "success": false,
  "error": {
    "code": "INVALID_TOKEN",
    "message": "Token is invalid or expired"
  }
}
```

## Debug Mode

Enable debug mode to log all incoming request details (headers, query params, body):

```bash
DEBUG=true go run ./cmd/main.go
```

Or use the test script:
```bash
../test_debug_mode.sh
```

When debug mode is enabled, you'll see detailed logs like:
```json
{"level":"DEBUG","msg":"Request headers","headers":{"Authorization":["Bearer xxx"],"Content-Type":["application/json"]},"method":"POST","path":"/auth/verify-token"}
{"level":"DEBUG","msg":"Request body","body":"{\"token\":\"test\"}","path":"/auth/verify-token"}
```

## Quick Start

```bash
# Build
go build -o bin/fsauth cmd/main.go

# Run normally
./bin/fsauth

# Run with debug logging
DEBUG=true ./bin/fsauth

# Health check
curl http://localhost:8081/health
```

## Testing

Run the test scripts:

```bash
# Test FreeSWITCH directory endpoint
../test_directory.sh

# Test generic verify-token endpoint
../test_verify_token.sh
```

## Project Structure

```
├── cmd/
│   └── main.go
├── internal/
│   ├── config/
│   │   └── logger.go
│   ├── handler/
│   │   ├── verify.go          # FreeSWITCH XML endpoint
│   │   └── verify_token.go    # Generic JSON endpoint
│   ├── middleware/
│   │   └── debug.go            # Debug logging middleware
│   ├── provider/
│   │   └── mock.go
│   └── xml/
│       └── generator.go
└── pkg/
    └── types/
        └── types.go
```