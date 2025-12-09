# FreeSWITCH JWT Auth Service

A lightweight middleware/adapter service built with Go and Chi router that bridges FreeSWITCH and authentication providers (OIDC, OAuth2, Custom API).

## Features

- Stateless adapter
- Provider-agnostic
- Multi-tenant
- Default provider fallback
- FreeSWITCH XML generation
- High performance
- Fail-safe

## Quick Start

```bash
go build -o bin/fsauth cmd/main.go
./bin/fsauth

curl http://localhost:8080/health
```

## Project Structure

```
├── cmd/
├── internal/
│   ├── config/
│   ├── provider/
│   └── xml/
└── pkg/
    └── types/
```