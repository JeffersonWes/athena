# 🔗 API Endpoints

## 🔐 Authentication & Security
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login (returns access + refresh tokens)
- `POST /api/v1/auth/refresh` - Refresh access token using refresh token
- `POST /api/v1/auth/logout` - Revoke refresh token and invalidate session
- `POST /api/v1/auth/forgot-password` - Request password reset token
- `POST /api/v1/auth/reset-password` - Reset password with token
- `GET /api/v1/auth/me` - Get current user profile

## 👤 User Management
- `GET /api/v1/users` - List users with pagination (Admin only)
- `POST /api/v1/users` - Create user (Admin only)
- `GET /api/v1/users/{id}` - Get user by ID (Admin only)
- `PUT /api/v1/users/{id}` - Update user (Admin only)
- `DELETE /api/v1/users/{id}` - Delete user (Admin only)
- `DELETE /api/v1/account` - Delete own account (requires password confirmation)

## 🏢 Department Management
- `POST /api/v1/departments` - Create department (Admin only)
- `GET /api/v1/departments/{id}` - Get department by ID
- `GET /api/v1/departments` - List departments with pagination (Admin only)
- `PUT /api/v1/departments/{id}` - Update department (Admin only)
- `DELETE /api/v1/departments/{id}` - Delete department (Admin only)

## 📚 Section Management
- `POST /api/v1/sections` - Create section (Admin only)
- `GET /api/v1/sections/{id}` - Get section by ID
- `GET /api/v1/sections` - List sections with pagination and filters (Admin only)
- `PUT /api/v1/sections/{id}` - Update section (Admin only)
- `DELETE /api/v1/sections/{id}` - Delete section (Admin only)

## 📖 Subject Management
- `POST /api/v1/subjects` - Create subject (Admin only)
- `GET /api/v1/subjects/{id}` - Get subject by ID
- `GET /api/v1/subjects/code/{code}` - Get subject by code
- `GET /api/v1/subjects` - List subjects with pagination (Admin only)
- `GET /api/v1/subjects/department/{department_id}` - List subjects by department
- `GET /api/v1/subjects/year/{year}` - List subjects by year
- `PUT /api/v1/subjects/{id}` - Update subject (Admin only)
- `DELETE /api/v1/subjects/{id}` - Delete subject (Admin only)

## File Management
- `POST /api/v1/files/upload-url` - Generate pre-signed upload URL
- `POST /api/v1/files/download-url` - Generate pre-signed download URL
- `GET /api/v1/files` - List user's files
- `DELETE /api/v1/files/{filename}` - Delete user's file

## Real-time Communication
- `GET /ws` - WebSocket connection endpoint (requires authentication)
- `GET /ws/stats` - WebSocket connection statistics (Admin only)

## 🔄 Substitutions
- `POST /api/v1/substitutions` - Create substitution (Teachers only)
- `GET /api/v1/substitutions/active/{section_id}/{day_order_id}` - Get active substitutions for section/day
- `GET /api/v1/substitutions/active/today` - Get all active substitutions today (Admin only)
- `GET /api/v1/substitutions/active/my` - Get my active substitutions
- `DELETE /api/v1/substitutions/{id}` - Delete substitution (Teachers/Admins only)

## 🏃 On-Duty Requests
- `GET /api/v1/on-duty` - List on-duty requests (role-based filtering)
- `POST /api/v1/on-duty` - Create on-duty request (Students only, rate limited)
- `PUT /api/v1/on-duty/{id}/approve/tutor` - Approve by tutor (Teachers only)
- `PUT /api/v1/on-duty/{id}/approve/hod` - Approve by HOD (Teachers only)
- `PUT /api/v1/on-duty/{id}/reject` - Reject request (Teachers only)
- `DELETE /api/v1/on-duty/{id}` - Delete on-duty request (Students: own only, Teachers/Admins: assigned ones)

## 📝 Leave Requests
- `GET /api/v1/leave-requests` - List leave requests (role-based filtering)
- `POST /api/v1/leave-requests` - Create leave request (Students only)
- `PUT /api/v1/leave-requests/{id}/status` - Update leave request status (Teachers only)
- `DELETE /api/v1/leave-requests/{id}` - Delete leave request (Students: own only, Teachers/Admins: assigned ones)

## Health Check
- `GET /health` - Basic health check
- `GET /health/detailed` - Detailed health status

