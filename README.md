# Application

A clean architecture Golang application built with Fiber v3 framework and PostgreSQL database.

## Project Structure

```
primo11/
├── cmd/fiber/              # Entry point (main.go)
├── configs/                # Configuration (env loading)
├── constants/              # Application constants
├── middlewares/            # Fiber middlewares
├── controllers/            # Delivery layer (HTTP handlers)
│   ├── handler/
│   │   ├── common/        # Common group handlers
│   │   └── products/      # Products group handlers
│   ├── models/            # Request/Response models
│   └── route/             # Route definitions
├── core/                  # Business logic layer
│   ├── models/            # Centralised core models
│   ├── interfaces/        # Centralised core service interfaces
│   ├── common/
│   │   └── service/       # Common service implementations
│   └── products/
│       └── service/       # Products service implementations
├── data_provider/          # Data access layer
│   ├── models/            # Database models
│   └── repositories/      # Repository implementations
├── pkg/
│   └── databases/gorm/    # Database connection wrapper
├── utils/                  # Utility functions (validation, etc.)
├── mocks/                  # Mock implementations (mockgen)
├── tests/                  # Test files
│   ├── repositories/      # Repository tests
│   └── service/
│       ├── common/        # Common service tests
│       └── products/      # Products service tests
├── docs/swagger/           # Swagger documentation
└── .env                    # Environment configuration
```

## Architecture Layers

### Delivery Layer (Controllers)

- Handles HTTP requests and responses
- Manages routing and middleware
- Request/response models with validation tags

### Business Logic Layer (Core)

- Domain models and service interfaces
- In-memory business logic (e.g. sorting/merging)
- Service implementations per feature group

### Data Access Layer (Data Provider)

- Repository pattern with interface abstraction
- GORM-backed PostgreSQL repositories
- In-memory repositories for logic that needs no DB

## Getting Started

### Prerequisites

- Go 1.25+
- PostgreSQL database
- Make (optional)

### Installation

1. Clone the repository
2. Copy `.env.example` to `.env` and configure your database

```bash
cp .env.example .env
```

3. Install dependencies

```bash
go mod download
go mod tidy
```

4. Run the application

```bash
make run
# or
go run ./cmd/fiber/main.go
```

## Available Commands

```bash
make help            # Show all available commands
make build           # Build the application
make run             # Build and run the application
make test            # Run all tests
make test-repo       # Run repository tests
make test-svc        # Run service tests
make clean           # Clean build artifacts
make fmt             # Format code
make lint            # Run linter (requires golangci-lint)
make dev             # Run with hot reload (requires air)
make mockservice     # Regenerate repository mocks (mockgen)
```

## API Endpoints

All endpoints share the standard response envelope:

```json
{
  "successful": true,
  "error_code": "",
  "data": {}
}
```

### Products

| Method  | Path                  | Description                        |
|---------|-----------------------|------------------------------------|
| `POST`  | `/products`           | Create a new product               |
| `PATCH` | `/products/:id`       | Partially update a product by ID   |

**POST /products** request body:

```json
{
  "name": "string (required)",
  "description": "string | null",
  "sale_price": "number | null (gt 0)",
  "price": "number (required, gt 0)"
}
```

**PATCH /products/:id** request body (all fields optional):

```json
{
  "name": "string",
  "description": "string | null",
  "sale_price": "number | null",
  "price": "number"
}
```

### Common

| Method | Path       | Description                              |
|--------|------------|------------------------------------------|
| `POST` | `/sorting` | Merge three integer arrays, return sorted ascending |

### API Documentation

| Method | Path                    | Description              |
|--------|-------------------------|--------------------------|
| `GET`  | `/api-docs`             | Raw OpenAPI 2.0 spec     |

**POST /sorting** request body:

```json
{
  "collection_1": [9, 5, 3],
  "collection_2": [1, 4, 7],
  "collection_3": [2, 6, 8]
}
```

- `collection_1` — sorted **descending** (max → min)
- `collection_2`, `collection_3` — sorted **ascending** (min → max)

**Response `data`:** `[1, 2, 3, 4, 5, 6, 7, 8, 9]`

## Middleware

1. **RecoveryMiddleware** — Catches panics and converts them to 500 responses
2. **IncomingRequestMiddleware** — Logs incoming requests with payload
3. **ErrorResponseMiddleware** — Formats and logs error responses
4. **AuthMiddleware** — Token validation (stub, pending implementation)

## Database

PostgreSQL with GORM ORM.

### Running Migrations

Migrations run automatically on startup via the `migrations/` package. To migrate manually:

```go
gormDB.GetDB().AutoMigrate(&dataprovidermodels.Product{})
```

## Testing

Run all tests:

```bash
make test
```

Run specific test groups:

```bash
make test-repo      # Repository tests
make test-svc       # Service tests (includes common sorting tests)
```

## Mocks

Mocks are generated with `mockgen` from `data_provider/repositories/interface.go`:

```bash
make mockservice
```

Generated output: `mocks/repositories_mock.go`

## Development

For hot reload during development:

```bash
go install github.com/air-verse/air@latest
make dev
```

## License

MIT
