# AcadSync Backend

A comprehensive academic management system backend built with Go, designed for Flutter mobile applications. Features secure Paseto authentication, real-time notifications, and role-based access control for students, teachers, and administrators.

## 🚀 Features

- **🔐 Paseto Authentication**: Secure token-based authentication with Platform-Agnostic Security Tokens
- **👥 User Management**: Role-based access control (students, teachers, admins) with department/section assignments
- **📅 Timetable Management**: 5 day orders with 8 periods each, predefined teacher allocations
- **🔄 Teacher Substitution**: Real-time substitution updates with NATS notifications
- **📝 On Duty Applications**: Student applications with tutor → HoD approval flow and daily limits
- **🏖️ Leave Applications**: Student leave requests with tutor approval
- **⚡ Real-time Notifications**: NATS-powered event system for instant updates
- **🛡️ Rate Limiting**: Redis-based rate limiting for API protection
- **📁 File Storage**: MinIO integration for document uploads
- **☁️ Cloud Ready**: Prepared for Google Cloud Platform deployment

## 🏗️ Architecture

- **🗄️ Database**: PostgreSQL with sqlc for type-safe queries
- **🌐 API**: RESTful API using Chi router with standard net/http handlers
- **🔐 Authentication**: Paseto v4 tokens with symmetric encryption
- **📨 Messaging**: NATS for real-time notifications and event streaming
- **💾 Caching**: Redis for rate limiting and session management
- **📦 Storage**: MinIO for scalable file storage
- **🧪 Testing**: Comprehensive unit tests with mocks and integration tests

## Project Structure

```
backend/
├── cmd/server/           # Application entrypoint
├── db/
│   ├── migration/        # Database migrations
│   ├── query/           # SQL queries for sqlc
│   └── sqlc/            # Generated Go code from sqlc
├── internal/
│   ├── handlers/        # HTTP handlers
│   ├── repository/      # Database repository layer
│   └── service/         # Business logic layer
├── go.mod
├── sqlc.yaml           # sqlc configuration
└── Makefile            # Database and migration commands
```

## Getting Started

### Prerequisites

- Go 1.21+
- PostgreSQL 17
- Docker (for PostgreSQL)
- sqlc
- golang-migrate

### Setup

1. **Start PostgreSQL**:
   ```bash
   make postgres
   make createdb
   ```

2. **Run migrations**:
   ```bash
   make migrateup
   ```

3. **Generate sqlc code** (if needed):
   ```bash
   sqlc generate
   ```

4. **Install dependencies**:
   ```bash
   go mod tidy
   ```

5. **Run the server**:
   ```bash
   go run cmd/server/main.go
   ```

### Environment Variables

Create a `.env` file in the backend directory with the following variables:

```env
# Database Configuration
DATABASE_URL=postgresql://root:secret@localhost:5432/acadsync?sslmode=disable

# Redis Configuration
REDIS_URL=redis://localhost:6379

# NATS Configuration
NATS_URL=nats://localhost:4222

# MinIO Configuration
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_USE_SSL=false

# Authentication Configuration
JWT_SECRET=your-super-secret-jwt-key-change-in-production
JWT_EXPIRATION=24h

# Rate Limiting Configuration
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=1h

# Server Configuration
PORT=8080
```

## 🔗 API Endpoints

### 🔐 Authentication (Public)
- `POST /api/v1/auth/login` - User login with Paseto token
- `POST /api/v1/auth/register` - User registration
- `GET /health` - Health check endpoint

### 👤 User Profile (Protected)
- `GET /api/v1/me` - Get current user profile

### 👥 User Management (Admin Only)
- `POST /api/v1/users` - Create user
- `GET /api/v1/users/{id}` - Get user by ID
- `GET /api/v1/users` - List users (with pagination)
- `PUT /api/v1/users/{id}` - Update user
- `DELETE /api/v1/users/{id}` - Delete user

### 🔄 Substitutions (Teacher/Admin)
- `POST /api/v1/substitutions` - Create substitution
- `GET /api/v1/substitutions/active/{section_id}/{day_order_id}` - Get active substitutions

### 📝 On-Duty Requests (All Users)
- `POST /api/v1/on-duty` - Create on-duty request (Students)
- `PUT /api/v1/on-duty/{id}/approve/tutor` - Tutor approval (Teachers)
- `PUT /api/v1/on-duty/{id}/approve/hod` - HoD approval (Teachers)
- `PUT /api/v1/on-duty/{id}/reject` - Reject request (Teachers)