## Day Orders

### Create Day Order (Admin Only)
```bash
POST /api/v1/day-orders
Authorization: Bearer <admin_token>
Content-Type: application/json

{
    "order_number": 1,
    "name": "First Period Block"
}
```

### Get Day Order
```bash
GET /api/v1/day-orders/{id}
Authorization: Bearer <token>
```

### List Day Orders (Admin Only)
```bash
GET /api/v1/day-orders
Authorization: Bearer <admin_token>
```

### Update Day Order (Admin Only)
```bash
PUT /api/v1/day-orders/{id}
Authorization: Bearer <admin_token>
Content-Type: application/json

{
    "order_number": 2,
    "name": "Second Period Block"
}
```

### Delete Day Order (Admin Only)
```bash
DELETE /api/v1/day-orders/{id}
Authorization: Bearer <admin_token>
```

## Subjects

### Create Subject (Admin Only)
```bash
POST /api/v1/subjects
Authorization: Bearer <admin_token>
Content-Type: application/json

{
    "code": "CS101",
    "name": "Introduction to Computer Science",
    "department_id": 1,
    "year": 1
}
```

### Get Subject
```bash
GET /api/v1/subjects/{id}
Authorization: Bearer <token>
```

### Get Subject by Code
```bash
GET /api/v1/subjects/code/{code}
Authorization: Bearer <token>
```

### List Subjects (Admin Only)
```bash
GET /api/v1/subjects?limit=10&offset=0
Authorization: Bearer <admin_token>
```

### List Subjects by Department
```bash
GET /api/v1/subjects/department/{department_id}?limit=10&offset=0
Authorization: Bearer <token>
```

### List Subjects by Year
```bash
GET /api/v1/subjects/year/{year}?limit=10&offset=0
Authorization: Bearer <token>
```

### Update Subject (Admin Only)
```bash
PUT /api/v1/subjects/{id}
Authorization: Bearer <admin_token>
Content-Type: application/json

{
    "code": "CS102",
    "name": "Advanced Computer Science",
    "department_id": 1,
    "year": 2
}
```

### Delete Subject (Admin Only)
```bash
DELETE /api/v1/subjects/{id}
Authorization: Bearer <admin_token>
```

## Periods

### Create Period (Admin Only)
```bash
POST /api/v1/periods
Authorization: Bearer <admin_token>
Content-Type: application/json

{
    "section_id": 1,
    "day_order_id": 1,
    "period_number": 1,
    "subject_id": 1,
    "teacher_id": 1,
    "venue": "Room 101"
}
```

### Get Period
```bash
GET /api/v1/periods/{id}
Authorization: Bearer <token>
```

### List Periods (Admin Only)
```bash
GET /api/v1/periods?page=1&limit=10
Authorization: Bearer <admin_token>
```

### Update Period (Admin Only)
```bash
PUT /api/v1/periods/{id}
Authorization: Bearer <admin_token>
Content-Type: application/json

{
    "section_id": 1,
    "day_order_id": 1,
    "period_number": 2,
    "subject_id": 2,
    "teacher_id": 2,
    "venue": "Room 102"
}
```

### Delete Period (Admin Only)
```bash
DELETE /api/v1/periods/{id}
Authorization: Bearer <admin_token>
```

### Get Schedule by Section and Day Order
```bash
GET /api/v1/periods/schedule/{section_id}/{day_order_id}
Authorization: Bearer <token>
```

## Leave Requests

### Create Leave Request (Students Only)
```bash
POST /api/v1/leave-requests
Authorization: Bearer <student_token>
Content-Type: application/json

{
    "tutor_id": 1,
    "parent_contact": "+1234567890",
    "reason": "Medical appointment",
    "document_url": "https://example.com/medical-certificate.pdf",
    "start_date": "2024-01-20",
    "end_date": "2024-01-22"
}
```

### List Leave Requests
```bash
GET /api/v1/leave-requests?limit=10&offset=0
Authorization: Bearer <token>
```

### Update Leave Request Status (Teachers Only)
```bash
PUT /api/v1/leave-requests/{id}/status
Authorization: Bearer <teacher_token>
Content-Type: application/json

{
    "status": "approved"
}
```

### Delete Leave Request
```bash
DELETE /api/v1/leave-requests/{id}
Authorization: Bearer <token>
```

## On-Duty Requests

