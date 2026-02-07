# Mampu Golang Test

A Go application demonstrating atomic transaction handling with PostgreSQL for user balance withdrawals using pessimistic locking.

## Overview

This project implements a simple financial transaction system with the following features:
- **User Balance Management**: Store and retrieve user account balances
- **Atomic Withdrawals**: Execute withdrawals with database transaction safety
- **Pessimistic Locking**: Prevent race conditions using database-level locks
- **Transaction Logging**: Record all withdrawal transactions for audit trails

## Tech Stack

- **Language**: Go 1.23
- **Framework**: Gin (HTTP web framework)
- **Database**: PostgreSQL 15
- **ORM**: GORM (Go Object-Relational Mapping)
- **Containerization**: Docker & Docker Compose

## Project Structure

```
.
├── main.go              # Database initialization and server setup
├── handlers.go          # API endpoint handlers
├── models.go            # Data models (User, TransactionRecord)
├── go.mod              # Go module dependencies
├── database.sql        # Database schema and initial data
├── docker-compose.yaml # Multi-container orchestration
├── Dockerfile          # Container build configuration
└── README.md           # This file
```

## Dependencies

- `github.com/gin-gonic/gin@v1.9.1` - Web framework
- `github.com/joho/godotenv@v1.5.1` - Environment variable loading
- `gorm.io/driver/postgres@v1.5.2` - PostgreSQL driver for GORM
- `gorm.io/gorm@v1.25.4` - ORM library

## Getting Started

### Option 1: Using Docker Compose (Recommended)

**Prerequisites**: Docker and Docker Compose installed

1. Navigate to the project directory:
```bash
cd mampu_golang_test
```

2. Start the application and database:
```bash
docker-compose up --build
```

The application will:
- Build the Go application image
- Start a PostgreSQL database container
- Wait for the database to be ready (health checks)
- Initialize the database with schema and sample data
- Run the application on port 8080

3. Verify it's running by checking the logs or making a request:
```bash
curl http://localhost:8080/balance/1
```

### Option 2: Local Development

**Prerequisites**: Go 1.23, PostgreSQL 15

1. Create a `.env` file with database credentials:
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=user
DB_PASSWORD=password
DB_NAME=mampu-test
DB_SSLMODE=disable
```

2. Set up PostgreSQL and create the database:
```bash
# Connect to PostgreSQL and run:
psql -U user -d mampu-test -f database.sql
```

3. Install dependencies:
```bash
go mod download
```

4. Run the application:
```bash
go run main.go
```

The application will start on `http://localhost:8080`

## API Specifications

### 1. Get User Balance
**Endpoint**: `GET /balance/:id`

**Description**: Retrieve the current balance for a user

**Parameters**:
- `id` (path parameter): User ID

**Response** (200 OK):
```json
{
  "id": 1,
  "name": "Mampu Test User",
  "balance": 100000
}
```

**Error Response** (404 Not Found):
```json
{
  "error": "User not found"
}
```

---

### 2. Withdraw Funds
**Endpoint**: `POST /withdraw`

**Description**: Withdraw funds from a user's account with atomic transaction safety

**Request Body**:
```json
{
  "user_id": 1,
  "amount": 5000
}
```

**Parameters**:
- `user_id` (required): The ID of the user
- `amount` (required): Amount to withdraw in cents/minor units (must be > 0)

**Response** (200 OK):
```json
{
  "message": "Withdrawal successful"
}
```

**Error Responses**:

- 400 Bad Request (invalid input):
```json
{
  "error": "Invalid input. Amount must be greater than 0"
}
```

- 409 Conflict (insufficient balance or user not found):
```json
{
  "error": "insufficient balance"
}
```
or
```json
{
  "error": "user not found"
}
```

## Database Schema

### Users Table
| Column | Type | Constraints |
|--------|------|-------------|
| id | SERIAL | PRIMARY KEY |
| name | VARCHAR(100) | NOT NULL |
| balance | BIGINT | NOT NULL, DEFAULT 0 |
| updated_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP |

### Transactions Table
| Column | Type | Constraints |
|--------|------|-------------|
| id | SERIAL | PRIMARY KEY |
| user_id | INTEGER | REFERENCES users(id) ON DELETE CASCADE |
| amount | BIGINT | NOT NULL |
| transaction_type | VARCHAR(20) | NOT NULL |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP |

**Indexes**:
- `idx_transactions_user_id` on `transactions(user_id)`

## Sample Data

The database is initialized with two test users:
1. **Mampu Test User** - Balance: 100,000 cents ($1,000.00)
2. **Low Balance User** - Balance: 5,000 cents ($50.00)

## Key Features Explained

### Atomic Transactions
All withdrawal operations are wrapped in a database transaction, ensuring that either both the balance update and transaction log are saved, or neither is saved.

### Pessimistic Locking
The withdrawal handler uses `Clauses(clause.Locking{Strength: "UPDATE"})` to acquire a row-level lock (`FOR UPDATE` in SQL), preventing race conditions when multiple withdrawals are attempted simultaneously.

### Connection Retry Logic
The application includes a retry mechanism that attempts to connect to the database 5 times before failing, accounting for startup timing in containerized environments.

## Testing

### Example cURL Requests

Get balance for user 1:
```bash
curl http://localhost:8080/balance/1
```

Withdraw 10,000 cents from user 1:
```bash
curl -X POST http://localhost:8080/withdraw \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "amount": 10000}'
```

Attempt withdrawal with insufficient funds:
```bash
curl -X POST http://localhost:8080/withdraw \
  -H "Content-Type: application/json" \
  -d '{"user_id": 2, "amount": 100000}'
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | PostgreSQL host | localhost |
| `DB_PORT` | PostgreSQL port | 5432 |
| `DB_USER` | Database user | user |
| `DB_PASSWORD` | Database password | password |
| `DB_NAME` | Database name | mampu-test |
| `DB_SSLMODE` | SSL mode for connection | disable |

## Stopping the Application

**With Docker Compose**:
```bash
docker-compose down
```

To also remove volumes:
```bash
docker-compose down -v
```

## License

MIT
