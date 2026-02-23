# Hospital Information System

A middleware system for searching and displaying patient information from Hospital Information Systems (HIS).

## Quick Start

### Prerequisites
- Docker and Docker Compose

### Running the Application

1. Clone the repository
2. Start the services:
```bash
docker-compose up --build
```

3. Access the application:
   - **API**: `http://localhost`
   - **Swagger Documentation**: `http://localhost/swagger/index.html`

## ER Diagram

![ER Diagram](assets/er-diagram.png)

## API Usage

### Authentication Flow
1. **Create Staff**: Use `/staff/create` endpoint
2. **Login**: Use `/staff/login` to get JWT token
3. **Search Patients**: Use `/patient/search` with Bearer token

### Sample Hospitals
- Hospital A, Hospital B, Hospital C (pre-seeded with patient data)

## Tech Stack
- Go + Gin Framework
- PostgreSQL
- Docker + Nginx
- JWT Authentication
- Swagger Documentation