### Create On-Duty Request
- **POST** `/api/v1/on-duty`
- **Description**: Create a new on-duty request
- **Authorization**: Required (Student role)
- **Request Body**:
```json
{
  "tutor_id": 2,
  "hod_id": 3,
  "reason": "Family emergency",
  "start_date": "2024-01-15",
  "end_date": "2024-01-17"
}
```

### Approve by Tutor (Teachers Only)
```bash
PUT /api/v1/on-duty/{id}/approve/tutor
Authorization: Bearer <teacher_token>
```

### Approve by HOD (Teachers Only)
```bash
PUT /api/v1/on-duty/{id}/approve/hod
Authorization: Bearer <teacher_token>
```

### Reject Request (Teachers Only)
```bash
PUT /api/v1/on-duty/{id}/reject
Authorization: Bearer <teacher_token>
Content-Type: application/json

{
    "reason": "Insufficient documentation"
}
```

### Delete On-Duty Request
```bash
DELETE /api/v1/on-duty/{id}
Authorization: Bearer <token>
```

## Substitutions

### Create Substitution (Teachers Only)
```bash
POST /api/v1/substitutions
Authorization: Bearer <teacher_token>
Content-Type: application/json

{
    "period_id": 1,
    "absent_teacher_id": 2,
    "substitute_teacher_id": 3,
    "substitution_date": "2024-01-15"
}
```

### Get Active Substitutions for Section and Day
```bash
GET /api/v1/substitutions/active/{section_id}/{day_order_id}
Authorization: Bearer <token>
```

### Get All Active Substitutions Today (Admin Only)
```bash
GET /api/v1/substitutions/active/today
Authorization: Bearer <admin_token>
```

### Get My Active Substitutions
```bash
GET /api/v1/substitutions/active/my
Authorization: Bearer <token>
```

### Update Substitution (Teachers/Admins Only)
```bash
PUT /api/v1/substitutions/{id}
Authorization: Bearer <teacher_token>
Content-Type: application/json

{
    "period_id": 1,
    "absent_teacher_id": 2,
    "substitute_teacher_id": 3,
    "substitution_date": "2024-01-15"
}
```

### Delete Substitution (Teachers/Admins Only)
```bash
DELETE /api/v1/substitutions/{id}
Authorization: Bearer <teacher_token>
```

## On-Duty Requests

### Update On-Duty Request
```bash
PUT /api/v1/on-duty/{id}
Authorization: Bearer <token>
Content-Type: application/json

{
    "tutor_id": 2,
    "hod_id": 3,
    "reason": "Updated reason for on-duty request",
    "start_date": "2024-01-15",
    "end_date": "2024-01-17"
}
```

## Leave Requests

### Update Leave Request
```bash
PUT /api/v1/leave-requests/{id}
Authorization: Bearer <token>
Content-Type: application/json

{
    "tutor_id": 2,
    "parent_contact": "9876543210",
    "reason": "Updated reason for leave",
    "document_url": "https://example.com/updated-document.pdf",
    "status": "pending",
    "start_date": "2024-01-20",
    "end_date": "2024-01-22"
}
```

## Password Reset

### Forgot Password (Request Reset Token)
```bash
POST /api/v1/auth/forgot-password
Content-Type: application/json

{
    "email": "user@university.edu"
}
```

**Response** (200):
```json
{
    "message": "If the email exists, a password reset link has been sent"
}
```

**Notes**:
- Returns same response whether email exists or not (security best practice)
- Reset token valid for 1 hour
- Token sent to server logs (TODO: integrate email service)
- Rate limited to prevent abuse

### Reset Password (Complete Reset)
```bash
POST /api/v1/auth/reset-password
Content-Type: application/json

{
    "token": "reset-token-from-email",
    "new_password": "NewSecurePass123!"
}
```

**Response** (200):
```json
{
    "message": "Password has been successfully reset"
}
```

**Error Responses**:
- `400 Bad Request` - Invalid/expired token or weak password
- `500 Internal Server Error` - Server error

**Password Requirements**:
- Minimum 12 characters
- At least 1 uppercase letter
- At least 1 lowercase letter
- At least 1 digit
- At least 1 special character

## User Account Management

### Delete Own Account (Requires Password Confirmation)
```bash
DELETE /api/v1/account
Authorization: Bearer <token>
Content-Type: application/json

{
    "password": "user_current_password"
}
```
