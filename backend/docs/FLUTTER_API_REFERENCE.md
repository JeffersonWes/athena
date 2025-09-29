# 📱 Flutter API Reference

**Complete API documentation for Flutter frontend integration with AcadSync backend**

## 🔐 Authentication Endpoints

### 1. User Registration
**POST** `/api/v1/auth/register`

**Headers**: `Content-Type: application/json`

**Request Body** (All Required):
```json
{
  "email": "student@university.edu",
  "password": "SecurePass123!",
  "full_name": "John Doe", 
  "role": "student",
  "department_id": "uuid-string",
  "section_id": "uuid-string",
  "year": 2
}
```

**Response** (201):
```json
{
  "id": "uuid",
  "email": "student@university.edu",
  "full_name": "John Doe",
  "role": "student",
  "department_id": "uuid",
  "section_id": "uuid", 
  "year": 2,
  "created_at": "2024-01-15T10:30:00Z",
  "is_deleted": false
}
```

### 2. User Login
**POST** `/api/v1/auth/login`

**Request Body**:
```json
{
  "email": "student@university.edu",
  "password": "SecurePass123!"
}
```

**Response** (200):
```json
{
  "access_token": "v4.public.eyJ0eXAi...",
  "refresh_token": "v4.public.eyJ0eXAi...",
  "user": {
    "id": "uuid",
    "email": "student@university.edu",
    "full_name": "John Doe",
    "role": "student"
  }
}
```

### 3. Refresh Token
**POST** `/api/v1/auth/refresh`

**Request Body**:
```json
{
  "refresh_token": "v4.public.eyJ0eXAi..."
}
```

**Response** (200):
```json
{
  "access_token": "v4.public.eyJ0eXAi...",
  "refresh_token": "v4.public.eyJ0eXAi..."
}
```

### 4. Logout
**POST** `/api/v1/auth/logout`

**Request Body**:
```json
{
  "refresh_token": "v4.public.eyJ0eXAi..."
}
```

**Response** (200):
```json
{
  "message": "Logout successful"
}
```

### 5. Get Profile
**GET** `/api/v1/auth/me`

**Headers**: `Authorization: Bearer <token>`

**Response** (200):
```json
{
  "id": "uuid",
  "email": "student@university.edu", 
  "full_name": "John Doe",
  "role": "student",
  "department_id": "uuid",
  "section_id": "uuid",
  "year": 2
}
```

## 👤 User Management (Admin Only)

### List Users
**GET** `/api/v1/users?limit=10&offset=0&role=student`

**Headers**: `Authorization: Bearer <admin_token>`

**Response** (200):
```json
{
  "users": [...],
  "pagination": {
    "limit": 10,
    "offset": 0,
    "total_count": 150,
    "has_more": true
  }
}
```

### Create User
**POST** `/api/v1/users`

**Request Body**:
```json
{
  "email": "newuser@university.edu",
  "password": "SecurePass123!",
  "full_name": "Jane Smith",
  "role": "teacher",
  "department_id": "uuid"
}
```

## 🏢 Department Management

### Create Department (Admin Only)
**POST** `/api/v1/departments`

**Request Body**:
```json
{
  "name": "Computer Science",
  "code": "CS", 
  "hod_id": "uuid"
}
```

**Response** (201):
```json
{
  "id": "uuid",
  "name": "Computer Science",
  "code": "CS",
  "hod_id": "uuid",
  "created_at": "2024-01-15T09:00:00Z"
}
```

### List Departments
**GET** `/api/v1/departments?limit=10&offset=0`

**Response** (200):
```json
{
  "departments": [...],
  "pagination": {...}
}
```

## 📚 Section Management

### Create Section (Admin Only)
**POST** `/api/v1/sections`

**Request Body**:
```json
{
  "name": "A",
  "department_id": "uuid",
  "year": 2,
  "tutor_id": "uuid"
}
```

**Response** (201):
```json
{
  "id": "uuid",
  "name": "A",
  "department_id": "uuid", 
  "year": 2,
  "tutor_id": "uuid"
}
```

## 📖 Subject Management

### Create Subject (Admin Only)
**POST** `/api/v1/subjects`

**Request Body**:
```json
{
  "name": "Data Structures",
  "code": "CS201",
  "department_id": "uuid",
  "year": 2,
  "semester": 1,
  "credits": 4
}
```

**Response** (201):
```json
{
  "id": "uuid",
  "name": "Data Structures",
  "code": "CS201",
  "department_id": "uuid",
  "year": 2,
  "semester": 1,
  "credits": 4
}
```

### Get Subject by Code
**GET** `/api/v1/subjects/code/{code}`

### List Subjects by Department
**GET** `/api/v1/subjects/department/{department_id}?limit=10`

**Response** (200):
```json
{
  "department_id": "uuid",
  "subjects": [...]
}
```

### List Subjects by Year
**GET** `/api/v1/subjects/year/{year}?limit=10`

**Response** (200):
```json
{
  "year": 2,
  "subjects": [...]
}
```

## 📝 Leave Request Management

