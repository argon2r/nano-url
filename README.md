# Nano URL - URL Shortener Service

A lightweight, high-performance URL shortening service built with Go and Redis. Shorten long URLs, create custom short codes, and manage expiration times with built-in rate limiting.

## Features

✨ **Core Features:**
- Create shortened URLs with automatic or custom short codes
- Resolve shortened URLs with 301 redirects
- Set custom expiration times for URLs
- Built-in rate limiting per IP address
- URL validation using govalidator
- Domain conflict detection (prevents shortening the service's own domain)
- RESTful API
- Production-ready Docker setup

## Prerequisites

Before you begin, ensure you have the following installed:

- **Docker** and **Docker Compose** (v2.0+)
- **Go** 1.25.4+ (for local development without Docker)
- **Redis** (optional, if running without Docker)

## Quick Start with Docker

### 1. Clone the Repository
```bash
git clone https://github.com/argon2r/nano-url.git
cd nano-url
```

### 2. Configure Environment Variables

**Default Configuration:**
```
DB_ADDR=db:6379
DB_PASS=
APP_PORT=:3000
DOMAIN=localhost:3000
API_QUOTA=10
```

Modify these values as needed for your environment.

### 3. Build and Run with Docker Compose
```bash
docker compose up -d
```

This will:
- Build the API container (Go application)
- Build the Redis database container
- Create a persistent volume for Redis data
- Start both services on the default network

### 4. Verify Services are Running
```bash
docker ps
```

You should see:
- `nano-url-api-1` running on port **3000**
- `nano-url-db-1` (Redis) running on port **6379**


## Usage Examples

### Using cURL

**Shorten a URL:**
```bash
curl -X POST http://localhost:3000/api/v1 \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://www.github.com",
    "short": "gh",
    "expiry": 48
  }'
```

**Resolve a shortened URL:**
```bash
curl -L http://localhost:3000/gh
```

### Using Postman

1. Open Postman
2. Create a new POST request to `http://localhost:3000/api/v1`
3. Set header: `Content-Type: application/json`
4. Set body (JSON):
```json
{
  "url": "https://www.example.com",
  "short": "ex",
  "expiry": 24
}
```
5. Click Send


## Author

**Argon** - GitHub: [@argon2r](https://github.com/argon2r)
