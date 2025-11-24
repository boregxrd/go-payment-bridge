# Payment Bridge API

A robust, production-ready Go payment processing service that bridges HTTP APIs with legacy file-based banking systems. This project demonstrates Clean Architecture, SOLID principles, and enterprise-grade patterns for handling financial transactions.

## Features

- **HTTP REST API**: Secure endpoints for payment creation and status checking.
- **ISO 20022 Support**: Generates `pain.008.002.02` compliant XML payment files.
- **Async Bank Integration**: File watcher system to process CSV responses from banks.
- **Idempotency**: Prevents duplicate payments using unique keys.
- **SQLite Storage**: Self-contained database with automatic schema management.
- **Clean Architecture**: Separation of concerns (Handler -> Service -> Repository).
- **Graceful Shutdown**: Handles in-flight requests safely during termination.

## Architecture

The project follows **Clean Architecture** principles to ensure maintainability and testability:

```
┌─────────────────────────────────────────────┐
│          Presentation Layer                  │
│   (Handler + Middleware)                     │
│   - HTTP concerns only                       │
└──────────────┬──────────────────────────────┘
               │ depends on ↓
┌──────────────▼──────────────────────────────┐
│          Application Layer                   │
│   (Service)                                  │
│   - Business logic orchestration             │
│   - Validation, idempotency, workflow        │
└──────────────┬──────────────────────────────┘
               │ depends on ↓
┌──────────────▼──────────────────────────────┐
│          Infrastructure Layer                │
│   (Repository + XMLGen)                      │
│   - Database access, file operations         │
└──────────────┬──────────────────────────────┘
               │ depends on ↓
┌──────────────▼──────────────────────────────┐
│          Domain Layer                        │
│   (Model)                                    │
│   - Pure entities, no dependencies           │
└─────────────────────────────────────────────┘
```

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Installation

1. Clone the repository
2. Install dependencies:
   ```bash
   go mod tidy
   ```
3. Configure environment:
   ```bash
   cp .env.example .env
   ```

### Running the Application

**Windows:**
```powershell
./run.ps1
```

**Linux/Mac:**
```bash
go run cmd/main.go
```

### Running Tests

**Windows:**
```powershell
./test.ps1
```

## API Documentation

### Create Payment
`POST /payments`

**Headers:**
- `Authorization`: Basic Auth (default: `admin` / `secret123`)
- `Content-Type`: `application/json`

**Body:**
```json
{
    "debtor_iban": "FR1112739000504482744411A64",
    "debtor_name": "Company A",
    "creditor_iban": "DE65500105179799248552",
    "creditor_name": "Beneficiary B",
    "amount": 100.50,
    "idempotency_unique_key": "PAY-123456"
}
```

### Health Check
`GET /health`

## Bank Integration Flow

1. **Request**: Client sends payment request via API.
2. **Processing**: System validates request, checks idempotency, and stores in DB.
3. **XML Generation**: System generates ISO 20022 XML file in `bank/` directory.
4. **Bank Response**: System watches `bank/` for CSV response files.
5. **Reconciliation**: System updates payment status based on CSV content and archives the file.