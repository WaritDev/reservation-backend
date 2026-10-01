# Reservation Backend (Go + Fiber + GORM + Clean Architecture)

A robust Go backend project architected with **Clean Architecture**, powered by **Fiber v2** and **GORM** (supporting both SQLite and PostgreSQL), featuring **Database Migration Version Control** for future schema scalability.

---

## 🏛️ Project Architecture (Clean Architecture)

```
reservation-backend/
├── cmd/
│   ├── api/
│   │   └── main.go              # Application entry point: loads config, connects DB, executes migrations, wires DI, and starts Fiber server (Port 8081)
│   └── migrate/
│       └── main.go              # CLI tool for database migration version control (up, down, status, to)
├── internal/
│   ├── config/
│   │   └── config.go            # Application configurations (.env & environment variables)
│   ├── database/
│   │   ├── database.go          # GORM connection pool & drivers (SQLite / PostgreSQL)
│   │   └── migration/           # Database migration version control (Gormigrate)
│   │       └── migration.go     # Migration history records and execution logic (up/down/status)
│   ├── domain/                  # Enterprise business rules (Entities & Interfaces)
│   │   ├── health.go            # Health domain models & contracts
│   │   └── reservation.go       # Sample Reservation entity & repository interfaces
│   ├── repository/              # Data Access Layer (GORM implementation)
│   │   └── health_repository.go # Database ping and connectivity verification
│   ├── usecase/                 # Application Business Logic Layer
│   │   └── health_usecase.go    # Computes uptime, verifies DB status, evaluates system health
│   └── handler/                 # Presentation / HTTP Delivery Layer (Fiber)
│       ├── health_handler.go    # Fiber HTTP handler for GET /health
│       ├── health_handler_test.go
│       └── router.go            # Middlewares (Logger, Recover, CORS) and route definitions
├── pkg/
│   └── response/
│       └── response.go          # Standardized JSON response utilities
├── .env                         # Local environment variables (Default: APP_PORT=8081)
├── .env.example                 # Environment variables template
├── docker-compose.yml           # PostgreSQL 16 container for development
├── Makefile                     # Shortcut commands for running, building, testing, migrations
├── go.mod
└── go.sum
```

---

## 🚀 Getting Started

### Prerequisites
- Go 1.25+ (or 1.26+)
- Docker & Docker Compose (optional for PostgreSQL)

### 1. Run with SQLite (Zero-config, ready out-of-the-box)

```bash
make run
# or
go run cmd/api/main.go
```
> The server will start on `http://localhost:8081` and automatically apply any pending migrations (`AUTO_MIGRATE=true`).

### 2. Run with PostgreSQL (via Docker Compose)

1. Start the PostgreSQL container:
   ```bash
   make docker-up
   # or
   docker compose up -d
   ```
2. Update your `.env` file:
   ```dotenv
   DB_DRIVER=postgres
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=postgres
   DB_NAME=reservation_db
   DB_SSLMODE=disable
   ```
3. Run the server:
   ```bash
   make run
   ```

---

## 🗄️ Database Migration Version Control

Database migrations are managed via **Gormigrate**, ensuring precise schema versioning, transaction-safe rollbacks, and historical audit logs in the `migrations` table:

### Migration Commands

| Command | Description |
|---|---|
| `make migrate-status` | Display the status of all migrations (`✅ APPLIED` / `⏳ PENDING`) |
| `make migrate-up` | Execute all pending migrations |
| `make migrate-down` | Rollback the most recently applied migration |
| `go run cmd/migrate/main.go to <id>` | Migrate up to a specific version ID |
| `go run cmd/migrate/main.go rollback-to <id>` | Rollback down to a specific version ID |

### Adding a New Migration

Open `internal/database/migration/migration.go` and append a new migration struct to `GetMigrations()`:

```go
{
    ID: "202609240002_add_special_request_to_reservations",
    Migrate: func(tx *gorm.DB) error {
        type Reservation struct {
            SpecialRequests string `gorm:"type:text"`
        }
        return tx.AutoMigrate(&Reservation{})
    },
    Rollback: func(tx *gorm.DB) error {
        return tx.Migrator().DropColumn("reservations", "special_requests")
    },
},
```

---

## 🧪 Running Tests

```bash
make test
# or
go test -v ./...
```

---

## 📡 API Endpoints (Port 8081)

### 1. Health Check
- **Endpoint**: `GET /health` or `GET /api/v1/health`
- **Method**: `GET`
- **Status Code**: `200 OK` (when healthy) or `503 Service Unavailable` (when DB unreachable)
- **Response Format**:
  ```json
  {
    "success": true,
    "message": "System health status retrieved successfully",
    "data": {
      "status": "healthy",
      "service": "reservation-backend",
      "version": "1.0.0",
      "environment": "development",
      "uptime": "18s",
      "timestamp": "2026-10-01T04:28:08.669734Z",
      "database": {
        "status": "UP",
        "driver": "postgres",
        "message": "Database connection is operational"
      }
    }
  }
  ```

### 2. Root Welcome Endpoint
- **Endpoint**: `GET /`
- **Method**: `GET`
- **Response Format**:
  ```json
  {
    "success": true,
    "message": "Welcome to reservation-backend API",
    "data": {
      "docs": "/health or /api/v1/health",
      "version": "1.0.0"
    }
  }
  ```
