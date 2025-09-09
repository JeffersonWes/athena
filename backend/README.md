# AcadSync Backend

A comprehensive academic management system backend built with Go, designed for Flutter mobile applications. Features secure Paseto authentication, real-time notifications, and role-based access control for students, teachers, and administrators.

## 🚀 Features

### Core Authentication & Security
- **🔐 Paseto v4 Authentication**: Secure token-based authentication with short-lived access tokens (15min) and long-lived refresh tokens (7 days)
- **🔄 Token Refresh Flow**: Automatic token refresh mechanism for seamless user experience
- **👥 Role-Based Access Control**: Multi-level authorization (Student, Teacher, Admin, HoD)
- **🛡️ Rate Limiting**: Redis-based rate limiting with configurable limits per endpoint

### Real-time Communication
- **🔌 WebSocket Support**: Real-time bidirectional communication for Flutter clients
- **📡 NATS Messaging**: Pub/sub messaging system for scalable notifications
- **🔔 Live Notifications**: Instant updates for substitutions, approvals, and announcements
- **📊 Connection Monitoring**: WebSocket connection statistics and health monitoring

### File Management
- **📁 Pre-signed URL Uploads**: Direct Flutter-to-MinIO uploads without backend bottleneck
- **✅ File Validation**: Comprehensive validation (size, type, MIME type, virus scanning ready)
- **🗂️ Organized Storage**: Category-based file organization (on_duty, substitution, profile, documents)
- **🔒 Secure Access**: User-based file access control with download URL generation

### Performance & Caching
- **⚡ Redis Caching**: Smart caching for day orders, schedules, and user sessions
- **🏃 Concurrent Safety**: SELECT FOR UPDATE implementation for race condition prevention
- **📈 Performance Monitoring**: Built-in benchmarking and performance tests
- **🔄 Cache Invalidation**: Intelligent cache management with TTL and manual invalidation

### Academic Management
- **📚 Substitution Management**: Teachers can create and manage class substitutions
- **📝 On-Duty Requests**: Student requests with multi-level approval workflow (Tutor → HoD)
- **📅 Schedule Caching**: 24-hour caching for timetable and day order queries
- **🎯 Section-based Operations**: Department and section-specific functionality

### Development & Testing
- **🧪 Comprehensive Testing**: Unit tests, integration tests, concurrent tests, and benchmarks
- **🐳 Docker Integration**: Full containerization with docker-compose for development and testing
- **📊 Code Coverage**: Detailed test coverage reporting with HTML output
- **🔍 Race Condition Testing**: Specialized tests for concurrent operations

### Infrastructure
- **🗄️ PostgreSQL**: Robust database with SQLC for type-safe queries
- **📦 MinIO**: S3-compatible object storage for file management
- **🚀 Health Checks**: Comprehensive health monitoring for all services
- **📋 Logging**: Structured logging with request tracing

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

### 🔐 Authentication & Security
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login (returns access + refresh tokens)
- `POST /api/v1/auth/refresh` - Refresh access token using refresh token
- `GET /api/v1/auth/me` - Get current user profile

### 🏢 Department Management
- `POST /api/v1/departments` - Create department (Admin only)
- `GET /api/v1/departments/{id}` - Get department by ID
- `GET /api/v1/departments` - List departments with pagination (Admin only)
- `PUT /api/v1/departments/{id}` - Update department (Admin only)
- `DELETE /api/v1/departments/{id}` - Delete department (Admin only)

### 📚 Section Management
- `POST /api/v1/sections` - Create section (Admin only)
- `GET /api/v1/sections/{id}` - Get section by ID
- `GET /api/v1/sections` - List sections with pagination and filters (Admin only)
- `PUT /api/v1/sections/{id}` - Update section (Admin only)
- `DELETE /api/v1/sections/{id}` - Delete section (Admin only)

### File Management
- `POST /api/v1/files/upload-url` - Generate pre-signed upload URL
- `POST /api/v1/files/download-url` - Generate pre-signed download URL
- `GET /api/v1/files` - List user's files
- `DELETE /api/v1/files/{filename}` - Delete user's file