## Database Schema

### Key Tables
- `users`: Students, teachers, admins with role-based access
- `departments`: Academic departments
- `sections`: Class sections within departments/years
- `subjects`: Course subjects
- `periods`: Timetable periods with teacher assignments
- `substitutions`: Teacher substitution records
- `on_duty_requests`: Student on-duty applications
- `leave_requests`: Student leave applications

### Business Rules
- Students can submit max 1 on-duty request per day
- On-duty approval flow: Student → Tutor → HoD
- Leave approval: Student → Tutor
- Substitutions use SELECT FOR UPDATE to prevent race conditions
- Real-time notifications via NATS for substitution updates

## Testing

Run unit tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test -cover ./...
```

## Key Features Implemented

### CRUD Operations
- Complete CRUD for all entities with pagination
- Type-safe database queries using sqlc
- Proper error handling and validation

### Advanced Queries
- `GetScheduleByDayOrder`: Retrieve timetable for specific section/day
- `GetActiveSubstitutionsBySectionAndDay`: Real-time substitution info
- `CheckDailyOnDutyLimit`: Enforce 1 request per student per day

### Transaction Safety
- SELECT FOR UPDATE for concurrent substitution updates
- Atomic operations with proper rollback handling
- NATS event publishing after successful transactions

### Real-time Features
- NATS integration for substitution notifications
- Event-driven architecture for real-time updates
- Structured event payloads with timestamps

## Development

### Adding New Entities
1. Add SQL schema to migration files
2. Create SQL queries in `db/query/`
3. Run `sqlc generate`
4. Implement service layer logic
5. Add HTTP handlers
6. Write unit tests

### Database Changes
1. Create new migration: `migrate create -ext sql -dir db/migration -seq migration_name`
2. Write up and down migrations
3. Run `make migrateup`

## 📮 Postman Testing Guide

### Step 1: Setup Postman Environment

Create a new environment in Postman with the following variables:
- `base_url`: `http://localhost:8080`
- `auth_token`: (will be set automatically after login)

### Step 2: Health Check

**GET** `{{base_url}}/health`

Expected Response:
```json
{
  "status": "ok",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### Step 3: User Registration

**POST** `{{base_url}}/api/v1/auth/register`

Headers:
```
Content-Type: application/json
```

Body (JSON):
```json
{
  "email": "admin@acadsync.com",
  "password": "admin123",
  "full_name": "Admin User",
  "role": "admin",
  "department_id": 1,
  "section_id": null,
  "year": null
}
```

Expected Response:
```json
{
  "token": "v4.local.xxx...",
  "user": {
    "id": 1,
    "email": "admin@acadsync.com",
    "full_name": "Admin User",
    "role": "admin",
    "department_id": 1,
    "section_id": null,
    "year": null
  }
}
```

**Test Script** (add to Tests tab):
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("auth_token", response.token);
}
```

### Step 4: User Login

**POST** `{{base_url}}/api/v1/auth/login`

Headers:
```
Content-Type: application/json
```

Body (JSON):
```json
{
  "email": "admin@acadsync.com",
  "password": "admin123"
}
```

**Test Script**:
```javascript
if (pm.response.code === 200) {
    const response = pm.response.json();
    pm.environment.set("auth_token", response.token);
}
```

### Step 5: Get Current User Profile

**GET** `{{base_url}}/api/v1/me`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected Response:
```json
{
  "id": 1,
  "email": "admin@acadsync.com",
  "full_name": "Admin User",
  "role": "admin",
  "department_id": 1,
  "section_id": null,
  "year": null
}
```

### Step 6: Create a Student User

**POST** `{{base_url}}/api/v1/users`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "email": "student@acadsync.com",
  "password": "student123",
  "full_name": "John Doe",
  "role": "student",
  "department_id": 1,
  "section_id": 1,
  "year": 2024
}
```

### Step 7: Create a Teacher User

**POST** `{{base_url}}/api/v1/users`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "email": "teacher@acadsync.com",
  "password": "teacher123",
  "full_name": "Jane Smith",
  "role": "teacher",
  "department_id": 1,
  "section_id": null,
  "year": null
}
```

### Step 8: List All Users

**GET** `{{base_url}}/api/v1/users`

Headers:
```
Authorization: Bearer {{auth_token}}
```

### Step 9: Create Substitution (Login as Teacher First)

