# FizzBuzz API

A simple HTTP API to generate the classic FizzBuzz sequence with Swagger/OpenAPI support.

## 📝 Features

- `/v1/healthz` endpoint for health checks.
- `/v1/fizzbuzz` endpoint to generate FizzBuzz sequences with customizable parameters.
- `/v1/stats` endpoint to retrieve the most frequent request.
- API documentation available in development environment at `/redoc` and `/docs`.
- Dockerized for easy deployment.

---

## ⚡ Installation

### Prerequisites

- Go >= 1.24
- Make
- Docker & Docker Compose (optional)

---

### 🔹 Running Locally with Make

1. Generate code from Goa design:


2. Build & Run the API:

```bash
make run
```

---

### 🔹 Using Docker

1. Build and run the API:  

```bash
docker build -t fizzbuzz-api .
```

2. Run the API:

```bash
docker run -d -p 8080:8080 -e SHOW_API_DOCS=true fizzbuzz-api  
```

### 🔹 Using Docker Compose

1. Start the API:

```bash
docker compose up
```
2. Run in detached mode:

```bash
docker compose up -d
```
3. View logs:

```bash
docker compose logs -f
```
4. Stop and remove all containers, networks, and volumes created by Compose:

```bash
docker compose down
```

## 🔗 Access the endpoints:

FizzBuzz: http://localhost:8080/v1/fizzbuzz?limit=15&int1=3&int2=5&str1=Fizz&str2=Buzz

Stats: http://localhost:8080/v1/stats

Health check: http://localhost:8080/v1/healthz

Swagger (if SHOW_API_DOCS=true): http://localhost:8080/docs/ and http://localhost:8080/redoc

### 🔹 Swagger UI

```bash
http://localhost:8080/docs/
```
- Explore all available endpoints and test requests interactively.

### 🔹 Using curl

- Health check

```bash
curl http://localhost:8080/v1/healthz
```

- FizzBuzz endpoint

```bash
curl http://localhost:8080/v1/fizzbuzz?limit=15&int1=3&int2=5&str1=Fizz&str2=Buzz
```

- Stats endpoint

```bash
curl http://localhost:8080/v1/stats
```