### Real-time Communication
- `GET /ws` - WebSocket connection endpoint (requires authentication)
- `GET /ws/stats` - WebSocket connection statistics (Admin only)

### Substitutions
- `GET /api/v1/substitutions` - List substitutions (with filters)
- `POST /api/v1/substitutions` - Create substitution (Teachers only)
- `GET /api/v1/substitutions/{id}` - Get substitution details
- `PUT /api/v1/substitutions/{id}` - Update substitution (Creator only)
- `DELETE /api/v1/substitutions/{id}` - Delete substitution (Creator only)

### On-Duty Requests
- `GET /api/v1/on-duty` - List on-duty requests
- `POST /api/v1/on-duty` - Create on-duty request (Students only)
- `GET /api/v1/on-duty/{id}` - Get on-duty request details
- `PUT /api/v1/on-duty/{id}/approve` - Approve request (Tutors/HoDs only)
- `PUT /api/v1/on-duty/{id}/reject` - Reject request (Tutors/HoDs only)

### Schedules
- `GET /api/v1/schedules` - Get schedule by day order and section (cached)

### Health & Monitoring
- `GET /health` - Basic health check
- `GET /health/detailed` - Detailed health status

## 🔐 Authentication Flow

### Paseto Token System
The backend uses Paseto v4 symmetric encryption with a dual-token system:

#### Token Types
- **Access Token**: Short-lived (15 minutes) for API access
- **Refresh Token**: Long-lived (7 days) for token renewal

#### Authentication Flow
1. **Login**: User provides credentials
2. **Token Generation**: Server returns both access and refresh tokens
3. **API Access**: Use access token in `Authorization: Bearer <token>` header
4. **Token Refresh**: When access token expires, use refresh token to get new access token
5. **Logout**: Client discards tokens (server-side logout optional)

#### Example Login Response
```json
{
  "user": {
    "id": 1,
    "email": "student@example.com",
    "role": "student"
  },
  "access_token": "v4.local.xxx...",
  "refresh_token": "v4.local.yyy...",
  "expires_at": "2024-01-01T12:15:00Z"
}
```

#### Token Refresh Example
```bash
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "v4.local.yyy..."}'
```

## 📁 File Upload System

### Pre-signed URL Architecture
Files are uploaded directly from Flutter to MinIO using pre-signed URLs, bypassing the backend for better performance.

#### Upload Flow
1. **Request Upload URL**: Flutter app requests pre-signed URL from backend
2. **File Validation**: Backend validates file type, size, and category
3. **URL Generation**: Backend generates time-limited pre-signed URL
4. **Direct Upload**: Flutter uploads directly to MinIO using the URL
5. **Completion**: File is available for download via backend

#### Supported Categories
- `profile`: User profile pictures (5MB limit)
- `on_duty`: On-duty request documents (10MB limit)
- `substitution`: Substitution-related files (10MB limit)
- `documents`: General documents (25MB limit)

#### File Validation
- **Size Limits**: Category-based size restrictions
- **MIME Types**: Whitelist of allowed file types
- **Extensions**: `.pdf`, `.jpg`, `.jpeg`, `.png`, `.doc`, `.docx`
- **Virus Scanning**: Ready for integration (placeholder implemented)

#### Example Upload Request
```bash
curl -X POST http://localhost:8080/api/v1/files/upload-url \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "filename": "document.pdf",
    "category": "documents",
    "content_type": "application/pdf"
  }'
```

## 🔌 WebSocket Integration

### Real-time Communication
WebSocket connections provide bidirectional real-time communication between Flutter clients and the backend.

#### Connection Setup
1. **Authentication**: WebSocket requires valid Paseto token
2. **Connection**: Client connects to `/ws` endpoint
3. **Subscription**: Server automatically subscribes to user-specific NATS subjects
4. **Message Handling**: Bidirectional message exchange

#### Message Types
- **Substitution Notifications**: New substitutions, updates, cancellations
- **On-duty Updates**: Approval/rejection notifications
- **Announcements**: Department or section-wide announcements
- **System Messages**: Maintenance, updates, alerts

