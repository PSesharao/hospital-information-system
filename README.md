# Hospital Information System

A middleware system for searching and displaying patient information from Hospital Information Systems (HIS).

## Tech Stack

- **Go** - Backend language
- **Gin Framework** - HTTP web framework
- **PostgreSQL** - Database
- **Docker & Docker Compose** - Containerization
- **Nginx** - Reverse proxy and load balancer
- **JWT** - Authentication

## Features

- Staff authentication and authorization
- Hospital-scoped patient search
- External Hospital API integration
- Comprehensive unit tests
- Docker containerization with Nginx

## API Endpoints

### Swagger Documentation
- `GET /swagger/index.html` - Interactive API documentation

### Staff Management
- `POST /staff/create` - Create new staff member
- `POST /staff/login` - Staff login

### Patient Search (Requires Authentication)
- `GET /patient/search` - Search patients with optional filters

### Mock Hospital A API
- `GET /hospital-a/patient/search/{id}` - Mock external hospital API

## Setup and Installation

### Prerequisites
- Docker and Docker Compose
- Go 1.21+ (for local development)

### Environment Variables
Create a `.env` file:
```
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=hospital_system
JWT_SECRET=your-secret-key
```

### Running with Docker Compose

1. Clone the repository
2. Build and start services:
```bash
docker-compose up --build
```

3. The API will be available at `http://localhost`
4. Swagger documentation will be available at `http://localhost/swagger/index.html`

### Running Tests

```bash
go test -v
```

## API Usage Examples

### 1. Create Staff
```bash
curl -X POST http://localhost/staff/create \
  -H "Content-Type: application/json" \
  -d '{
    "username": "doctor1",
    "password": "password123",
    "hospital": "General Hospital"
  }'
```

### 2. Staff Login
```bash
curl -X POST http://localhost/staff/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "doctor1",
    "password": "password123",
    "hospital": "General Hospital"
  }'
```

### 3. Search Patients
```bash
curl -X GET "http://localhost/patient/search?first_name=John&last_name=Doe" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 4. Mock Hospital A API
```bash
curl -X GET http://localhost/hospital-a/patient/search/1234567890123
```

## Database Schema

### Hospital
- `id` (Primary Key)
- `name` (Unique)
- `created_at`, `updated_at`

### Staff
- `id` (Primary Key)
- `username` (Unique)
- `password_hash`
- `hospital_id` (Foreign Key)
- `created_at`, `updated_at`

### Patient
- `id` (Primary Key)
- `hospital_id` (Foreign Key)
- `patient_hn`
- `national_id`, `passport_id`
- `first_name_th`, `middle_name_th`, `last_name_th`
- `first_name_en`, `middle_name_en`, `last_name_en`
- `date_of_birth`
- `phone_number`, `email`
- `gender`
- `created_at`, `updated_at`

## Architecture

The system follows a clean architecture pattern:
- **Handlers** - HTTP request handling
- **Models** - Database entities
- **Config** - Database configuration
- **Middleware** - Authentication middleware
- **Utils** - JWT utilities

## Security Features

- JWT-based authentication
- Hospital-scoped data access
- Password hashing with bcrypt
- Input validation and sanitization