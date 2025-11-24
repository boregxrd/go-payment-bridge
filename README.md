# Payment Bridge API

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Clean Architecture](https://img.shields.io/badge/architecture-clean-brightgreen.svg)](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)

A robust, production-ready Go payment processing service that bridges HTTP APIs with legacy file-based banking systems. This project demonstrates **Clean Architecture**, **SOLID principles**, and enterprise-grade patterns for handling financial transactions.

## Key Features and Enterprise Patterns

### Transaction Security & Reliability

* **HTTP REST API**: Provides secure endpoints for payment creation and status checking.
* **Idempotency**: Critical feature that prevents **duplicate payments** using unique transaction keys.
* **Graceful Shutdown**: Context-aware handling of in-flight requests during termination to prevent data loss.
* **Schema Validation**: Ensures all incoming API requests meet the required format.
* **Error Handling**: Proper error wrapping and context for clear operational diagnostics.
* **Structured Logging**: Clear, actionable log messages for easy debugging and monitoring.

### Bank Integration & Financial Compliance

* **ISO 20022 Compliance**: Generates `pain.008.002.02` compliant XML payment files, adhering to the industry-standard SEPA format.
* **Async Bank Integration**: Uses a **file watcher system** for non-blocking processing of CSV responses from banks (reconciliation).
* **Payment Lifecycle Management**: Correctly tracks transactions through **Pending → Processing → Completed/Failed** states.
* **IBAN Validation**: Robust handling and validation of International Bank Account Numbers.

### Software Engineering Excellence

* **Clean Architecture**: Clear separation of concerns for maintainability, testability, and framework independence.
* **SOLID Principles**: Practical application of Dependency Inversion, Single Responsibility, and Interface Segregation.
* **Dependency Injection**: All dependencies are injected via constructors, not instantiated internally.
* **Configuration Management**: Environment-based configuration for easy deployment across development and production environments.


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

## API Documentation

### Create Payment
`POST /payments`

Creates a new payment and generates an ISO 20022 XML file for bank processing.

**Headers:**
- `Authorization`: Basic Auth (default: `admin` / `secret123`)
- `Content-Type`: `application/json`

**Request Body:**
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

**Response (200 OK):**
```json
{
    "id": 1,
    "debtor_iban": "FR1112739000504482744411A64",
    "debtor_name": "Company A",
    "creditor_iban": "DE65500105179799248552",
    "creditor_name": "Beneficiary B",
    "amount": 100.50,
    "idempotency_unique_key": "PAY-123456",
    "status": "pending",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
}
```

**Error Responses:**
- `400 Bad Request`: Invalid JSON or validation failure
- `401 Unauthorized`: Missing or invalid authentication
- `500 Internal Server Error`: Server error

### Health Check
`GET /health`

Returns the health status of the service.

**Response (200 OK):**
```json
{
    "status": "healthy"
}
```

## Bank Integration Flow

1. **Request**: Client sends payment request via API
2. **Validation**: System validates request against JSON schema
3. **Idempotency Check**: Verifies no duplicate payment exists
4. **Storage**: Payment stored in SQLite database with `pending` status
5. **XML Generation**: ISO 20022 XML file created in `bank/` directory
6. **Bank Processing**: External bank system processes the XML file
7. **Response Monitoring**: File watcher detects CSV response in `bank/` directory
8. **Reconciliation**: System updates payment status based on CSV content
9. **Archival**: Response file moved to archive folder

### Example Bank Response CSV
```csv
idempotency_key,status
PAY-123456,completed
```

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/boregxrd/go-payment-bridge.git
   cd go-payment-bridge
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Configure environment:
   ```bash
   cp .env.example .env
   # Edit .env with your preferred settings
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

The server will start on `http://localhost:8080` (configurable via `.env`)

### Running Tests

**Windows:**
```powershell
./test.ps1
```

This script runs comprehensive integration tests including:
- Health checks
- Payment creation
- Idempotency verification
- Authentication
- Request validation
- Bank response simulation


## About This Project

This project was created as a portfolio demonstration of enterprise-grade Go development practices, showcasing Clean Architecture, SOLID principles, and production-ready patterns for payment processing systems.