#### Flutter WebSocket Example
```dart
final channel = WebSocketChannel.connect(
  Uri.parse('ws://localhost:8080/ws'),
  protocols: ['Bearer', accessToken],
);

// Listen for messages
channel.stream.listen((message) {
  final data = jsonDecode(message);
  handleNotification(data);
});

// Send message
channel.sink.add(jsonEncode({
  'type': 'ping',
  'timestamp': DateTime.now().toIso8601String(),
}));
```

#### NATS Integration
- **Subjects**: `user.{user_id}`, `section.{section_id}`, `department.{dept_id}`
- **Message Broadcasting**: Targeted delivery based on user roles and sections
- **Scalability**: Horizontal scaling with NATS clustering

## ⚡ Caching Strategy

### Redis Caching Implementation
Strategic caching improves performance for frequently accessed data.

#### Cache Categories
1. **Schedule Cache**: Day order schedules (24-hour TTL)
2. **User Sessions**: Authentication state (token TTL)
3. **Substitution Cache**: Recent substitutions (1-hour TTL)
4. **Rate Limiting**: Request counting and throttling

#### Cache Keys
- `schedule:{section_id}:{day_order_id}`: Timetable data
- `user_session:{user_id}`: User session data
- `substitutions:{section_id}`: Section substitutions
- `rate_limit:{ip}:{endpoint}`: Rate limiting counters

#### Cache Invalidation
- **Manual**: Explicit cache clearing on data updates
- **TTL**: Automatic expiration based on data sensitivity
- **Event-driven**: NATS-triggered cache invalidation

## 🧪 Testing Strategy

### Test Categories

#### Unit Tests
```bash
# Run all unit tests
make test

# Run with coverage
make test-coverage

# View coverage report
make coverage-html
```

#### Concurrent Tests
```bash
# Test race conditions and SELECT FOR UPDATE
make test-concurrent

# Run with race detector
go test -race ./internal/service -run TestConcurrent
```

#### Integration Tests
```bash
# Full integration test with Docker Compose
make test-integration

# Manual integration setup
docker-compose -f docker-compose.test.yml up --build
```

#### Benchmark Tests
```bash
# Performance benchmarks
make benchmark

# Memory profiling
go test -bench=. -memprofile=mem.prof ./internal/service
```

### Test Coverage
- **Unit Tests**: Service layer, handlers, utilities
- **Integration Tests**: Database operations, external services
- **Concurrent Tests**: Race conditions, deadlock prevention
- **WebSocket Tests**: Connection handling, message broadcasting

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

Run specific package tests:
```bash
go test ./internal/auth -v
go test ./internal/handlers -v
go test ./internal/service -v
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

### Step 5.1: Create Department

**POST** `{{base_url}}/api/v1/departments`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "name": "Computer Science"
}
```

Expected Response:
```json
{
  "id": 1,
  "name": "Computer Science"
}
```

### Step 5.2: Create Section

