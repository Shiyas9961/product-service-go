# Product Service (Go)

A **Product CRUD microservice** built using **Go**, **MongoDB**, and **JWT-based authentication**.  
This service is part of a **microservices architecture** and relies on a **Node.js Auth Service** for token validation.

---

## 🚀 Features

- Product CRUD APIs
- JWT token validation via external Auth Service
- MongoDB integration
- Gorilla Mux router
- Swagger (OpenAPI) documentation
- Health check endpoint
- Unit tests
- Dockerized
- CI/CD ready

---

## 🏗 Architecture Overview

```
Client
  |
  |-- Authorization: Bearer <JWT>
  |
Product Service (Go)
  |
  |-- Validate Token
  |
Auth Service (Node.js)
```

- Product Service does **not** generate tokens  
- Token validation is delegated to Auth Service  
- Clean separation of responsibilities

---

## 📂 Project Structure

```
product-service-go
├── cmd
│   └── main.go
├── Dockerfile
├── docs
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── go.mod
├── go.sum
├── internal
│   ├── config
│   │   └── config.go
│   ├── db
│   │   └── mongo.go
│   ├── handlers
│   │   └── product_handler.go
│   ├── middleware
│   │   └── auth.go
│   ├── models
│   │   └── product.go
│   ├── routes
│   │   └── routes.go
│   └── services
│       └── auth_client.go
├── tests
│   ├── health_test.go
│   └── products_test.go
└── README.md
```

---

## ⚙️ Environment Variables

Create a `.env` file:

```env
PORT=8000
MONGO_URI=mongodb://localhost:27017
MONGO_DB_NAME=product_service
MONGO_COLLECTION_NAME=products
AUTH_SERVICE_VALIDATE_URL=http://localhost:5000
```

---

## ▶️ Run Locally

```bash
go mod tidy
go run cmd/main.go
```

Server starts at:

```
http://localhost:8000
```

---

## 🩺 Health Check

```
GET /health
```

Response:

```
OK
```

---

## 🔐 Authentication

All product APIs require a valid JWT token.

Request Header:

```
Authorization: Bearer <JWT_TOKEN>
```

Token validation is handled via **Node Auth Service**.

---

## 📦 Product APIs

| Method | Endpoint        | Description        |
|------|----------------|--------------------|
| POST | /api/products  | Create product     |
| GET  | /api/products  | Get all products   |

---

## 📘 Swagger API Docs

Swagger UI:

```
http://localhost:8000/swagger/index.html
```

### Using Auth in Swagger

1. Click **Authorize**
2. Enter:
   ```
   Bearer <JWT_TOKEN>
   ```
3. Call secured APIs

---

## 🧪 Running Tests

```bash
go test -v ./tests
```

---

## 🐳 Docker

### Build Image

```bash
docker build -t product-service-go .
```

### Run Container

```bash
docker run -p 8000:8000 --env-file .env product-service-go
```

---

## 🔄 CI Pipeline (Expected)

Typical CI steps:

1. Install Go
2. `go mod tidy`
3. `go test ./tests`
4. (Optional) Docker build

---

## 👤 Author

**Shiyas B**  
Backend / DevOps Engineer  

Go • Node.js • MongoDB • Docker • Microservices

---

## 📌 Notes

- Service is intentionally lightweight
- Authentication is centralized in Auth Service
- Designed for scalability & real-world usage