
# Sezzle Calculator

A full-stack calculator built with React, TypeScript and Go for the Sezzle Technical Challenge.

## Features

- Addition, subtraction, multiplication and division
- Decimal and negative number support
- Clear, backspace and sign toggle
- Input validation and API error handling
- Responsive interface
- Automated tests and coverage reports

## Getting Started

### Prerequisites

- Go
- Node.js
- npm

### Backend

From the project root:

```bash
cd backend
go run .
```

The backend runs on http://localhost:8080.

### Frontend

In a separate terminal, from the project root:

```bash
cd frontend
npm ci
npm run dev
```

Open http://localhost:5173.

Both servers must be running. The Vite development proxy forwards API requests to the Go backend.

## API

### POST /api/calculate

Content-Type: application/json

Request:

```json
{
  "operation": "add",
  "a": 12,
  "b": 5
}
```

Supported operations: `add`, `subtract`, `multiply`, `divide`.

Successful response (HTTP 200):

```json
{
  "result": 17
}
```

Error response example (HTTP 400):

```json
{
  "error": "Cannot divide by 0"
}
```

Unsupported HTTP methods return HTTP 405.

### GET /health

Checks whether the backend server is running.

## Architecture and Design Decisions

- **Backend:** Uses Go's standard library to minimize external dependencies.
- **Separation of concerns:** Arithmetic logic is isolated from HTTP request handling.
- **Validation:** Pointer fields distinguish missing operands from valid zero values.
- **Frontend:** React's `useState` manages input, operations, loading and errors.
- **Display:** Stored as a string to preserve intermediate decimal input.
- **Testing:** Backend tests cover arithmetic and HTTP handlers. Frontend tests use mocked API responses to test user interactions independently.

## Tests and Coverage

### Backend

Run from the backend directory:

```bash
go test ./...
go test "-coverprofile=coverage.out" ./...
go tool cover "-html=coverage.out" -o coverage.html
```

### Frontend

Run from the frontend directory:

```bash
npm test
npm run test:coverage
```

| Component | Statement Coverage |
|-----------|-------------------:|
| Backend   | 80.4%              |
| Frontend  | 91.56%             |

HTML coverage reports are generated at:

- `backend/coverage.html`
- `frontend/coverage/index.html`

## Limitations

- Floating-point arithmetic may introduce rounding differences.
- Automatic chained calculations are not supported.
- Production deployment configuration is outside the current scope.

## AI Usage

ChatGPT was used for technical guidance, code generation, debugging, testing and code review.

See [AI_PROMPTS.md](AI_PROMPTS.md) for details.