**POST** `{{base_url}}/api/v1/sections`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "department_id": 1,
  "name": "CS-A",
  "year": 2024
}
```

Expected Response:
```json
{
  "id": 1,
  "department_id": 1,
  "name": "CS-A",
  "year": 2024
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

### Step 15: File Upload Testing (MinIO)

#### Step 15.1: Generate Upload URL

**POST** `{{base_url}}/api/v1/files/upload-url`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "filename": "test-document.pdf",
  "category": "documents",
  "content_type": "application/pdf"
}
```

Expected Response:
```json
{
  "upload_url": "http://localhost:9000/acadsync-documents/documents/user_1/1234567890_test-document.pdf?X-Amz-Algorithm=...",
  "file_key": "documents/user_1/1234567890_test-document.pdf",
  "expires_at": "2024-01-15T11:00:00Z"
}
```

**Test Script** (save file_key for later):
```javascript
if (pm.response.code === 200) {
    const response = pm.response.json();
    pm.environment.set("file_key", response.file_key);
    pm.environment.set("upload_url", response.upload_url);
}
```

#### Step 15.2: Upload File to MinIO

**PUT** `{{upload_url}}`

Headers:
```
Content-Type: application/pdf
```

Body: Select "Binary" and upload a PDF file

Expected Response: 200 OK (empty body)

#### Step 15.3: Generate Download URL

**GET** `{{base_url}}/api/v1/files/download/{{file_key}}`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected Response:
```json
{
  "download_url": "http://localhost:9000/acadsync-documents/documents/user_1/1234567890_test-document.pdf?X-Amz-Algorithm=...",
  "expires_at": "2024-01-15T11:00:00Z"
}
```

#### Step 15.4: List User Files

**GET** `{{base_url}}/api/v1/files`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected Response:
```json
{
  "files": [
    {
      "key": "documents/user_1/1234567890_test-document.pdf",
      "filename": "test-document.pdf",
      "category": "documents",
      "size": 12345,
      "uploaded_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

#### Step 15.5: Delete File

**DELETE** `{{base_url}}/api/v1/files/{{file_key}}`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected Response:
```json
{
  "message": "File deleted successfully"
}
```

### Step 16: On-Duty Request Testing

#### Step 16.1: Create On-Duty Request (as Student)

First, login as a student user:

**POST** `{{base_url}}/api/v1/auth/login`

Body:
```json
{
  "email": "student@acadsync.com",
  "password": "student123"
}
```

Then create on-duty request:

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
  "document_url": "http://localhost:9000/acadsync-documents/on_duty/user_1/medical-cert.pdf",
  "reason": "Medical appointment - urgent consultation required"
}
```

Expected Response:
```json
{
  "id": 1,
  "student_id": 1,
  "tutor_id": 2,
  "hod_id": 3,
  "document_url": "http://localhost:9000/acadsync-documents/on_duty/user_1/medical-cert.pdf",
  "reason": "Medical appointment - urgent consultation required",
  "status": "pending",
  "created_at": "2024-01-15T10:30:00Z"
}
```

**Test Script**:
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("on_duty_id", response.id);
}
```

#### Step 16.2: List On-Duty Requests

**GET** `{{base_url}}/api/v1/on-duty?limit=10&offset=0`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected Response:
```json
{
  "requests": [
    {
      "id": 1,
      "student_id": 1,
      "student_name": "John Doe",
      "tutor_id": 2,
      "tutor_name": "Jane Smith",
      "hod_id": 3,
      "hod_name": "Dr. Johnson",
      "document_url": "http://localhost:9000/acadsync-documents/on_duty/user_1/medical-cert.pdf",
      "reason": "Medical appointment - urgent consultation required",
      "status": "pending",
      "created_at": "2024-01-15T10:30:00Z"
    }
  ],
  "pagination": {
    "limit": 10,
    "offset": 0,
    "total_count": 1,
    "has_more": false
  }
}
```

#### Step 16.3: Approve by Tutor (as Teacher)

Login as teacher/tutor:

**POST** `{{base_url}}/api/v1/auth/login`

Body:
```json
{
  "email": "teacher@acadsync.com",
  "password": "teacher123"
}
```

Approve the request:

**PUT** `{{base_url}}/api/v1/on-duty/{{on_duty_id}}/approve/tutor`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "comments": "Approved - valid medical reason"
}
```

Expected Response:
```json
{
  "id": 1,
  "student_id": 1,
  "tutor_id": 2,
  "hod_id": 3,
  "document_url": "http://localhost:9000/acadsync-documents/on_duty/user_1/medical-cert.pdf",
  "reason": "Medical appointment - urgent consultation required",
  "status": "tutor_approved",
  "tutor_comments": "Approved - valid medical reason",
  "tutor_approved_at": "2024-01-15T10:45:00Z",
  "created_at": "2024-01-15T10:30:00Z"
}
```

#### Step 16.4: Approve by HoD (as HoD)

Login as HoD:

**POST** `{{base_url}}/api/v1/auth/login`

Body:
```json
{
  "email": "hod@acadsync.com",
  "password": "hod123"
}
```

Final approval:

**PUT** `{{base_url}}/api/v1/on-duty/{{on_duty_id}}/approve/hod`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "comments": "Final approval granted"
}
```

Expected Response:
```json
{
  "id": 1,
  "student_id": 1,
  "tutor_id": 2,
  "hod_id": 3,
  "document_url": "http://localhost:9000/acadsync-documents/on_duty/user_1/medical-cert.pdf",
  "reason": "Medical appointment - urgent consultation required",
  "status": "hod_approved",
  "tutor_comments": "Approved - valid medical reason",
  "hod_comments": "Final approval granted",
  "tutor_approved_at": "2024-01-15T10:45:00Z",
  "hod_approved_at": "2024-01-15T11:00:00Z",
  "created_at": "2024-01-15T10:30:00Z"
}
```

#### Step 16.5: Reject Request (Alternative Flow)

To test rejection, create another request and reject it:

**PUT** `{{base_url}}/api/v1/on-duty/{{on_duty_id}}/reject`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "comments": "Insufficient documentation provided"
}
```

Expected Response:
```json
{
  "id": 1,
  "status": "rejected",
  "rejection_reason": "Insufficient documentation provided",
  "rejected_at": "2024-01-15T10:50:00Z"
}
```

### Step 17: Leave Request Testing

#### Step 17.1: Create Leave Request (as Student)

**POST** `{{base_url}}/api/v1/leave-requests`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "tutor_id": 2,
  "parent_contact": "+91-9876543210",
  "reason": "Family function - sister's wedding",
  "document_url": "http://localhost:9000/acadsync-documents/leave/user_1/invitation-card.pdf",
  "leave_date": "2024-01-20",
  "return_date": "2024-01-22"
}
```