### Create Leave Request (Students Only)
**POST** `/api/v1/leave-requests`

**Request Body**:
```json
{
  "tutor_id": "uuid",
  "parent_contact": "+1234567890",
  "reason": "Medical appointment",
  "document_url": "https://storage.com/doc.pdf",
  "start_date": "2024-01-20",
  "end_date": "2024-01-22"
}
```

**Response** (201):
```json
{
  "id": "uuid",
  "student_id": "uuid",
  "tutor_id": "uuid",
  "parent_contact": "+1234567890",
  "reason": "Medical appointment",
  "status": "pending",
  "start_date": "2024-01-20T00:00:00Z",
  "end_date": "2024-01-22T00:00:00Z"
}
```

### List Leave Requests
**GET** `/api/v1/leave-requests?limit=10&status=pending`

### Update Status (Teachers Only)
**PUT** `/api/v1/leave-requests/{id}/status`

**Request Body**:
```json
{
  "status": "approved"
}
```

## 🏃 On-Duty Request Management

### Create On-Duty Request (Students Only)
**POST** `/api/v1/on-duty`

**Request Body**:
```json
{
  "tutor_id": "uuid",
  "hod_id": "uuid", 
  "reason": "Technical symposium",
  "start_date": "2024-01-25",
  "end_date": "2024-01-27"
}
```

**Response** (201):
```json
{
  "id": "uuid",
  "student_id": "uuid",
  "tutor_id": "uuid",
  "hod_id": "uuid",
  "reason": "Technical symposium",
  "status": "pending",
  "tutor_approval": false,
  "hod_approval": false
}
```

### Approve by Tutor (Teachers Only)
**PUT** `/api/v1/on-duty/{id}/approve/tutor`

### Approve by HOD (Teachers Only)  
**PUT** `/api/v1/on-duty/{id}/approve/hod`

### Reject Request (Teachers Only)
**PUT** `/api/v1/on-duty/{id}/reject`

**Request Body**:
```json
{
  "reason": "Insufficient documentation"
}
```

## 📁 File Management

### Get Upload URL
**POST** `/api/v1/files/upload-url`

**Request Body**:
```json
{
  "filename": "document.pdf",
  "category": "leave_documents"
}
```

**Response** (200):
```json
{
  "upload_url": "https://storage.googleapis.com/...",
  "file_key": "uuid/document.pdf",
  "expires_at": "2024-01-15T11:00:00Z"
}
```

### Get Download URL
**POST** `/api/v1/files/download-url`

**Request Body**:
```json
{
  "file_key": "uuid/document.pdf"
}
```

**Response** (200):
```json
{
  "download_url": "https://storage.googleapis.com/...",
  "expires_at": "2024-01-15T11:00:00Z"
}
```

## 🔌 WebSocket Connection

### Connect to WebSocket
**GET** `/ws`

**Headers**: 
- `Authorization: Bearer <token>`
- `Sec-WebSocket-Protocol: Bearer, <token>`

**Message Format**:
```json
{
  "type": "substitution_created",
  "data": {
    "id": "uuid",
    "period_id": "uuid",
    "section_id": "uuid"
  },
  "timestamp": "2024-01-15T10:00:00Z"
}
```

## 📊 Health Check

### Basic Health Check
**GET** `/health`

**Response** (200):
```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:00:00Z"
}
```

### Detailed Health Check
**GET** `/health/detailed`

**Response** (200):
```json
{
  "status": "healthy",
  "database": "connected",
  "redis": "connected", 
  "nats": "connected",
  "version": "1.0.0",
  "uptime": "24h30m"
}
```

## ⚠️ Common Error Responses

### 400 Bad Request
```json
{
  "error": "Password does not meet strength requirements"
}
```

### 401 Unauthorized
```json
{
  "error": "Invalid or expired token"
}
```

### 403 Forbidden
```json
{
  "error": "Insufficient permissions"
}
```

### 404 Not Found
```json
{
  "error": "Resource not found"
}
```

### 409 Conflict
```json
{
  "error": "Email already exists"
}
```

### 410 Gone (Soft Deleted)
```json
{
  "error": "Resource has been deleted"
}
```

### 429 Too Many Requests
```json
{
  "error": "Rate limit exceeded"
}
```

## 🔒 Security Notes

- **Password Requirements**: 12+ characters with uppercase, lowercase, digits, symbols
- **Token Expiry**: Access tokens expire in 15 minutes, refresh tokens in 7 days
- **Rate Limiting**: Most endpoints have rate limits (check response headers)
- **Soft Deletes**: Deleted resources return 410 Gone instead of 404
- **UUIDs**: All entity IDs are UUIDs, not integers

## 📱 Flutter Integration Tips

1. **Token Management**: Store tokens securely using flutter_secure_storage
2. **Auto-Refresh**: Implement automatic token refresh on 401 responses
3. **Error Handling**: Handle all HTTP status codes appropriately
4. **WebSocket**: Use web_socket_channel for real-time features
5. **File Uploads**: Use pre-signed URLs for direct cloud uploads
6. **Pagination**: Implement infinite scroll with limit/offset parameters
