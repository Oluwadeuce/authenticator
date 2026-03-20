# Authenticator API

This is a REST API built with Go and Gin framework, demonstrating authentication handling, middleware implementation, and clean route organization.

---

## Features

- User authentication with request validation
- Custom middleware for protecting routes
- Layered architecture separating concerns cleanly — middleware, models, routes, and handlers
- Structured JSON responses with appropriate HTTP status codes
- Error handling for unauthorized and invalid requests

---

## Project Structure

```
authenticator/
├── Middleware/     # Auth middleware — request interception and validation
├── Models/         # Data structures and user types
├── Routes/         # Route definitions and grouping (protected vs public)
├── handlers/       # Request handler logic
├── main.go         # Entry point and server setup
├── go.mod
└── go.sum
```

---

## Getting Started

### Prerequisites

- [Go 1.21+](https://golang.org/dl/)

### Run Locally

```bash
# Clone the repository
git clone https://github.com/Oluwadeuce/authenticator.git
cd authenticator

# Install dependencies
go mod tidy

# Start the server
go run main.go
```

The server runs on `http://localhost:8080` by default.

---

## API Endpoints

| Method | Endpoint | Access | Description |
|--------|----------|--------|-------------|
| POST | `/register` | Public | Register a new user |
| POST | `/login` | Public | Authenticate and receive a token |
| GET | `/profile` | Protected | Access authenticated user data |

### Example — Login Request

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username": "hannah", "password": "secret"}'
```

### Example — Protected Route

```bash
curl http://localhost:8080/profile \
  -H "Authorization: Bearer <your-token>"
```

---

## How the Middleware Works

Incoming requests to protected routes pass through the auth middleware before reaching the handler. The middleware validates the request credentials/token and either allows the request through or returns a `401 Unauthorized` response — keeping the handler logic clean and focused.

---

## Tech Stack

- **Language:** Go
- **Framework:** Gin
- **Auth:** Custom middleware-based authentication

---



**Hannah Bamgbelu Gbemisola**  
Backend Developer — Golang
[GitHub](https://github.com/Oluwadeuce)