Expected Response:
```json
{
  "id": 1,
  "student_id": 1,
  "tutor_id": 2,
  "parent_contact": "+91-9876543210",
  "reason": "Family function - sister's wedding",
  "document_url": "http://localhost:9000/acadsync-documents/leave/user_1/invitation-card.pdf",
  "leave_date": "2024-01-20",
  "return_date": "2024-01-22",
  "status": "pending",
  "created_at": "2024-01-15T10:30:00Z"
}
```

#### Step 17.2: Approve Leave Request (as Tutor)

**PUT** `{{base_url}}/api/v1/leave-requests/1/approve`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "comments": "Approved for family function"
}
```

Expected Response:
```json
{
  "id": 1,
  "student_id": 1,
  "tutor_id": 2,
  "parent_contact": "+91-9876543210",
  "reason": "Family function - sister's wedding",
  "document_url": "http://localhost:9000/acadsync-documents/leave/user_1/invitation-card.pdf",
  "leave_date": "2024-01-20",
  "return_date": "2024-01-22",
  "status": "approved",
  "tutor_comments": "Approved for family function",
  "approved_at": "2024-01-15T10:45:00Z",
  "created_at": "2024-01-15T10:30:00Z"
}
```

#### Step 17.3: List Leave Requests

**GET** `{{base_url}}/api/v1/leave-requests?limit=10&offset=0`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected Response:
```json
{
  "requests": [
    {
      "id": 1,
      "student_id": 1,
      "student_name": "John Doe",
      "tutor_id": 2,
      "tutor_name": "Jane Smith",
      "parent_contact": "+91-9876543210",
      "reason": "Family function - sister's wedding",
      "leave_date": "2024-01-20",
      "return_date": "2024-01-22",
      "status": "approved",
      "created_at": "2024-01-15T10:30:00Z"
    }
  ],
  "pagination": {
    "limit": 10,
    "offset": 0,
    "total_count": 1,
    "has_more": false
  }
}
```

### Step 18: WebSocket Testing

#### Step 18.1: Connect to WebSocket

Use a WebSocket client (like Postman WebSocket or browser console):

**WebSocket URL**: `ws://localhost:8080/ws`

**Headers**:
```
Authorization: Bearer {{auth_token}}
```

#### Step 18.2: Send Ping Message

