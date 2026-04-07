# Library API

> **This project is built purely for learning purposes** — exploring the Go programming language, its standard library, and common patterns for building REST APIs.

## Tech Stack

- **Go** 1.26
- **Gin** — HTTP web framework

## Project Structure

```
.
├── cmd/
│   └── api/
│       └── main.go         # Entry point, server setup, config
├── internal/
│   ├── handler/            # HTTP handlers
│   ├── model/              # Data models
│   ├── repository/         # Database access layer
│   └── service/            # Business logic layer
└── go.mod
```

## Getting Started

### Prerequisites

- [Go 1.26+](https://go.dev/dl/)

### Install dependencies

```bash
go mod tidy
```

### Run the server

```bash
go run ./cmd/api
```

## Learning Goals

- Structuring a Go project using the standard `cmd/internal` layout
- Building REST APIs with [Gin](https://github.com/gin-gonic/gin)
- Using `log/slog` for structured logging
- Reading configuration from command-line flags
- Separating concerns across handler, service, and repository layers
