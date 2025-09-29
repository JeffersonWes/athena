# 🎓 AcadSync Backend

**A comprehensive academic management system backend built with Go, designed for Flutter mobile applications.**

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-14+-blue.svg)](https://postgresql.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

## 🌟 Overview

AcadSync is a production-ready backend system that powers academic management for educational institutions. Built with modern Go practices, it provides secure APIs for managing students, teachers, departments, subjects, timetables, and real-time communication.

## ✨ Key Features

### 🔐 Authentication & Security
- **🛡️ Paseto v4 Authentication**: Secure token-based authentication with 15-minute access tokens (JWT removed)
- **🔄 Refresh Token System**: 7-day refresh tokens for seamless user experience
- **🚪 Server-side Logout**: `/api/v1/auth/logout` revokes refresh tokens to prevent reuse on logout
- **🔑 Password Reset**: Secure forgot password flow with time-limited tokens (1-hour expiry)
- **👥 Role-Based Access Control**: Admin, Teacher, and Student roles with granular permissions
- **🛡️ Rate Limiting**: Redis-based rate limiting with configurable limits per endpoint
- **🔒 Password Strength Validation**: Enforced 12+ character passwords with complexity requirements (uppercase, lowercase, digits, symbols)
- **🗑️ Soft Delete Protection**: All entities use soft deletes to prevent accidental data loss

### Academic Management
- **🏢 Department Management**: Create and manage academic departments
- **📚 Section Management**: Organize students into sections with year-based grouping
- **📖 Subject Management**: Complete CRUD operations for academic subjects
- **📅 Timetable System**: Day orders and period management for flexible scheduling
- **📝 Substitution Management**: Teachers can create and manage class substitutions
- **📝 On-Duty Requests**: Student requests with multi-level approval workflow (Tutor → HoD)
- **📅 Schedule Caching**: 24-hour caching for timetable and day order queries
- **🎯 Section-based Operations**: Department and section-specific functionality

### Real-time Communication
- **🔌 WebSocket Support**: Real-time bidirectional communication for Flutter clients
- **📡 NATS Messaging**: Pub/sub messaging system for scalable notifications
- **🔔 Live Notifications**: Instant updates for substitutions, approvals, and announcements
- **📊 Connection Monitoring**: WebSocket connection statistics and health monitoring

### File Management
- **📁 Pre-signed URL Uploads**: Direct Flutter-to-Google Cloud Storage uploads without backend bottleneck
- **🔒 Secure File Handling**: Category-based size limits and type validation
- **☁️ Cloud Storage Ready**: Google Cloud Storage integration with GCP compatibility
- **🦠 Virus Scanning**: Ready for integration with security scanning services

### Production Features
- **🚀 Cloud-Ready Deployment**: Docker containers with GCP Cloud Run support
- **📊 Comprehensive Monitoring**: Structured logging, health checks, and metrics
- **🧪 Extensive Testing**: Unit, integration, and concurrent testing suites
- **📖 Complete Documentation**: API docs, setup guides, and testing instructions

## 🚀 Quick Start

### Prerequisites
- Go 1.21+
- PostgreSQL 14+
- Redis 6+
- Google Cloud Storage (for file storage)
- NATS (for real-time messaging)

### 1. Clone & Setup
```bash
git clone <repository-url>
cd athena/backend
cp .env.example .env
# Edit .env with your configuration
```

### 2. Start Dependencies
```bash
docker-compose up -d postgres redis minio nats
```

### 3. Run Migrations
```bash
make migrate-up
```

### 4. Start Server
```bash
make run
```

The server will start on `http://localhost:8080`

## 📚 Documentation

### 📖 Core Documentation
- **[🔗 API Endpoints](docs/API_ENDPOINTS.md)** - Complete API reference with examples
- **[📱 Flutter API Reference](docs/FLUTTER_API_REFERENCE.md)** - Complete Flutter integration guide with request/response examples
- **[🔧 Flutter Troubleshooting](docs/FLUTTER_TROUBLESHOOTING.md)** - Common issues and solutions for Flutter integration
- **[🧪 Testing Guide](docs/TESTING_GUIDE.md)** - Step-by-step testing instructions (23 comprehensive steps)
- **[⚙️ Setup & Configuration](docs/SETUP_CONFIGURATION.md)** - Development and production setup
- **[🔒 Security Features](docs/SECURITY_FEATURES.md)** - Password strength validation, soft deletes, and security measures

### 🧪 API Testing Instructions

Follow our comprehensive **23-step testing guide** to verify all functionality:

1. **Steps 1-4**: Health check, user registration, authentication, profile management
2. **Steps 5-8**: Department, section, day order, and **subject creation** (NEW)
3. **Steps 9-11**: User management (student, teacher, admin operations)
4. **Steps 12-13**: Token refresh, logout, and expiry testing
5. **Steps 14-16**: Substitution management and file upload system
6. **Steps 17-19**: On-duty request workflow (create, list, approve)
7. **Step 20**: WebSocket real-time communication testing
8. **Steps 21-23**: Rate limiting, error scenarios, and token lifecycle

**📋 Complete Testing Checklist:**
- ✅ Authentication & Authorization
- ✅ User Management (Admin, Teacher, Student)
- ✅ Department & Section Management
- ✅ **Subject Management** (Complete CRUD operations with UUID support)
- ✅ Day Order Management
- ✅ Period Management
- ✅ Substitution Workflow
- ✅ On-Duty Request Workflow
- ✅ File Upload/Download System
- ✅ WebSocket Real-time Communication
- ✅ Rate Limiting
- ✅ Error Handling
- ✅ Token Lifecycle Management
- ✅ **Password Strength Validation** (12+ chars with complexity)
- ✅ **Soft Delete Protection** (Prevents accidental data loss)

**👉 [Start Testing Now](docs/TESTING_GUIDE.md)**

### 📱 Flutter Integration

**Complete Flutter API Reference**: All endpoints documented with request/response examples, parameter details, and error handling for seamless mobile app integration.

**👉 [Flutter API Guide](docs/FLUTTER_API_REFERENCE.md)**

**Key Features for Flutter**:
- 🔐 **Secure Authentication**: Paseto token management with auto-refresh
- 📱 **Mobile-Optimized**: JSON responses designed for Flutter models
- 🔌 **Real-time Updates**: WebSocket integration for live notifications
- 📁 **Direct File Uploads**: Pre-signed URLs for cloud storage
- 🛡️ **Error Handling**: Comprehensive error codes and messages
- 🔒 **Security**: Password validation, soft deletes, rate limiting

## 🏗️ Architecture

### Technology Stack
- **Backend**: Go 1.21+ with Chi router
- **Database**: PostgreSQL with sqlc for type-safe queries
- **Cache**: Redis for rate limiting and session management
- **Storage**: Google Cloud Storage for file uploads
- **Messaging**: NATS for real-time notifications
- **Authentication**: Paseto v4 tokens with role-based access control (JWT support removed)

### Project Structure
```
backend/
├── cmd/server/          # Application entry point
├── internal/
│   ├── auth/           # Authentication & authorization
│   ├── handlers/       # HTTP request handlers
│   ├── middleware/     # Custom middleware
│   ├── service/        # Business logic layer
│   └── repository/     # Data access layer
├── db/
│   ├── migration/      # Database migrations
│   ├── query/          # SQL queries
│   └── sqlc/           # Generated type-safe code
├── docs/               # Documentation
└── docker-compose.yml  # Development environment
```

## 🔌 API Highlights

### New Subjects API
Complete CRUD operations for academic subjects:
```bash
# Create subject
POST /api/v1/subjects
{
  "code": "CS101",
  "name": "Introduction to Computer Science",
  "department_id": 1,
  "year": 1
}

# Get by code
GET /api/v1/subjects/code/CS101

# List by department
GET /api/v1/subjects/department/1

# List by year
GET /api/v1/subjects/year/1
```

### Real-time WebSocket
```javascript
const ws = new WebSocket('ws://localhost:8080/ws', ['Bearer', token]);
ws.onmessage = (event) => {
  const notification = JSON.parse(event.data);
  // Handle real-time updates
};
```

### File Upload Flow
```bash
# 1. Request upload URL
POST /api/v1/files/upload-url
# 2. Upload directly to Google Cloud Storage
PUT <pre-signed-url>
# 3. File ready for download
GET /api/v1/files/download/<file-key>
```

### Logout Endpoint
```bash
# Revoke refresh token and invalidate session
POST /api/v1/auth/logout
Content-Type: application/json

{
  "refresh_token": "<refresh-token-from-login>"
}

# Response
{
  "message": "Logout successful"
}
```

## 🚀 Deployment

### Development
```bash
make run
```

### Production (GCP Cloud Run)
```bash
docker build -t gcr.io/PROJECT_ID/acadsync-backend .
docker push gcr.io/PROJECT_ID/acadsync-backend
gcloud run deploy acadsync-backend --image gcr.io/PROJECT_ID/acadsync-backend
```

**👉 [Full Deployment Guide](docs/SETUP_CONFIGURATION.md#production-deployment)**

## 🧪 Testing

### Run All Tests
```bash
make test
make test-coverage
```

### API Testing with Postman
Follow our **comprehensive 23-step testing guide**:
**👉 [Complete Testing Instructions](docs/TESTING_GUIDE.md)**

## 📊 Monitoring

- **Health Checks**: `/health` and `/health/detailed`
- **Metrics**: Request latency, error rates, active connections
- **Logging**: Structured JSON logging with request tracing
- **WebSocket Stats**: Real-time connection monitoring

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

- **Documentation**: Check our [comprehensive docs](docs/)
- **Issues**: Report bugs via GitHub Issues
- **Testing**: Follow our [step-by-step testing guide](docs/TESTING_GUIDE.md)

---

**Built with ❤️ for educational institutions**