Send message:
```json
{
  "type": "ping",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

Expected Response:
```json
{
  "type": "pong",
  "timestamp": "2024-01-15T10:30:01Z"
}
```

#### Step 18.3: Test Real-time Notifications

1. Keep WebSocket connection open
2. Create a substitution or on-duty request from another session
3. You should receive real-time notifications:

```json
{
  "type": "substitution_created",
  "data": {
    "id": 1,
    "section_id": 1,
    "day_order_id": 1,
    "period_id": 1,
    "substitute_teacher": "Dr. Smith",
    "reason": "Medical leave"
  },
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### Step 19: Error Scenarios Testing

#### Step 19.1: Daily Limit Testing (On-Duty)

Try creating multiple on-duty requests in the same day:

**POST** `{{base_url}}/api/v1/on-duty` (repeat multiple times)

After the first request, subsequent requests should return:
```json
{
  "error": "Daily limit exceeded: You can only submit one on-duty request per day",
  "code": "DAILY_LIMIT_EXCEEDED"
}
```

#### Step 19.2: File Size Limit Testing

Try uploading a file larger than the category limit:

**POST** `{{base_url}}/api/v1/files/upload-url`

Body with large file:
```json
{
  "filename": "large-file.pdf",
  "category": "profile",
  "content_type": "application/pdf",
  "size": 10485760
}
```

Expected Response (profile limit is 5MB):
```json
{
  "error": "File size exceeds limit for category 'profile': maximum 5MB allowed",
  "code": "FILE_SIZE_EXCEEDED"
}
```

#### Step 19.3: Invalid File Type Testing

**POST** `{{base_url}}/api/v1/files/upload-url`

Body with invalid file type:
```json
{
  "filename": "script.exe",
  "category": "documents",
  "content_type": "application/x-executable"
}
```

Expected Response:
```json
{
  "error": "File type not allowed: .exe files are not permitted",
  "code": "INVALID_FILE_TYPE"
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

```
{{ ... }}
### Step 14: Rate Limiting Test

Make multiple rapid requests to test rate limiting:

**GET** `{{base_url}}/api/v1/me` (repeat quickly)

After exceeding the limit, you should receive:
```json
{
  "error": "Rate limit exceeded"
}
```

### Step 15: File Upload Testing (MinIO)

#### Step 15.1: Generate Upload URL

**POST** `{{base_url}}/api/v1/files/upload-url`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "filename": "test-document.pdf",
  "category": "documents",
  "content_type": "application/pdf"
}
```

Expected Response:
```json
{
  "upload_url": "http://localhost:9000/acadsync-documents/documents/user_1/1234567890_test-document.pdf?X-Amz-Algorithm=...",
  "file_key": "documents/user_1/1234567890_test-document.pdf",
  "expires_at": "2024-01-15T11:00:00Z"
}
```

**Test Script** (save file_key for later):
```javascript
if (pm.response.code === 200) {
    const response = pm.response.json();
    pm.environment.set("file_key", response.file_key);
    pm.environment.set("upload_url", response.upload_url);
}
```

#### Step 15.2: Upload File to MinIO

**PUT** `{{upload_url}}`

Headers:
```
Content-Type: application/pdf
```

Body: Select "Binary" and upload a PDF file

Expected Response: 200 OK (empty body)

#### Step 15.3: Generate Download URL

**GET** `{{base_url}}/api/v1/files/download/{{file_key}}`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected Response:
```json
{
  "download_url": "http://localhost:9000/acadsync-documents/documents/user_1/1234567890_test-document.pdf?X-Amz-Algorithm=...",
  "expires_at": "2024-01-15T11:00:00Z"
}
```

#### Step 15.4: List User Files

**GET** `{{base_url}}/api/v1/files`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected Response:
```json
{
  "files": [
    {
      "key": "documents/user_1/1234567890_test-document.pdf",
      "filename": "test-document.pdf",
      "category": "documents",
      "size": 12345,
      "uploaded_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

#### Step 15.5: Delete File

**DELETE** `{{base_url}}/api/v1/files/{{file_key}}`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected Response:
```json
{
  "message": "File deleted successfully"
}
```

### Step 16: On-Duty Request Testing

#### Step 16.1: Create On-Duty Request (as Student)

First, login as a student user:

**POST** `{{base_url}}/api/v1/auth/login`

Body:
```json
{
  "email": "student@acadsync.com",
  "password": "student123"
}
```

Then create on-duty request:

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
  "document_url": "http://localhost:9000/acadsync-documents/on_duty/user_1/medical-cert.pdf",
  "reason": "Medical appointment - urgent consultation required"
}
```

Expected Response:
```json
{
  "id": 1,
  "student_id": 1,
  "tutor_id": 2,
  "hod_id": 3,
  "document_url": "http://localhost:9000/acadsync-documents/on_duty/user_1/medical-cert.pdf",
  "reason": "Medical appointment - urgent consultation required",
  "status": "pending",
  "created_at": "2024-01-15T10:30:00Z"
}
```

**Test Script**:
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("on_duty_id", response.id);
}
```

#### Step 16.2: List On-Duty Requests

**GET** `{{base_url}}/api/v1/on-duty?limit=10&offset=0`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected Response:
```json
{
  "requests": [
    {
      "id": 1,
      "student_id": 1,
      "student_name": "John Doe",
      "tutor_id": 2,
      "tutor_name": "Jane Smith",
      "hod_id": 3,
      "hod_name": "Dr. Johnson",
      "document_url": "http://localhost:9000/acadsync-documents/on_duty/user_1/medical-cert.pdf",
      "reason": "Medical appointment - urgent consultation required",
      "status": "pending",
      "created_at": "2024-01-15T10:30:00Z"
    }
  ],
  "pagination": {
    "limit": 10,
    "offset": 0,
    "total_count": 1,
    "has_more": false
  }
}
```

#### Step 16.3: Approve by Tutor (as Teacher)

Login as teacher/tutor:

**POST** `{{base_url}}/api/v1/auth/login`

Body:
```json
{
  "email": "teacher@acadsync.com",
  "password": "teacher123"
}
```

Approve the request:

**PUT** `{{base_url}}/api/v1/on-duty/{{on_duty_id}}/approve/tutor`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "comments": "Approved - valid medical reason"
}
```

Expected Response:
```json
{
  "id": 1,
  "student_id": 1,
  "tutor_id": 2,
  "hod_id": 3,
  "document_url": "http://localhost:9000/acadsync-documents/on_duty/user_1/medical-cert.pdf",
  "reason": "Medical appointment - urgent consultation required",
  "status": "tutor_approved",
  "tutor_comments": "Approved - valid medical reason",
  "tutor_approved_at": "2024-01-15T10:45:00Z",
  "created_at": "2024-01-15T10:30:00Z"
}
```

#### Step 16.4: Approve by HoD (as HoD)

Login as HoD:

**POST** `{{base_url}}/api/v1/auth/login`

Body:
```json
{
  "email": "hod@acadsync.com",
  "password": "hod123"
}
```

Final approval:

**PUT** `{{base_url}}/api/v1/on-duty/{{on_duty_id}}/approve/hod`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "comments": "Final approval granted"
}
```

Expected Response:
```json
{
  "id": 1,
  "student_id": 1,
  "tutor_id": 2,
  "hod_id": 3,
  "document_url": "http://localhost:9000/acadsync-documents/on_duty/user_1/medical-cert.pdf",
  "reason": "Medical appointment - urgent consultation required",
  "status": "hod_approved",
  "tutor_comments": "Approved - valid medical reason",
  "hod_comments": "Final approval granted",
  "tutor_approved_at": "2024-01-15T10:45:00Z",
  "hod_approved_at": "2024-01-15T11:00:00Z",
  "created_at": "2024-01-15T10:30:00Z"
}
```

#### Step 16.5: Reject Request (Alternative Flow)

To test rejection, create another request and reject it:

**PUT** `{{base_url}}/api/v1/on-duty/{{on_duty_id}}/reject`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "comments": "Insufficient documentation provided"
}
```

Expected Response:
```json
{
  "id": 1,
  "status": "rejected",
  "rejection_reason": "Insufficient documentation provided",
  "rejected_at": "2024-01-15T10:50:00Z"
}
```

### Step 17: Leave Request Testing

#### Step 17.1: Create Leave Request (as Student)

**POST** `{{base_url}}/api/v1/leave-requests`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "tutor_id": 2,
  "parent_contact": "+91-9876543210",
  "reason": "Family function - sister's wedding",
  "document_url": "http://localhost:9000/acadsync-documents/leave/user_1/invitation-card.pdf",
  "leave_date": "2024-01-20",
  "return_date": "2024-01-22"
}
```

