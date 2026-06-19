<div align="center">

# 🔐 Loksewa API

[![Go](https://img.shields.io/badge/Go-1.24-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Build Status](https://img.shields.io/badge/build-passing-brightgreen.svg)]()

**A production-ready authentication and RBAC API built with Go, Gin, and PostgreSQL**

</div>

---

## 📋 Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Tech Stack](#tech-stack)
- [Quick Start](#quick-start)
- [API Documentation](#api-documentation)
- [Database Migrations](#database-migrations)
- [Docker Setup](#docker-setup)
- [Environment Variables](#environment-variables)
- [Architecture](#architecture)
- [Testing](#testing)
- [Security](#security)

---

## 🚀 Overview

Loksewa API is a robust authentication and authorization service providing:
- **JWT-based authentication** with secure key pair generation
- **Role-Based Access Control (RBAC)** with granular permissions
- **Session management** with Redis caching
- **PostgreSQL persistence** with migration support
- **OpenTelemetry tracing** and structured logging
- **OpenAPI/Swagger documentation**

## ✨ Features

| Feature | Description |
|---------|-------------|
| 🔐 **Authentication** | JWT tokens with RSA key pair generation |
| 👥 **RBAC** | Role-based access control with permission management |
| 🗄️ **PostgreSQL** | Database persistence with migration support |
| 📈 **Observability** | OpenTelemetry tracing and structured logging |
| 🔄 **Caching** | Redis for session management |
| 📚 **Documentation** | Auto-generated OpenAPI/Swagger docs |
| 🐳 **Docker** | Multi-stage build for production |

## 🛠️ Tech Stack

| Category | Technology |
|----------|------------|
| **Language** | Go 1.24 |
| **Web Framework** | Gin |
| **Database** | PostgreSQL |
| **ORM** | GORM |
| **Caching** | Redis |
| **Authentication** | JWT (RS256) |
| **Observability** | OpenTelemetry, Zap logger |
| **API Docs** | Swagger/OpenAPI |
| **Containerization** | Docker, Distroless |

## 🚀 Quick Start

### Prerequisites
- Go 1.24+
- PostgreSQL 14+
- Redis 7+
- Docker (optional)

### 1. Clone Repository
```bash
git clone https://github.com/TejendraSinghBhandari/loksewa.git
cd loksewa
```

### 2. Environment Setup
```bash
cp .env.example .env
# Edit .env with your configuration
```

### 3. Database Migrations
```bash
make migrate-up N=1
```

### 5. Run Application
```bash
make run
```

The API will be available at `http://localhost:4040`

### 6. Live Reload with Air (Optional)
For development with automatic code reloading:

**Install Air:**
```bash
go install github.com/air-verse/air@latest
```

**Run with live reload:**
```bash
make air
```
or directly:
```bash
air
```

Air will watch for file changes and automatically rebuild/restart the application. Configuration is in `.air.toml`.

## 📚 API Documentation

### Swagger UI
Available at: `http://localhost:8080/swagger/index.html`

**Generate/Update Swagger docs:**
```bash
make swag
```

**Note:** Disable Swagger in production via `.env`:
```bash
SWAGGER_ENABLED=false
```

## 🗄️ Database Migrations

### Create Migration
```bash
make migrate-create NAME=create_users_table
```

### Run Migrations
```bash
make migrate-up N=1  # Run 1 migration
```

### Rollback Migration
```bash
migrate -source "file://./migrations" -database "postgres://..." down 1
```

## 🐳 Docker Setup

### Build Image
```bash
make docker-build TAG=loksewa:latest
```

### Run with Docker Compose
```bash
docker-compose up -d
```

### Environment Configuration
See `.env.example` for all available environment variables.

## 📁 Project Structure

```
loksewa/
├── cmd/
│   └── main.go           # Application entry point
├── internal/
│   ├── database/         # Database connection
│   ├── errors/           # Error handling
│   ├── middleware/       # HTTP middleware
│   ├── repository/       # Data access layer
│   ├── routes/           # API routes
│   └── utils/            # Utilities
├── migrations/           # Database migrations
├── pkg/                  # Shared packages
├── docs/                 # Generated Swagger docs
├── Dockerfile            # Multi-stage build
├── docker-compose.yaml   # Local development
├── Makefile              # Build automation
└── roles_permissions.yaml # RBAC configuration
```

## 🔧 Makefile Commands

| Command | Description |
|---------|-------------|
| `make run` | Run application locally |
| `make build` | Build binary |
| `make fmt` | Format code |
| `make vet` | Run go vet |
| `make swag` | Generate Swagger docs |
| `make migrate-create NAME=...` | Create migration |
| `make migrate-up N=...` | Run migrations |
| `make docker-build TAG=...` | Build Docker image |

## 🛡️ Security

### JWT Authentication
- Ed25519 signature algorithm
- Token expiration and refresh mechanisms

### Environment Variables
Never commit `.env` file. Use `.env.example` as template.

### Production Checklist
- [ ] Set `SWAGGER_ENABLED=false`
- [ ] Use secure PostgreSQL connection
- [ ] Configure Redis authentication
- [ ] Set strong JWT secrets
- [ ] Enable HTTPS/TLS
- [ ] Configure firewall rules

