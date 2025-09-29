# ⚙️ Setup & Configuration

## 🚀 Quick Start

### Prerequisites
- Go 1.21+
- PostgreSQL 14+
- Redis 6+
- Google Cloud Storage (for file storage)
- NATS (for real-time messaging)

### Environment Setup

Create a `.env` file in the project root:

```bash
# Database Configuration
DATABASE_URL=postgres://username:password@localhost:5432/acadsync?sslmode=disable

# Authentication & Security
JWT_SECRET=your-super-secret-jwt-key-here-make-it-long-and-random
PASETO_ACCESS_TOKEN_EXPIRATION=15m
PASETO_REFRESH_TOKEN_EXPIRATION=168h

# External Services
REDIS_URL=redis://localhost:6379
NATS_URL=nats://localhost:4222

# Google Cloud Storage Configuration
GCS_BUCKET=acadsync-documents
GCS_PROJECT_ID=your-gcp-project-id
GCS_CREDENTIALS_PATH=/path/to/your/service-account-key.json
GCS_SIGNED_URL_EXPIRATION=15m

# Rate Limiting
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=1h

# Server Configuration
PORT=8080
```

## 🐳 Docker Setup

### Using Docker Compose

1. **Start all services**:
```bash
docker-compose up -d
```

2. **Run database migrations**:
```bash
make migrate-up
```

3. **Start the backend**:
```bash
make run
```

### Individual Service Setup

#### PostgreSQL
```bash
docker run --name acadsync-postgres \
  -e POSTGRES_DB=acadsync \
  -e POSTGRES_USER=acadsync \
  -e POSTGRES_PASSWORD=password \
  -p 5432:5432 \
  -d postgres:14
```

#### Redis
```bash
docker run --name acadsync-redis \
  -p 6379:6379 \
  -d redis:6-alpine
```

#### NATS
```bash
docker run --name acadsync-nats \
  -p 4222:4222 \
  -d nats:latest
```

## 🔧 Development Setup

### 1. Clone Repository
```bash
git clone <repository-url>
cd athena/backend
```

### 2. Install Dependencies
```bash
go mod download
```

### 3. Database Setup
```bash
# Create database
createdb acadsync

# Run migrations
make migrate-up
```

### 4. Generate Code
```bash
# Generate sqlc code
make sqlc

# Generate mocks (if needed)
make mock
```

### 5. Run Application
```bash
# Development mode
make run

# With hot reload
make dev
```

## 📊 Database Schema

### Core Tables
- `users` - User accounts (admin, teacher, student)
- `departments` - Academic departments
- `sections` - Class sections within departments
- `subjects` - Course subjects
- `day_orders` - Day scheduling system
- `periods` - Class periods/timetable
- `faculty_subjects` - Teacher-subject assignments

### Workflow Tables
- `substitutions` - Class substitution requests
- `on_duty_requests` - Student on-duty applications
- `leave_requests` - Leave applications

## 🔐 Authentication System

### Paseto v4 Tokens
- **Access Token**: 15-minute expiry for API access
- **Refresh Token**: 7-day expiry for token renewal
- **Symmetric Encryption**: Uses shared secret for token security
- **Logout Revocation**: `/api/v1/auth/logout` revokes refresh tokens server-side to invalidate sessions

### Role-Based Access Control
- **Admin**: Full system access
- **Teacher**: Teaching-related operations
- **Student**: Limited access to personal data

## 🌐 API Architecture

### RESTful Design
- Standard HTTP methods (GET, POST, PUT, DELETE)
- JSON request/response format
- Consistent error handling
- Pagination support

### Middleware Stack
1. **Logger**: Request/response logging
2. **Recoverer**: Panic recovery
3. **CORS**: Cross-origin resource sharing
4. **Rate Limiter**: Request throttling
5. **Authentication**: Token validation
6. **Authorization**: Role-based access

## 📁 File Upload System

### Pre-signed URL Architecture
Files are uploaded directly from Flutter to Google Cloud Storage using pre-signed URLs, bypassing the backend for better performance.

#### Upload Flow
1. **Request Upload URL**: Flutter app requests pre-signed URL from backend
2. **File Validation**: Backend validates file type, size, and category
3. **URL Generation**: Backend generates time-limited pre-signed URL
4. **Direct Upload**: Flutter uploads directly to Google Cloud Storage using the URL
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

## 🔌 WebSocket Integration

### Real-time Communication
WebSocket connections provide bidirectional real-time communication between Flutter clients and the backend.

#### Connection Setup
1. **Authentication**: WebSocket requires valid Paseto token
2. **Connection**: Client connects to `/ws` endpoint
3. **Subscription**: Server automatically subscribes to user-specific NATS subjects
4. **Message Handling**: Bidirectional message exchange

