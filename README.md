# 🏨 Room Reservation Backend Engine

[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&logo=go)](https://golang.org)
[![Fiber v2](https://img.shields.io/badge/Fiber-v2-00ACD7?style=flat&logo=go)](https://gofiber.io)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-336791?style=flat&logo=postgresql)](https://www.postgresql.org)
[![sqlc](https://img.shields.io/badge/sqlc-v1.30.0-blue)](https://sqlc.dev)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A high-performance Go backend built with **Clean Architecture**, **Fiber v2**, **PostgreSQL**, and **sqlc**.

Provides the complete **Phase 1 Shelf**—all 23 HTTP routes under `/api/v1` answering with fixture data and realistic payload shapes—allowing developers, frontend teams, and integration tests to interact with the API immediately without external service dependencies.

---

## 🏗 Project Architecture & Directory Layout

```
├── cmd/                          # Application entry points and CLI commands
│   ├── root.go                   # Root command for the CLI
│   ├── serve_cmd.go              # Command to start the server
│   ├── migrate_cmd.go            # Command to run database migrations
│   ├── new_migration_cmd.go      # Command to create new migration files
│   ├── print_config_cmd.go       # Command to print the current configuration
│   └── generate_sql_builder.go   # Command to generate SQL builder files (sqlc)
├── db/                           # Database-related files
│   ├── migrations/               # Database migration files (.up.sql / .down.sql)
│   └── queries/                  # Type-safe SQL queries for sqlc
├── docs/                         # Documentation files
│   └── swagger.yaml              # API specification in OpenAPI 3.0 / Swagger format
├── internal/                     # Internal application code
│   ├── api/                      # Delivery layer
│   │   └── http/                 # HTTP API components
│   │       ├── handler/          # HTTP handlers (healthcheck, customer, staff, admin)
│   │       ├── middleware/       # HTTP middleware (auth, rate_limit, tenant, request_id)
│   │       └── route/            # HTTP route definitions (all 23 endpoints + fallback)
│   ├── config/                   # Application configuration (YAML, .env, env vars)
│   ├── domain/                   # Domain layer (entities, errors, repository interfaces)
│   ├── infra/                    # Infrastructure layer
│   │   └── db/                   # Database connection, transactor, sqlc model_gen, repositories
│   ├── server/                   # Server setup, dependency injection, lifecycle
│   ├── usecase/                  # Application business logic
│   └── util/                     # Utility functions (httpresponse envelope, conventions encoder)
├── test/                         # Acceptance criteria test suites
│   └── issue-1/                  # Issue 1: API, Phase 1 Shelf (TS-1 - TS-5)
├── docker-compose.yaml           # Docker Compose configuration (PostgreSQL 16 + API)
├── Dockerfile                    # Multi-stage Docker build
├── env.yaml                      # Default environment configuration
├── main.go                       # Main application entry point
├── Makefile                      # Make targets for development and builds
├── sqlc.yaml                     # sqlc configuration
└── README.md                     # Project documentation
```

---

## ⚡ Quickstart

### 1. Clone & Setup Environment

```bash
git clone https://github.com/FufongLabs/reservation-backend.git
cd reservation-backend
```

### 2. Choose How to Run

#### Option A: Docker Compose (Zero Setup — Recommended)
Starts both PostgreSQL 16 and the API server container with automated migrations:

```bash
docker compose up -d
```
> 🚀 API server will be available at **`http://localhost:8081`**
> 
> - View logs: `docker compose logs -f api`
> - Stop containers: `docker compose down`

---

#### Option B: Standalone Go Server (No Database Required)
If you want to run the server directly or develop without PostgreSQL/Docker running, the backend automatically detects offline databases and starts in **Standalone Shelf Mode**:

```bash
make run
# or
go run main.go
```

---

#### Option C: Live-Reload Development (with Air)
Automatically watches files and restarts on code changes:

```bash
make dev
```

---

## 📖 API Documentation for Frontend

The full API contract for all 23 routes is available in **OpenAPI / Swagger YAML**:

📁 **[docs/swagger.yaml](file:///Users/warit/reservation-backend/docs/swagger.yaml)**

Frontend developers can:
1. Import `docs/swagger.yaml` into Swagger Editor, Postman, or Insomnia.
2. Generate TypeScript types and SDKs using `openapi-typescript` or `swagger-codegen`.

### Key API Conventions
- **Currency**: Represented exclusively as integer **Satang** (e.g., `10000` = 100 THB).
- **Timestamps**: RFC 3339 with timezone offset (`2026-11-01T10:00:00+07:00`).
- **Error Format**: Unified error envelope on all non-2xx statuses:
  ```json
  {
    "error": {
      "code": "FORBIDDEN",
      "message": "Access denied to this resource"
    }
  }
  ```
- **Cross-Door Refusal**: Customer sessions calling staff routes or staff sessions calling customer routes receive `403 Forbidden` (not `401`).

---

## 🛠 CLI Commands

The binary includes built-in CLI commands powered by Cobra:

```bash
# Start server
go run main.go serve

# Print configuration (with masked secrets)
go run main.go print-config

# Run migrations (up / down / status)
go run main.go migrate up
go run main.go migrate status
go run main.go migrate down

# Create a new migration file pair (.up.sql and .down.sql)
go run main.go new-migration add_custom_index

# Run sqlc code generation
go run main.go generate-sql-builder
# or
make sqlc
```

---

## 🧪 Testing

The acceptance criteria test suites are organized under `test/`:

```bash
# Run all tests across the project
make test

# Run all acceptance criteria test suites
make test-acceptance

# Run Issue 1 test suite specifically
go test -v ./test/issue-1/...
```

All test scenarios (**TS-1**, **TS-2**, **TS-3**, **TS-4**, **TS-5**) and acceptance criteria pass 100%.

---

## 📜 Available Routes (Phase 1 Shelf)

| Domain | Method | Path | Auth / Role | Description |
|---|---|---|---|---|
| **System** | `GET` | `/health` | Public | System and DB health check |
| **Customer** | `GET` | `/api/v1/shop` | Public | Shop information and settings |
| **Customer** | `GET` | `/api/v1/auth/line/start` | Public | LINE OAuth redirect |
| **Customer** | `GET` | `/api/v1/auth/line/callback` | Public | LINE OAuth callback (sets cookie) |
| **Customer** | `GET` | `/api/v1/availability` | Public | Available slots by date |
| **Customer** | `POST` | `/api/v1/reservations` | `customer` | Create hourly reservation |
| **Customer** | `GET` | `/api/v1/reservations` | `customer` | List customer reservations |
| **Customer** | `GET` | `/api/v1/reservations/:id` | `customer` | Get reservation details |
| **Customer** | `POST` | `/api/v1/reservations/:id/cancel` | `customer` | Cancel reservation |
| **Staff Auth** | `GET` | `/api/v1/auth/staff/start` | Public | Staff login start |
| **Staff Auth** | `GET` | `/api/v1/auth/staff/callback` | Public | Staff login callback (sets cookie) |
| **Staff Auth** | `DELETE` | `/api/v1/staff/session` | Public | Logout staff session |
| **Staff** | `GET` | `/api/v1/staff/bookings` | `staff` | List bookings |
| **Staff** | `GET` | `/api/v1/staff/bookings/:id` | `staff` | Get booking detail |
| **Staff** | `POST` | `/api/v1/staff/bookings` | `staff` | Create walk-in booking |
| **Staff** | `POST` | `/api/v1/staff/bookings/:id/check-in` | `staff` | Check-in customer |
| **Staff** | `POST` | `/api/v1/staff/bookings/:id/close` | `staff` | Close booking session |
| **Staff** | `POST` | `/api/v1/staff/bookings/:id/cancel` | `staff` | Cancel booking |
| **Staff Admin** | `GET` | `/api/v1/staff/closures` | `staff_admin` | List room closures |
| **Staff Admin** | `POST` | `/api/v1/staff/closures` | `staff_admin` | Create room closure |
| **Staff Admin** | `DELETE` | `/api/v1/staff/closures/:id` | `staff_admin` | Delete room closure |
| **Staff Admin** | `GET` | `/api/v1/staff/people` | `staff_admin` | List staff accounts |
| **Staff Admin** | `POST` | `/api/v1/staff/people` | `staff_admin` | Create staff account |
| **Staff Admin** | `PATCH` | `/api/v1/staff/people/:id` | `staff_admin` | Update staff account |
