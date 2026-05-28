# Visa / Pismo Challenge — Accounts & Transactions API

A REST API built in Go for managing bank accounts and financial transactions. This project was developed as part of the **Visa / Pismo** technical challenge.

The service exposes endpoints to create accounts, retrieve account details, and register transactions linked to existing accounts. Data is persisted in PostgreSQL.

## Features

- Create accounts with a unique document number
- Retrieve an account by ID
- Register transactions against an existing account
- Predefined operation types (purchase, installment purchase, withdrawal, payment)
- Automatic SQL migrations on startup
- Health check endpoint

## Tech Stack

- **Go 1.24**
- **PostgreSQL 15**
- **Docker Compose** (local database)
- Standard library `net/http` with Go 1.22+ path parameters

## Architecture

The project follows a layered architecture with dependency injection:

```
HTTP Handler → Service → Repository → PostgreSQL
```

| Layer        | Responsibility                                      |
|--------------|-----------------------------------------------------|
| `handlers`   | HTTP request/response, JSON serialization           |
| `service`    | Business rules and validation                       |
| `repository` | Database access                                     |
| `models`     | Domain types and request/response structs           |
| `db`         | Database connection and migration runner            |

## Prerequisites

- Go 1.24+
- Docker and Docker Compose (for the database)

## Getting Started

### 1. Start the database

```bash
docker compose up -d
```

This starts PostgreSQL on port `5432` and runs the initial migration from `migrations/`.

Default credentials:

| Variable | Default   |
|----------|-----------|
| `DB_HOST`     | `localhost` |
| `DB_PORT`     | `5432`      |
| `DB_USER`     | `visa`      |
| `DB_PASSWORD` | `secret`    |
| `DB_NAME`     | `visa`      |

### 2. Run the API

From the project root:

```bash
go run ./cmd
```

The server listens on `:8080` by default. Override with the `PORT` environment variable.

### 3. Verify the service

```bash
curl http://localhost:8080/health
```

Expected response: `ok`

## Environment Variables

| Variable              | Description                          | Default     |
|-----------------------|--------------------------------------|-------------|
| `PORT`                | HTTP server port                     | `8080`      |
| `DB_HOST`             | PostgreSQL host                      | `localhost` |
| `DB_PORT`             | PostgreSQL port                      | `5432`      |
| `DB_USER`             | Database user                        | `visa`      |
| `DB_PASSWORD`         | Database password                    | `secret`    |
| `DB_NAME`             | Database name                        | `visa`      |
| `DB_MIGRATIONS_PATH`  | Path to SQL migration files          | auto-detect |

## API Reference

### Health Check

```
GET /health
```

### Create Account

```
POST /accounts
Content-Type: application/json
```

**Request body:**

```json
{
  "document_number": "12345678901"
}
```

**Response `201 Created`:**

```json
{
  "account_id": 1,
  "document_number": "12345678901"
}
```

### Get Account by ID

```
GET /accounts/{account_id}
```

**Example:**

```bash
curl http://localhost:8080/accounts/1
```

**Response `200 OK`:**

```json
{
  "account_id": 1,
  "document_number": "12345678901"
}
```

### Create Transaction

```
POST /transactions
Content-Type: application/json
```

**Request body:**

```json
{
  "account_id": 1,
  "operation_type_id": 1,
  "amount": 150.75
}
```

**Response `201 Created`:**

```json
{
  "transaction_id": 1,
  "account_id": 1,
  "operation_type_id": 1,
  "amount": 150.75,
  "event_date": "2026-05-25T10:30:00Z"
}
```

The `event_date` is set automatically by the server at creation time.

Transactions require a valid `account_id`. If the account does not exist, the API returns `400 Bad Request`.

Amounts are received and returned as decimal floats in the API. Internally, the database stores them as **integer cents** in the `amount_cents` column (e.g. `15075` for `150.75`) to avoid floating-point precision issues.

## Operation Types

| ID | Description            |
|----|------------------------|
| 1  | `PURCHASE`             |
| 2  | `INSTALLMENT_PURCHASE` |
| 3  | `WITHDRAWAL`           |
| 4  | `PAYMENT`              |

## Project Structure

```
.
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── db/                     # Database connection and migrations
│   ├── handlers/               # HTTP handlers
│   ├── models/                 # Domain models
│   ├── repository/             # PostgreSQL repositories
│   └── service/                # Business logic
├── migrations/
│   └── 001_create_tables.sql   # Schema and seed data
├── docs/
│   └── swagger.yaml            # OpenAPI specification
└── docker-compose.yml
```

## Running Tests

```bash
go test ./...
```

## License

This project was created for the Visa / Pismo technical challenge.