#### Supported Message Types
- **Substitution Updates**: Real-time substitution notifications
- **On-duty Status**: Application status changes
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
  handleRealtimeUpdate(data);
});

// Send ping
channel.sink.add(jsonEncode({
  'type': 'ping',
  'timestamp': DateTime.now().toIso8601String(),
}));
```

## 🧪 Testing Setup

### Unit Tests
```bash
# Run all tests
make test

# Run with coverage
make test-coverage

# Run specific package
go test ./internal/handlers/...
```

### Integration Tests
```bash
# Run integration tests
make test-integration
```

### Test Categories
- **Unit Tests**: Service layer, handlers, utilities
- **Integration Tests**: Database operations, external services
- **Concurrent Tests**: Race conditions, deadlock prevention
- **WebSocket Tests**: Connection handling, message broadcasting

## 🚀 Production Deployment

### Google Cloud Platform

#### Prerequisites
- GCP account with billing enabled
- `gcloud` CLI installed and configured
- Docker installed

#### Deployment Steps

1. **Build and push Docker image**:
```bash
# Build image
docker build -t gcr.io/PROJECT_ID/acadsync-backend .

# Push to GCR
docker push gcr.io/PROJECT_ID/acadsync-backend
```

2. **Deploy to Cloud Run**:
```bash
gcloud run deploy acadsync-backend \
  --image gcr.io/PROJECT_ID/acadsync-backend \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars DATABASE_URL="postgres://..." \
  --set-env-vars JWT_SECRET="..." \
  --memory 1Gi \
  --cpu 1 \
  --max-instances 10
```

3. **Set up Cloud SQL**:
```bash
# Create PostgreSQL instance
gcloud sql instances create acadsync-db \
  --database-version POSTGRES_14 \
  --region us-central1 \
  --tier db-f1-micro

# Create database
gcloud sql databases create acadsync --instance acadsync-db
```

4. **Configure custom domain**:
```bash
# Map domain to Cloud Run service
gcloud run domain-mappings create \
  --service acadsync-backend \
  --domain api.yourdomain.com \
  --region us-central1
```

### Environment Variables for Production
```bash
DATABASE_URL=postgres://user:pass@/acadsync?host=/cloudsql/PROJECT:REGION:INSTANCE
JWT_SECRET=production-secret-key
REDIS_URL=redis://redis-instance:6379
GCS_BUCKET=acadsync-documents
GCS_PROJECT_ID=your-gcp-project-id
PORT=8080
```

## 🔍 Monitoring & Logging

### Structured Logging
- Request/response logging
- Error tracking with stack traces
- Performance metrics
- Security event logging

### Health Checks
- `/health` - Basic health status
- `/health/detailed` - Comprehensive system status
- Database connectivity checks
- External service availability

### Metrics Collection
- Request latency
- Error rates
- Active connections
- Resource utilization

## 🛡️ Security Considerations

### Authentication Security
- Paseto v4 symmetric encryption
- Short-lived access tokens (15 minutes)
- Secure refresh token rotation
- Rate limiting on auth endpoints

### API Security
- CORS configuration
- Request size limits
- Input validation and sanitization
- SQL injection prevention (sqlc)

### File Upload Security
- File type validation
- Size restrictions
- Virus scanning integration
- Pre-signed URL expiration

### Database Security
- Connection pooling
- Prepared statements
- Role-based access control
- Audit logging

## Migration from MinIO

If you're migrating from a previous MinIO setup:

1. **Export existing files from MinIO**
   ```bash
   mc mirror minio/acadsync-documents ./backup/
   ```

2. **Upload to GCS**
   ```bash
   gsutil -m cp -r ./backup/* gs://your-gcs-bucket/
   ```

3. **Update database file references if needed**
   - File paths may need to be updated in your database
   - Update any hardcoded MinIO URLs to use the new GCS signed URLs

4. **Remove MinIO configuration**
   - Remove MinIO environment variables
   - Update docker-compose.yml to remove MinIO services
   - Clean up unused MinIO volumes

## Security Best Practices

1. **Service Account Security**
   - Use least privilege principle
   - Rotate service account keys regularly
   - Use IAM conditions for additional security

2. **Bucket Security**
   - Enable uniform bucket-level access
   - Set up proper lifecycle policies
   - Enable audit logging

3. **Network Security**
   - Use VPC endpoints where possible
   - Implement proper firewall rules
   - Use HTTPS for all communications

For more detailed API documentation, see [API_ENDPOINTS.md](./API_ENDPOINTS.md).
For testing instructions, see [TESTING_GUIDE.md](./TESTING_GUIDE.md).