First, login as teacher to get teacher token:

**POST** `{{base_url}}/api/v1/auth/login`

Body:
```json
{
  "email": "teacher@acadsync.com",
  "password": "teacher123"
}
```

Then create substitution:

**POST** `{{base_url}}/api/v1/substitutions`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "section_id": 1,
  "day_order_id": 1,
  "period_id": 1,
  "original_teacher_id": 2,
  "substitute_teacher_id": 3,
  "reason": "Medical leave",
  "date": "2024-01-15"
}
```

### Step 10: Get Active Substitutions

**GET** `{{base_url}}/api/v1/substitutions/active/1/1`

Headers:
```
Authorization: Bearer {{auth_token}}
```

### Step 11: Create On-Duty Request (Login as Student First)

Login as student:

**POST** `{{base_url}}/api/v1/auth/login`

Body:
```json
{
  "email": "student@acadsync.com",
  "password": "student123"
}
```

Create on-duty request:

**POST** `{{base_url}}/api/v1/on-duty`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "tutor_id": 2,
  "hod_id": 3,
  "document_url": "https://example.com/medical-certificate.pdf",
  "reason": "Medical appointment"
}
```

### Step 12: Approve On-Duty Request (Login as Teacher)

**PUT** `{{base_url}}/api/v1/on-duty/1/approve/tutor`

Headers:
```
Authorization: Bearer {{auth_token}}
```

### Step 13: Error Testing

Test various error scenarios:

1. **Unauthorized Access** (without token):
   **GET** `{{base_url}}/api/v1/me`
   Expected: 401 Unauthorized

2. **Invalid Credentials**:
   **POST** `{{base_url}}/api/v1/auth/login`
   Body: `{"email": "wrong@email.com", "password": "wrong"}`
   Expected: 401 Unauthorized

3. **Insufficient Permissions** (student trying to create user):
   Login as student, then:
   **POST** `{{base_url}}/api/v1/users`
   Expected: 403 Forbidden

### Step 14: Rate Limiting Test

Make multiple rapid requests to test rate limiting:

**GET** `{{base_url}}/api/v1/me` (repeat quickly)

After exceeding the limit, you should receive:
```json
{
  "error": "Rate limit exceeded"
}
```

## 🧪 Testing

Run unit tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test -cover ./...
```

Run specific package tests:
```bash
go test ./internal/auth -v
go test ./internal/handlers -v
go test ./internal/service -v
```

## 🚀 Production Deployment

### Google Cloud Platform Setup

1. **Create GCP Project**:
   ```bash
   gcloud projects create acadsync-backend
   gcloud config set project acadsync-backend
   ```

2. **Enable Required APIs**:
   ```bash
   gcloud services enable cloudsql-admin.googleapis.com
   gcloud services enable redis.googleapis.com
   gcloud services enable run.googleapis.com
   ```

3. **Create Cloud SQL Instance**:
   ```bash
   gcloud sql instances create acadsync-db \
     --database-version=POSTGRES_15 \
     --tier=db-f1-micro \
     --region=us-central1
   ```

4. **Create Database**:
   ```bash
   gcloud sql databases create acadsync --instance=acadsync-db
   ```

5. **Deploy to Cloud Run**:
   ```bash
   gcloud run deploy acadsync-backend \
     --source . \
     --platform managed \
     --region us-central1 \
     --allow-unauthenticated
   ```

### Environment Variables for Production

Set these in your Cloud Run service:
```env
DATABASE_URL=postgresql://username:password@/acadsync?host=/cloudsql/project:region:instance
JWT_SECRET=your-production-secret-key-256-bits
REDIS_URL=redis://your-redis-instance:6379
NATS_URL=nats://your-nats-cluster:4222
```

### Security Considerations

- ✅ **Paseto Authentication**: Implemented with secure v4 tokens
- ✅ **Password Hashing**: bcrypt with proper salt rounds
- ✅ **Rate Limiting**: Redis-based protection against abuse
- ✅ **CORS Configuration**: Proper cross-origin request handling
- ✅ **Input Validation**: Comprehensive request validation
- ✅ **SQL Injection Protection**: sqlc generates safe queries
- ✅ **Role-based Access Control**: Middleware-enforced permissions
- 🔄 **HTTPS Only**: Configure in production load balancer
- 🔄 **Database Encryption**: Enable in Cloud SQL
- 🔄 **Secrets Management**: Use Google Secret Manager
