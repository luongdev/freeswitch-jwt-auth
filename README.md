# FreeSWITCH JWT Auth Service

A lightweight middleware/adapter service built with Go and Chi router that bridges FreeSWITCH and authentication providers (OIDC, OAuth2, Custom API).

## Features

- **Stateless adapter** - No user data storage
- **Provider-agnostic** - Supports OIDC, OAuth2, and Custom API providers
- **Multi-tenant** - Each tenant can have different provider configuration
- **Default provider fallback** - Single provider for 1000+ tenants with selective overrides
- **FreeSWITCH XML generation** - Compatible with mod_xml_curl
- **High performance** - JWKS caching, connection pooling
- **Fail-safe** - Graceful degradation when providers are down

## Quick Start

```bash
# Build and run
go build -o bin/fsauth cmd/main.go
./bin/fsauth

# Test health endpoint
curl http://localhost:8080/health
```

## Project Structure

```
├── cmd/                    # Application entrypoints
├── internal/
│   ├── config/            # Configuration management
│   ├── provider/          # Authentication provider adapters
│   └── xml/               # FreeSWITCH XML generation
└── pkg/
    └── types/             # Shared types and interfaces
```

## Development Status

This is currently under development. See `.kiro/specs/freeswitch-jwt-auth/tasks.md` for implementation progress.