Expected Response:
```json
{
  "id": 1,
  "student_id": 1,
  "tutor_id": 2,
  "parent_contact": "+91-9876543210",
  "reason": "Family function - sister's wedding",
  "document_url": "http://localhost:9000/acadsync-documents/leave/user_1/invitation-card.pdf",
  "leave_date": "2024-01-20",
  "return_date": "2024-01-22",
  "status": "pending",
  "created_at": "2024-01-15T10:30:00Z"
}
```

#### Step 17.2: Approve Leave Request (as Tutor)

**PUT** `{{base_url}}/api/v1/leave-requests/1/approve`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body (JSON):
```json
{
  "comments": "Approved for family function"
}
```

Expected Response:
```json
{
  "id": 1,
  "student_id": 1,
  "tutor_id": 2,
  "parent_contact": "+91-9876543210",
  "reason": "Family function - sister's wedding",
  "document_url": "http://localhost:9000/acadsync-documents/leave/user_1/invitation-card.pdf",
  "leave_date": "2024-01-20",
  "return_date": "2024-01-22",
  "status": "approved",
  "tutor_comments": "Approved for family function",
  "approved_at": "2024-01-15T10:45:00Z",
  "created_at": "2024-01-15T10:30:00Z"
}
```

#### Step 17.3: List Leave Requests

