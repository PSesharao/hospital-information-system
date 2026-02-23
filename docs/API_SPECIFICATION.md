# Hospital Information System - API Specification

## Base URL
- **Development**: `http://localhost`
- **Swagger Documentation**: `http://localhost/swagger/index.html`

## Authentication
- **Type**: JWT Bearer Token
- **Header**: `Authorization: Bearer <token>`
- **Token Expiration**: 24 hours

## API Endpoints

### 1. Staff Management

#### 1.1 Create Staff
- **Endpoint**: `POST /staff/create`
- **Description**: Register a new staff member
- **Authentication**: None required
- **Request Body**:
```json
{
  "username": "doctor1",
  "password": "password123",
  "hospital": "Hospital A"
}
```
- **Response (201)**:
```json
{
  "message": "Staff created successfully",
  "staff": {
    "id": 1,
    "username": "doctor1",
    "hospital_id": 1,
    "hospital_name": "Hospital A"
  }
}
```
- **Error Responses**:
  - `400`: Bad request (validation errors)
  - `404`: Hospital not found
  - `409`: Username already exists
  - `500`: Internal server error

#### 1.2 Staff Login
- **Endpoint**: `POST /staff/login`
- **Description**: Authenticate staff and receive JWT token
- **Authentication**: None required
- **Request Body**:
```json
{
  "username": "doctor1",
  "password": "password123",
  "hospital": "Hospital A"
}
```
- **Response (200)**:
```json
{
  "message": "Login successful",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "staff": {
    "id": 1,
    "username": "doctor1",
    "hospital_id": 1,
    "hospital_name": "Hospital A"
  }
}
```
- **Error Responses**:
  - `400`: Bad request
  - `401`: Invalid credentials
  - `500`: Internal server error

### 2. Patient Search (Protected)

#### 2.1 Search Patients
- **Endpoint**: `GET /patient/search`
- **Description**: Search patients within authenticated staff's hospital
- **Authentication**: JWT Bearer Token required
- **Query Parameters** (all optional):
  - `national_id`: National ID (exact match)
  - `passport_id`: Passport ID (exact match)
  - `first_name`: First name (Thai or English, partial match)
  - `middle_name`: Middle name (Thai or English, partial match)
  - `last_name`: Last name (Thai or English, partial match)
  - `date_of_birth`: Date of birth (YYYY-MM-DD format)
  - `phone_number`: Phone number (exact match)
  - `email`: Email address (partial match)

- **Example Request**:
```
GET /patient/search?first_name=John&last_name=Smith
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

- **Response (200)**:
```json
{
  "patients": [
    {
      "id": 1,
      "hospital_id": 1,
      "patient_hn": "HN001",
      "national_id": "1234567890123",
      "passport_id": "P123456789",
      "first_name_th": "จอห์น",
      "middle_name_th": null,
      "last_name_th": "สมิธ",
      "first_name_en": "John",
      "middle_name_en": null,
      "last_name_en": "Smith",
      "date_of_birth": "1990-01-01T00:00:00Z",
      "phone_number": "0812345678",
      "email": "john.smith@hospitala.com",
      "gender": "M",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "count": 1,
  "hospital": {
    "id": 1,
    "name": "Hospital A"
  }
}
```
- **Error Responses**:
  - `400`: Bad request
  - `401`: Unauthorized (missing/invalid token)
  - `500`: Internal server error

### 3. External Hospital API

#### 3.1 Get Patient from External Hospital
- **Endpoint**: `GET /hospital-{hospital}/patient/search/{id}`
- **Description**: Retrieve patient from external hospital system
- **Authentication**: None required
- **Path Parameters**:
  - `hospital`: Hospital identifier (a, b, c, etc.)
  - `id`: Patient National ID or Passport ID

- **Example Request**:
```
GET /hospital-a/patient/search/1234567890123
```

- **Response (200)**:
```json
{
  "first_name_th": "จอห์น",
  "middle_name_th": null,
  "last_name_th": "สมิธ",
  "first_name_en": "John",
  "middle_name_en": null,
  "last_name_en": "Smith",
  "date_of_birth": "1990-01-01T00:00:00Z",
  "patient_hn": "HN001",
  "national_id": "1234567890123",
  "passport_id": "P123456789",
  "phone_number": "0812345678",
  "email": "john.smith@hospitala.com",
  "gender": "M"
}
```
- **Error Responses**:
  - `404`: Hospital or patient not found

### 4. Health Check

#### 4.1 Health Status
- **Endpoint**: `GET /health`
- **Description**: Check API health status
- **Authentication**: None required
- **Response (200)**:
```json
{
  "status": "healthy",
  "message": "Hospital Information System API is running"
}
```

## Data Models

### Staff Model
```json
{
  "id": "integer",
  "username": "string (unique)",
  "password_hash": "string (bcrypt)",
  "hospital_id": "integer (foreign key)",
  "created_at": "timestamp",
  "updated_at": "timestamp"
}
```

### Patient Model
```json
{
  "id": "integer",
  "hospital_id": "integer (foreign key)",
  "patient_hn": "string (hospital number)",
  "national_id": "string (nullable)",
  "passport_id": "string (nullable)",
  "first_name_th": "string (nullable)",
  "middle_name_th": "string (nullable)",
  "last_name_th": "string (nullable)",
  "first_name_en": "string (nullable)",
  "middle_name_en": "string (nullable)",
  "last_name_en": "string (nullable)",
  "date_of_birth": "date (nullable)",
  "phone_number": "string (nullable)",
  "email": "string (nullable)",
  "gender": "string (nullable, M/F)",
  "created_at": "timestamp",
  "updated_at": "timestamp"
}
```

### Hospital Model
```json
{
  "id": "integer",
  "name": "string (unique)",
  "created_at": "timestamp",
  "updated_at": "timestamp"
}
```

## Error Response Format
All error responses follow this format:
```json
{
  "error": "Error message description"
}
```

## Security Features

### 1. Authentication
- JWT tokens with 24-hour expiration
- Secure password hashing with bcrypt
- Hospital-scoped access control

### 2. Authorization
- Bearer token validation
- Hospital-based data isolation
- Role-based access control

### 3. Input Validation
- Request body validation
- Query parameter sanitization
- SQL injection prevention

