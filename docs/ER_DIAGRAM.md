# Hospital Information System - Entity Relationship Diagram

## Database Schema Overview

The Hospital Information System uses a PostgreSQL database with three main entities: Hospital, Staff, and Patient. The system implements hospital-scoped data access where staff can only access patients from their assigned hospital.

## Entity Relationship Diagram

![ER Diagram](er-diagram.png)

## Entity Descriptions

### 1. HOSPITAL
**Purpose**: Represents healthcare institutions in the system

| Column     | Type         | Constraints | Description |
|------------|--------------|-------------|-------------|
| id         | SERIAL       | PRIMARY KEY | Unique hospital identifier |
| name       | VARCHAR(255) | UNIQUE, NOT NULL | Hospital name (e.g., "Hospital A") |
| created_at | TIMESTAMP    | NOT NULL | Record creation timestamp |
| updated_at | TIMESTAMP    | NOT NULL | Record last update timestamp |

**Sample Data**:
- Hospital A
- Hospital B  
- Hospital C

### 2. STAFF
**Purpose**: Represents hospital staff members who can access the system

| Column        | Type         | Constraints | Description |
|---------------|--------------|-------------|-------------|
| id            | SERIAL       | PRIMARY KEY | Unique staff identifier |
| username      | VARCHAR(100) | UNIQUE, NOT NULL | Staff login username |
| password_hash | VARCHAR(255) | NOT NULL | Bcrypt hashed password |
| hospital_id   | INTEGER      | FOREIGN KEY, NOT NULL | Reference to hospital |
| created_at    | TIMESTAMP    | NOT NULL | Record creation timestamp |
| updated_at    | TIMESTAMP    | NOT NULL | Record last update timestamp |

**Relationships**:
- Many-to-One with Hospital (staff belongs to one hospital)

**Security Features**:
- Passwords stored as bcrypt hashes
- Username uniqueness across all hospitals
- Hospital-scoped access control

### 3. PATIENT
**Purpose**: Represents patients with their personal and medical information

| Column         | Type         | Constraints | Description |
|----------------|--------------|-------------|-------------|
| id             | SERIAL       | PRIMARY KEY | Unique patient identifier |
| hospital_id    | INTEGER      | FOREIGN KEY, NOT NULL | Reference to hospital |
| patient_hn     | VARCHAR(50)  | NOT NULL | Hospital Number (unique per hospital) |
| national_id    | VARCHAR(13)  | NULLABLE | Thai National ID (13 digits) |
| passport_id    | VARCHAR(20)  | NULLABLE | Passport number |
| first_name_th  | VARCHAR(100) | NULLABLE | First name in Thai |
| middle_name_th | VARCHAR(100) | NULLABLE | Middle name in Thai |
| last_name_th   | VARCHAR(100) | NULLABLE | Last name in Thai |
| first_name_en  | VARCHAR(100) | NULLABLE | First name in English |
| middle_name_en | VARCHAR(100) | NULLABLE | Middle name in English |
| last_name_en   | VARCHAR(100) | NULLABLE | Last name in English |
| date_of_birth  | DATE         | NULLABLE | Patient's birth date |
| phone_number   | VARCHAR(20)  | NULLABLE | Contact phone number |
| email          | VARCHAR(255) | NULLABLE | Email address |
| gender         | VARCHAR(1)   | NULLABLE | Gender (M/F) |
| created_at     | TIMESTAMP    | NOT NULL | Record creation timestamp |
| updated_at     | TIMESTAMP    | NOT NULL | Record last update timestamp |

**Relationships**:
- Many-to-One with Hospital (patient belongs to one hospital)

**Search Capabilities**:
- National ID (exact match)
- Passport ID (exact match)
- Names (partial match, both Thai and English)
- Date of birth (exact match)
- Phone number (exact match)
- Email (partial match)

## Relationships

### 1. Hospital → Staff (One-to-Many)
- **Cardinality**: 1:N
- **Foreign Key**: staff.hospital_id → hospital.id
- **Business Rule**: Each staff member belongs to exactly one hospital
- **Cascade**: ON DELETE RESTRICT (cannot delete hospital with staff)

### 2. Hospital → Patient (One-to-Many)
- **Cardinality**: 1:N
- **Foreign Key**: patient.hospital_id → hospital.id
- **Business Rule**: Each patient belongs to exactly one hospital
- **Cascade**: ON DELETE RESTRICT (cannot delete hospital with patients)

## Indexes

### Primary Indexes
- `hospital_pkey`: hospital.id
- `staff_pkey`: staff.id  
- `patient_pkey`: patient.id

### Unique Indexes
- `hospital_name_unique`: hospital.name
- `staff_username_unique`: staff.username

### Foreign Key Indexes
- `staff_hospital_id_idx`: staff.hospital_id
- `patient_hospital_id_idx`: patient.hospital_id

### Search Optimization Indexes
- `patient_national_id_idx`: patient.national_id
- `patient_passport_id_idx`: patient.passport_id
- `patient_phone_idx`: patient.phone_number
- `patient_email_idx`: patient.email (partial)

## Data Constraints

### Business Rules
1. **Hospital Isolation**: Staff can only access patients from their hospital
2. **Username Uniqueness**: Staff usernames must be unique across all hospitals
3. **Patient Identification**: Patients must have at least one form of ID (national_id or passport_id)
4. **Data Integrity**: All foreign key relationships must be maintained

### Validation Rules
1. **Password**: Minimum 6 characters, bcrypt hashed
2. **National ID**: 13 digits (Thai format)
3. **Phone**: Valid phone number format
4. **Email**: Valid email format
5. **Gender**: M or F only
6. **Date of Birth**: Valid date, not in future


```



