# Hospital Information System - Project Structure

## Overview
A middleware system for searching and displaying patient information from Hospital Information Systems (HIS) built with Go, PostgreSQL, and Docker.

## Directory Structure

```
hospital-information-system/
├── config/
│   └── database.go          # Database connection and configuration
├── docs/                    # Auto-generated Swagger documentation
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── handlers/                # HTTP request handlers
│   ├── external.go          # External hospital API endpoints
│   ├── patient.go           # Patient search endpoints
│   └── staff.go             # Staff management endpoints
├── middleware/              # HTTP middleware
│   └── auth.go              # JWT authentication middleware
├── models/                  # Database models/entities
│   ├── hospital.go          # Hospital entity
│   ├── patient.go           # Patient entity
│   └── staff.go             # Staff entity
├── utils/                   # Utility functions
│   └── jwt.go               # JWT token utilities
├── docker-compose.yml       # Docker services configuration
├── Dockerfile              # Application container definition
├── go.mod                  # Go module dependencies
├── go.sum                  # Go module checksums
├── main.go                 # Application entry point
├── main_test.go            # Application tests
├── nginx.conf              # Nginx reverse proxy configuration
└── README.md               # Project documentation
```

## Architecture Layers

### 1. **Presentation Layer** (`handlers/`)
- **staff.go**: Staff registration and authentication
- **patient.go**: Patient search with hospital scoping
- **external.go**: Mock external hospital API integration

### 2. **Business Logic Layer** (`middleware/`, `utils/`)
- **auth.go**: JWT token validation and hospital scoping
- **jwt.go**: Token generation and parsing utilities

### 3. **Data Access Layer** (`models/`, `config/`)
- **models/**: GORM database entities
- **config/database.go**: Database connection management

### 4. **Infrastructure Layer**
- **Docker**: Containerization with PostgreSQL and Nginx
- **Nginx**: Reverse proxy and load balancing
- **Swagger**: Auto-generated API documentation

## Key Design Patterns

### 1. **Clean Architecture**
- Separation of concerns across layers
- Dependency injection for database connections
- Interface-based design for testability

### 2. **Repository Pattern**
- GORM ORM for database operations
- Model-based data access
- Query building with method chaining

### 3. **Middleware Pattern**
- JWT authentication middleware
- Request/response logging
- Error handling middleware

### 4. **Factory Pattern**
- Database connection factory
- JWT token factory
- HTTP handler factory

## Security Implementation

### 1. **Authentication**
- JWT-based stateless authentication
- Password hashing with bcrypt
- Token expiration handling

### 2. **Authorization**
- Hospital-scoped data access
- Role-based access control
- Request validation

### 3. **Data Protection**
- Input sanitization
- SQL injection prevention (GORM)
- CORS configuration