**GET** `{{base_url}}/api/v1/leave-requests?limit=10&offset=0`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected Response:
```json
{
  "requests": [
    {
      "id": 1,
      "student_id": 1,
      "student_name": "John Doe",
      "tutor_id": 2,
      "tutor_name": "Jane Smith",
      "parent_contact": "+91-9876543210",
      "reason": "Family function - sister's wedding",
      "leave_date": "2024-01-20",
      "return_date": "2024-01-22",
      "status": "approved",
      "created_at": "2024-01-15T10:30:00Z"
    }
  ],
  "pagination": {
    "limit": 10,
    "offset": 0,
    "total_count": 1,
    "has_more": false
  }
}
```

### Step 18: WebSocket Testing

#### Step 18.1: Connect to WebSocket

Use a WebSocket client (like Postman WebSocket or browser console):

**WebSocket URL**: `ws://localhost:8080/ws`

**Headers**:
```
Authorization: Bearer {{auth_token}}
```

#### Step 18.2: Send Ping Message

Send message:
```json
{
  "type": "ping",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

Expected Response:
```json
{
  "type": "pong",
  "timestamp": "2024-01-15T10:30:01Z"
}
```

#### Step 18.3: Test Real-time Notifications

1. Keep WebSocket connection open
2. Create a substitution or on-duty request from another session
3. You should receive real-time notifications:

```json
{
  "type": "substitution_created",
  "data": {
    "id": 1,
    "section_id": 1,
    "day_order_id": 1,
    "period_id": 1,
    "substitute_teacher": "Dr. Smith",
    "reason": "Medical leave"
  },
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### Step 19: Error Scenarios Testing

#### Step 19.1: Daily Limit Testing (On-Duty)

Try creating multiple on-duty requests in the same day:

**POST** `{{base_url}}/api/v1/on-duty` (repeat multiple times)

After the first request, subsequent requests should return:
```json
{
  "error": "Daily limit exceeded: You can only submit one on-duty request per day",
  "code": "DAILY_LIMIT_EXCEEDED"
}
```

#### Step 19.2: File Size Limit Testing

Try uploading a file larger than the category limit:

**POST** `{{base_url}}/api/v1/files/upload-url`

Body with large file:
```json
{
  "filename": "large-file.pdf",
  "category": "profile",
  "content_type": "application/pdf",
  "size": 10485760
}
```

Expected Response (profile limit is 5MB):
```json
{
  "error": "File size exceeds limit for category 'profile': maximum 5MB allowed",
  "code": "FILE_SIZE_EXCEEDED"
}
```

#### Step 19.3: Invalid File Type Testing

**POST** `{{base_url}}/api/v1/files/upload-url`

Body with invalid file type:
```json
{
  "filename": "script.exe",
  "category": "documents",
  "content_type": "application/x-executable"
}
```

Expected Response:
```json
{
  "error": "File type not allowed: .exe files are not permitted",
  "code": "INVALID_FILE_TYPE"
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

```
{{ ... }}
