# 📱 Complete Flutter API Integration Guide

**AcadSync Backend API - Comprehensive Documentation for Flutter Developers**

Base URL: `http://localhost:8080` (Development) | `https://your-domain.com` (Production)

**Last Updated**: 2025-09-30 | **Total Endpoints**: 70+

---

## 📝 Changelog

### 2025-09-30 - Feature Complete Release
**Added 13 new endpoints:**
- **User Management** (5): Bulk create, statistics, search, admin password reset, status toggle
- **File Management** (4): My files, shared files, file sharing with permissions, storage stats
- **Substitution** (4): Today's view, approve/reject workflow, statistics

**Database Migrations:**
- Migration 000004: File sharing table with read/write permissions
- Migration 000005: Substitution status tracking (pending/approved/rejected)

---

## 📋 Table of Contents

1. [Authentication & Security](#authentication--security)
2. [Public Endpoints](#public-endpoints-no-auth)
3. [User Management](#user-management)
4. [Department Management](#department-management)
5. [Section Management](#section-management)
6. [Subject Management](#subject-management)
7. [Day Order Management](#day-order-management)
8. [Period Management](#period-management)
9. [Substitution Management](#substitution-management)
10. [On-Duty Requests](#on-duty-requests)
11. [Leave Requests](#leave-requests)
12. [File Management](#file-management)
13. [WebSocket Real-time](#websocket-real-time)
14. [Error Handling](#error-handling)
15. [Flutter Code Examples](#flutter-code-examples)

---

## 🔐 Authentication & Security

### Authentication Flow
1. User registers or logs in
2. Receives `access_token` (15min expiry) and `refresh_token` (7 days)
3. Include `Authorization: Bearer <access_token>` in all protected requests
4. Refresh token when access token expires
5. Logout to revoke refresh token

### Password Requirements
- **Minimum**: 12 characters
- **Must include**: 1 uppercase, 1 lowercase, 1 digit, 1 special character
- **Special characters**: `!@#$%^&*()_+-=[]{}|;:,.<>?`

---

## 1️⃣ Authentication & Security

### 1.1 Register User

**POST** `/api/v1/auth/register`

**Authentication**: None required

**Request Body**:
```json
{
  "email": "student@university.edu",          // REQUIRED: Valid email
  "password": "SecurePass123!",               // REQUIRED: Min 12 chars with complexity
  "full_name": "John Doe",                    // REQUIRED: User's full name
  "role": "student",                          // REQUIRED: "student" | "teacher" | "admin"
  "department_id": "uuid-string",             // OPTIONAL: UUID string (required for students/teachers)
  "section_id": "uuid-string",                // OPTIONAL: UUID string (required for students)
  "year": 2                                   // OPTIONAL: Integer 1-4 (required for students)
}
```

**Response** (201 Created):
```json
{
  "token": "v4.public.eyJ0eXAi...",
  "refresh_token": "v4.public.eyJ0eXAi...",
  "user": {
    "id": "uuid",
    "email": "student@university.edu",
    "full_name": "John Doe",
    "role": "student",
    "department_id": "uuid",
    "section_id": "uuid",
    "year": 2
  }
}
```

**Flutter Example**:
```dart
Future<AuthResponse> register({
  required String email,
  required String password,
  required String fullName,
  required String role,
  String? departmentId,
  String? sectionId,
  int? year,
}) async {
  final response = await http.post(
    Uri.parse('$baseUrl/api/v1/auth/register'),
    headers: {'Content-Type': 'application/json'},
    body: json.encode({
      'email': email,
      'password': password,
      'full_name': fullName,
      'role': role,
      if (departmentId != null) 'department_id': departmentId,
      if (sectionId != null) 'section_id': sectionId,
      if (year != null) 'year': year,
    }),
  );
  
  if (response.statusCode == 201) {
    return AuthResponse.fromJson(json.decode(response.body));
  } else {
    throw ApiException.fromResponse(response);
  }
}
```

---

### 1.2 Login

**POST** `/api/v1/auth/login`

**Authentication**: None required

**Request Body**:
```json
{
  "email": "student@university.edu",          // REQUIRED
  "password": "SecurePass123!"                // REQUIRED
}
```

**Response** (200 OK):
```json
{
  "token": "v4.public.eyJ0eXAi...",
  "refresh_token": "v4.public.eyJ0eXAi...",
  "user": {
    "id": "uuid",
    "email": "student@university.edu",
    "full_name": "John Doe",
    "role": "student",
    "department_id": "uuid",
    "section_id": "uuid",
    "year": 2
  }
}
```

**Flutter Example**:
```dart
Future<AuthResponse> login(String email, String password) async {
  final response = await http.post(
    Uri.parse('$baseUrl/api/v1/auth/login'),
    headers: {'Content-Type': 'application/json'},
    body: json.encode({
      'email': email,
      'password': password,
    }),
  );
  
  if (response.statusCode == 200) {
    final authResponse = AuthResponse.fromJson(json.decode(response.body));
    // Save tokens securely
    await _secureStorage.write(key: 'access_token', value: authResponse.token);
    await _secureStorage.write(key: 'refresh_token', value: authResponse.refreshToken);
    return authResponse;
  } else {
    throw ApiException.fromResponse(response);
  }
}
```

---

### 1.3 Refresh Token

**POST** `/api/v1/auth/refresh`

**Authentication**: None required (uses refresh token)

**Request Body**:
```json
{
  "refresh_token": "v4.public.eyJ0eXAi..."    // REQUIRED
}
```

**Response** (200 OK):
```json
{
  "access_token": "v4.public.eyJ0eXAi..."
}
```

**Flutter Example**:
```dart
Future<String> refreshAccessToken() async {
  final refreshToken = await _secureStorage.read(key: 'refresh_token');
  
  final response = await http.post(
    Uri.parse('$baseUrl/api/v1/auth/refresh'),
    headers: {'Content-Type': 'application/json'},
    body: json.encode({'refresh_token': refreshToken}),
  );
  
  if (response.statusCode == 200) {
    final data = json.decode(response.body);
    await _secureStorage.write(key: 'access_token', value: data['access_token']);
    return data['access_token'];
  } else {
    throw ApiException.fromResponse(response);
  }
}
```

---

### 1.4 Logout

**POST** `/api/v1/auth/logout`

**Authentication**: None required

**Request Body**:
```json
{
  "refresh_token": "v4.public.eyJ0eXAi..."    // REQUIRED
}
```

**Response** (200 OK):
```json
{
  "message": "Logout successful"
}
```

**Flutter Example**:
```dart
Future<void> logout() async {
  final refreshToken = await _secureStorage.read(key: 'refresh_token');
  
  await http.post(
    Uri.parse('$baseUrl/api/v1/auth/logout'),
    headers: {'Content-Type': 'application/json'},
    body: json.encode({'refresh_token': refreshToken}),
  );
  
  // Clear local storage
  await _secureStorage.delete(key: 'access_token');
  await _secureStorage.delete(key: 'refresh_token');
}
```

---

### 1.5 Get Current User Profile

**GET** `/api/v1/auth/me`

**Authentication**: Required

**Headers**:
```
Authorization: Bearer <access_token>
```

**Response** (200 OK):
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

---

### 1.6 Forgot Password

**POST** `/api/v1/auth/forgot-password`

**Authentication**: None required

**Request Body**:
```json
{
  "email": "student@university.edu"           // REQUIRED
}
```

**Response** (200 OK):
```json
{
  "message": "If the email exists, a password reset link has been sent"
}
```

**Notes**:
- Returns same response whether email exists or not (security)
- Reset token valid for 1 hour
- In production, token sent via email
- Check server logs for token in development

---

### 1.7 Reset Password

**POST** `/api/v1/auth/reset-password`

**Authentication**: None required

**Request Body**:
```json
{
  "token": "reset-token-from-email",          // REQUIRED
  "new_password": "NewSecurePass123!"         // REQUIRED: Min 12 chars with complexity
}
```

**Response** (200 OK):
```json
{
  "message": "Password has been successfully reset"
}
```

**Error Response** (400):
```json
{
  "error": "Password does not meet strength requirements: password must contain at least one symbol"
}
```

---

## 2️⃣ Public Endpoints (No Auth)

### 2.1 List Departments (Public)

**GET** `/api/v1/public/departments`

**Authentication**: None required

**Response** (200 OK):
```json
{
  "departments": [
    {
      "id": "uuid",
      "name": "Computer Science",
      "created_at": "2024-01-15T09:00:00Z",
      "is_deleted": false
    }
  ]
}
```

**Use Case**: Registration forms, dropdowns

---

### 2.2 List Sections (Public)

**GET** `/api/v1/public/sections`

**Authentication**: None required

**Query Parameters** (All Optional):
- `department_id` (string): Filter by department UUID
- `year` (integer): Filter by year (1-4)

**Examples**:
- All sections: `/api/v1/public/sections`
- By department: `/api/v1/public/sections?department_id=uuid`
- By year: `/api/v1/public/sections?year=2`
- Both: `/api/v1/public/sections?department_id=uuid&year=2`

**Response** (200 OK):
```json
{
  "sections": [
    {
      "id": "uuid",
      "name": "A",
      "department_id": "uuid",
      "year": 2,
      "tutor_id": "uuid",
      "created_at": "2024-01-15T09:30:00Z",
      "is_deleted": false
    }
  ]
}
```

---

## 3️⃣ User Management

**Authorization**: Admin only (except delete own account)

### 3.1 List Users

**GET** `/api/v1/users`

**Authentication**: Required (Admin)

**Query Parameters** (All Optional):
- `limit` (integer): Results per page (default: 10, max: 100)
- `offset` (integer): Pagination offset (default: 0)

**Response** (200 OK):
```json
[
  {
    "id": "uuid",
    "email": "user@university.edu",
    "full_name": "John Doe",
    "role": "student",
    "department_id": "uuid",
    "section_id": "uuid",
    "year": 2,
    "created_at": "2024-01-15T10:00:00Z",
    "updated_at": "2024-01-15T10:00:00Z",
    "is_deleted": false
  }
]
```

---

### 3.2 Create User

**POST** `/api/v1/users`

**Authentication**: Required (Admin)

**Request Body**:
```json
{
  "email": "newuser@university.edu",          // REQUIRED
  "password": "SecurePass123!",               // REQUIRED: Min 12 chars
  "full_name": "Jane Smith",                  // REQUIRED
  "role": "teacher",                          // REQUIRED: "student"|"teacher"|"admin"
  "department_id": "uuid-string",             // OPTIONAL
  "section_id": "uuid-string",                // OPTIONAL
  "year": 2                                   // OPTIONAL
}
```

**Response** (201 Created): User object (password_hash excluded)

---

### 3.3 Get User by ID

**GET** `/api/v1/users/{id}`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): User UUID

**Response** (200 OK): User object

---

### 3.4 Update User

**PUT** `/api/v1/users/{id}`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): User UUID

**Request Body**:
```json
{
  "email": "updated@university.edu",          // REQUIRED
  "full_name": "John Doe Updated",            // REQUIRED
  "role": "student",                          // REQUIRED
  "department_id": "uuid-string",             // OPTIONAL
  "section_id": "uuid-string",                // OPTIONAL
  "year": 3                                   // OPTIONAL
}
```

**Response** (200 OK): Updated user object

---

### 3.5 Delete User

**DELETE** `/api/v1/users/{id}`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): User UUID

**Response** (200 OK):
```json
{
  "message": "User deleted successfully"
}
```

---

### 3.6 Delete Own Account

**DELETE** `/api/v1/account`

**Authentication**: Required (Any role)

**Request Body**:
```json
{
  "password": "current_password"              // REQUIRED: For confirmation
}
```

**Response** (200 OK):
```json
{
  "message": "Account deleted successfully"
}
```

---

### 3.7 Bulk Create Users

**POST** `/api/v1/users/bulk`

**Authentication**: Required (Admin)

**Request Body**:
```json
{
  "users": [
    {
      "email": "user1@university.edu",
      "password": "SecurePass123!",
      "full_name": "User One",
      "role": "student",
      "department_id": "uuid",
      "section_id": "uuid",
      "year": 2
    }
    // ... up to 100 users
  ]
}
```

**Response** (201 Created):
```json
{
  "created": 5,
  "failed": 0,
  "users": [...],
  "errors": []
}
```

**Features**:
- Maximum 100 users per request
- Partial success (continues on errors)
- Returns both successful and failed creations

---

### 3.8 Get User Statistics

**POST** `/api/v1/users/stats`

**Authentication**: Required (Admin)

**Response** (200 OK):
```json
{
  "total": 150,
  "students": 120,
  "teachers": 25,
  "admins": 5,
  "by_role": {
    "student": 120,
    "teacher": 25,
    "admin": 5
  }
}
```

---

### 3.9 Search Users

**GET** `/api/v1/users/search?q={query}&limit={limit}`

**Authentication**: Required (Admin)

**Query Parameters**:
- `q` (string): **REQUIRED** - Search query (email or name)
- `limit` (integer): OPTIONAL - Results limit (default: 10)

**Response** (200 OK): Array of matching users

**Flutter Example**:
```dart
Future<List<User>> searchUsers(String query) async {
  final response = await api.get(
    '/api/v1/users/search?q=${Uri.encodeComponent(query)}&limit=20'
  );
  
  if (response.statusCode == 200) {
    final List<dynamic> data = json.decode(response.body);
    return data.map((json) => User.fromJson(json)).toList();
  }
  throw ApiException.fromResponse(response);
}
```

---

### 3.10 Admin Reset Password

**POST** `/api/v1/users/{id}/reset-password`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): User UUID

**Request Body**:
```json
{
  "new_password": "NewSecurePass123!"         // REQUIRED: Min 12 chars
}
```

**Response** (200 OK):
```json
{
  "message": "Password reset successfully for user: user@example.com"
}
```

---

### 3.11 Update User Status

**PUT** `/api/v1/users/{id}/status`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): User UUID

**Request Body**:
```json
{
  "is_active": false                          // REQUIRED: true or false
}
```

**Response** (200 OK):
```json
{
  "message": "User status updated: user@example.com",
  "is_active": false
}
```

---

## 4️⃣ Department Management

### 4.1 Create Department

**POST** `/api/v1/departments`

**Authentication**: Required (Admin)

**Request Body**:
```json
{
  "name": "Computer Science"                  // REQUIRED: Max 100 chars
}
```

**Response** (201 Created):
```json
{
  "id": "uuid",
  "name": "Computer Science",
  "created_at": "2024-01-15T09:00:00Z",
  "is_deleted": false
}
```

---

### 4.2 Get Department

**GET** `/api/v1/departments/{id}`

**Authentication**: Required

**URL Parameters**:
- `id` (string): Department UUID

**Response** (200 OK): Department object

---

### 4.3 List Departments

**GET** `/api/v1/departments`

**Authentication**: Required (Admin)

**Query Parameters** (All Optional):
- `limit` (integer): Default 10, max 100
- `offset` (integer): Default 0

**Response** (200 OK):
```json
{
  "departments": [...],
  "pagination": {
    "limit": 10,
    "offset": 0,
    "total_count": 25,
    "has_more": true
  }
}
```

---

### 4.4 Update Department

**PUT** `/api/v1/departments/{id}`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): Department UUID

**Request Body**:
```json
{
  "name": "Updated Department Name"           // REQUIRED
}
```

**Response** (200 OK): Updated department object

---

### 4.5 Delete Department

**DELETE** `/api/v1/departments/{id}`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): Department UUID

**Response** (200 OK):
```json
{
  "message": "Department 'Computer Science' deleted successfully"
}
```

---

## 5️⃣ Section Management

### 5.1 Create Section

**POST** `/api/v1/sections`

**Authentication**: Required (Admin)

**Request Body**:
```json
{
  "department_id": "uuid-string",             // REQUIRED
  "name": "A",                                // REQUIRED: Max 50 chars
  "year": 2                                   // REQUIRED: 1-4
}
```

**Response** (201 Created): Section object

---

### 5.2 Get Section

**GET** `/api/v1/sections/{id}`

**Authentication**: Required

**URL Parameters**:
- `id` (string): Section UUID

**Response** (200 OK): Section object

---

### 5.3 List Sections

**GET** `/api/v1/sections`

**Authentication**: Required (Admin)

**Query Parameters** (All Optional):
- `limit` (integer): Default 10, max 100
- `offset` (integer): Default 0
- `department_id` (string): Filter by department UUID
- `year` (integer): Filter by year

**Response** (200 OK):
```json
{
  "sections": [...],
  "pagination": {
    "limit": 10,
    "offset": 0,
    "total_count": 15,
    "has_more": true
  }
}
```

---

### 5.4 Update Section

**PUT** `/api/v1/sections/{id}`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): Section UUID

**Request Body**:
```json
{
  "department_id": "uuid-string",             // REQUIRED
  "name": "B",                                // REQUIRED
  "year": 2                                   // REQUIRED: 1-4
}
```

**Response** (200 OK): Updated section object

---

### 5.5 Delete Section

**DELETE** `/api/v1/sections/{id}`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): Section UUID

**Response** (200 OK):
```json
{
  "message": "Section 'A' deleted successfully"
}
```

---

## 6️⃣ Subject Management

### 6.1 Create Subject

**POST** `/api/v1/subjects`

**Authentication**: Required (Admin)

**Request Body**:
```json
{
  "name": "Data Structures",                  // REQUIRED: Max 100 chars
  "code": "CS201",                            // REQUIRED: Max 20 chars, unique
  "department_id": "uuid-string",             // REQUIRED
  "year": 2,                                  // REQUIRED: 1-4
  "semester": 1,                              // REQUIRED: 1-2
  "credits": 4                                // REQUIRED: 1-10
}
```

**Response** (201 Created):
```json
{
  "id": "uuid",
  "name": "Data Structures",
  "code": "CS201",
  "department_id": "uuid",
  "year": 2,
  "semester": 1,
  "credits": 4,
  "created_at": "2024-01-15T10:00:00Z",
  "is_deleted": false
}
```

---

### 6.2 Get Subject

**GET** `/api/v1/subjects/{id}`

**Authentication**: Required

**URL Parameters**:
- `id` (string): Subject UUID

**Response** (200 OK): Subject object

---

### 6.3 Get Subject by Code

**GET** `/api/v1/subjects/code/{code}`

**Authentication**: Required

**URL Parameters**:
- `code` (string): Subject code (e.g., "CS201")

**Response** (200 OK): Subject object

---

### 6.4 List Subjects

**GET** `/api/v1/subjects`

**Authentication**: Required (Admin)

**Query Parameters** (All Optional):
- `limit` (integer): Default 10, max 100
- `offset` (integer): Default 0

**Response** (200 OK):
```json
{
  "subjects": [...],
  "pagination": {
    "limit": 10,
    "offset": 0,
    "total_count": 50,
    "has_more": true
  }
}
```

---

### 6.5 List Subjects by Department

**GET** `/api/v1/subjects/department/{department_id}`

**Authentication**: Required

**URL Parameters**:
- `department_id` (string): Department UUID

**Query Parameters** (All Optional):
- `limit` (integer): Default 10, max 100
- `offset` (integer): Default 0

**Response** (200 OK):
```json
{
  "department_id": "uuid",
  "subjects": [...]
}
```

---

### 6.6 List Subjects by Year

**GET** `/api/v1/subjects/year/{year}`

**Authentication**: Required

**URL Parameters**:
- `year` (integer): Year (1-4)

**Query Parameters** (All Optional):
- `limit` (integer): Default 10, max 100
- `offset` (integer): Default 0

**Response** (200 OK):
```json
{
  "year": 2,
  "subjects": [...]
}
```

---

### 6.7 Update Subject

**PUT** `/api/v1/subjects/{id}`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): Subject UUID

**Request Body**:
```json
{
  "code": "CS202",                            // REQUIRED
  "name": "Advanced Data Structures",         // REQUIRED
  "department_id": "uuid-string",             // REQUIRED
  "year": 2,                                  // REQUIRED
  "semester": 2,                              // REQUIRED
  "credits": 4                                // REQUIRED
}
```

**Response** (200 OK): Updated subject object

---

### 6.8 Delete Subject

**DELETE** `/api/v1/subjects/{id}`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): Subject UUID

**Response** (200 OK):
```json
{
  "message": "Subject deleted successfully"
}
```

---

## 7️⃣ Day Order Management

### 7.1 Create Day Order

**POST** `/api/v1/day-orders`

**Authentication**: Required (Admin)

**Request Body**:
```json
{
  "name": "Monday"                            // REQUIRED: Unique name
}
```

**Response** (201 Created):
```json
{
  "id": "uuid",
  "name": "Monday",
  "created_at": "2024-01-15T09:00:00Z",
  "is_deleted": false
}
```

---

### 7.2 Get Day Order

**GET** `/api/v1/day-orders/{id}`

**Authentication**: Required

**URL Parameters**:
- `id` (string): Day order UUID

**Response** (200 OK): Day order object

---

### 7.3 List Day Orders

**GET** `/api/v1/day-orders`

**Authentication**: Required (Admin)

**Response** (200 OK): Array of day order objects

---

### 7.4 Update Day Order

**PUT** `/api/v1/day-orders/{id}`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): Day order UUID

**Request Body**:
```json
{
  "name": "Tuesday"                           // REQUIRED
}
```

**Response** (200 OK): Updated day order object

---

### 7.5 Delete Day Order

**DELETE** `/api/v1/day-orders/{id}`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): Day order UUID

**Response** (200 OK):
```json
{
  "message": "Day order 'Monday' deleted successfully"
}
```

---

## 8️⃣ Period Management

### 8.1 Create Period

**POST** `/api/v1/periods`

**Authentication**: Required (Admin)

**Request Body**:
```json
{
  "section_id": "uuid-string",                // REQUIRED
  "day_order_id": "uuid-string",              // REQUIRED
  "period_number": 1,                         // REQUIRED: Integer
  "subject_id": "uuid-string",                // REQUIRED
  "teacher_id": "uuid-string",                // REQUIRED
  "venue": "Room 101"                         // REQUIRED
}
```

**Response** (201 Created): Period object

---

### 8.2 Get Period

**GET** `/api/v1/periods/{id}`

**Authentication**: Required

**URL Parameters**:
- `id` (string): Period UUID

**Response** (200 OK): Period object

---

### 8.3 List Periods

**GET** `/api/v1/periods`

**Authentication**: Required (Admin)

**Query Parameters** (All Optional):
- `page` (integer): Page number
- `limit` (integer): Results per page

**Response** (200 OK): Array of period objects

---

### 8.4 Get Schedule by Section and Day

**GET** `/api/v1/periods/schedule/{section_id}/{day_order_id}`

**Authentication**: Required

**URL Parameters**:
- `section_id` (string): Section UUID
- `day_order_id` (string): Day order UUID

**Response** (200 OK): Array of period objects for that section/day

**Use Case**: Display timetable for a specific section and day

---

### 8.5 Update Period

**PUT** `/api/v1/periods/{id}`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): Period UUID

**Request Body**: Same as Create Period

**Response** (200 OK): Updated period object

---

### 8.6 Delete Period

**DELETE** `/api/v1/periods/{id}`

**Authentication**: Required (Admin)

**URL Parameters**:
- `id` (string): Period UUID

**Response** (200 OK):
```json
{
  "message": "Period deleted successfully"
}
```

---

## 9️⃣ Substitution Management

### 9.1 Create Substitution

**POST** `/api/v1/substitutions`

**Authentication**: Required (Teacher)

**Request Body**:
```json
{
  "period_id": "uuid-string",                 // REQUIRED
  "absent_teacher_id": "uuid-string",         // REQUIRED
  "substitute_teacher_id": "uuid-string",     // REQUIRED
  "substitution_date": "2024-01-15"           // REQUIRED: YYYY-MM-DD
}
```

**Response** (201 Created): Substitution object

---

### 9.2 Get Active Substitutions (Section/Day)

**GET** `/api/v1/substitutions/active/{section_id}/{day_order_id}`

**Authentication**: Required

**URL Parameters**:
- `section_id` (string): Section UUID
- `day_order_id` (string): Day order UUID

**Response** (200 OK): Array of active substitutions

---

### 9.3 Get Active Substitutions Today

**GET** `/api/v1/substitutions/active/today`

**Authentication**: Required (Admin)

**Response** (200 OK): Array of all active substitutions for today

---

### 9.4 Get My Active Substitutions

**GET** `/api/v1/substitutions/active/my`

**Authentication**: Required

**Response** (200 OK): 
- **For Teachers**: Substitutions they're involved in
- **For Students**: Substitutions affecting their section

**Use Case**: Personalized substitution view

---

### 9.5 Update Substitution

**PUT** `/api/v1/substitutions/{id}`

**Authentication**: Required (Teacher)

**URL Parameters**:
- `id` (string): Substitution UUID

**Request Body**: Same as Create Substitution

**Response** (200 OK): Updated substitution object

---

### 9.6 Delete Substitution

**DELETE** `/api/v1/substitutions/{id}`

**Authentication**: Required (Teacher)

**URL Parameters**:
- `id` (string): Substitution UUID

**Response** (200 OK):
```json
{
  "message": "Substitution deleted successfully"
}
```

---

### 9.7 Get Today's Substitutions

**GET** `/api/v1/substitutions/today`

**Authentication**: Required

**Response** (200 OK): Array of today's substitutions

**Use Case**: Quick view of all substitutions for current day

---

### 9.8 Approve Substitution

**PUT** `/api/v1/substitutions/{id}/approve`

**Authentication**: Required (Teacher or Admin)

**URL Parameters**:
- `id` (string): Substitution UUID

**Response** (200 OK):
```json
{
  "message": "Substitution approved successfully",
  "substitution_id": "uuid",
  "approved_by": "uuid",
  "status": "approved"
}
```

**Flutter Example**:
```dart
Future<void> approveSubstitution(String substitutionId) async {
  final response = await api.put(
    '/api/v1/substitutions/$substitutionId/approve',
  );
  
  if (response.statusCode == 200) {
    // Show success message
    showSnackBar('Substitution approved successfully');
  }
}
```

---

### 9.9 Reject Substitution

**PUT** `/api/v1/substitutions/{id}/reject`

**Authentication**: Required (Teacher or Admin)

**URL Parameters**:
- `id` (string): Substitution UUID

**Request Body**:
```json
{
  "reason": "Insufficient notice provided"    // REQUIRED
}
```

**Response** (200 OK):
```json
{
  "message": "Substitution rejected successfully",
  "substitution_id": "uuid",
  "rejected_by": "uuid",
  "reason": "Insufficient notice provided",
  "status": "rejected"
}
```

**Flutter Example**:
```dart
Future<void> rejectSubstitution(String substitutionId, String reason) async {
  final response = await api.put(
    '/api/v1/substitutions/$substitutionId/reject',
    body: json.encode({'reason': reason}),
  );
  
  if (response.statusCode == 200) {
    showSnackBar('Substitution rejected');
  }
}
```

---

### 9.10 Get Substitution Statistics

**GET** `/api/v1/substitutions/stats`

**Authentication**: Required

**Response** (200 OK):
```json
{
  "today_count": 5,
  "total_active": 5,
  "user_id": "uuid"
}
```

**Features**:
- Count of today's substitutions
- Total active substitutions
- User-specific statistics

---

## 🔟 On-Duty Requests

### 10.1 Create On-Duty Request

**POST** `/api/v1/on-duty`

**Authentication**: Required (Student)

**Rate Limit**: 1 request per day per student

**Request Body**:
```json
{
  "tutor_id": "uuid-string",                  // REQUIRED
  "hod_id": "uuid-string",                    // REQUIRED
  "reason": "Family emergency",               // REQUIRED
  "start_date": "2024-01-15",                 // REQUIRED: YYYY-MM-DD
  "end_date": "2024-01-17"                    // REQUIRED: YYYY-MM-DD (>= start_date)
}
```

**Response** (201 Created):
```json
{
  "id": "uuid",
  "student_id": "uuid",
  "tutor_id": "uuid",
  "hod_id": "uuid",
  "reason": "Family emergency",
  "status": "pending",
  "start_date": "2024-01-15",
  "end_date": "2024-01-17",
  "created_at": "2024-01-15T10:00:00Z",
  "is_deleted": false
}
```

---

### 10.2 List On-Duty Requests

**GET** `/api/v1/on-duty`

**Authentication**: Required

**Query Parameters** (All Optional):
- `limit` (integer): Default 10
- `offset` (integer): Default 0

**Response** (200 OK):
- **Students**: Only their own requests
- **Teachers/Admins**: All requests

**Response**: Array of on-duty request objects

---

### 10.3 Approve by Tutor

**PUT** `/api/v1/on-duty/{id}/approve/tutor`

**Authentication**: Required (Teacher)

**URL Parameters**:
- `id` (string): On-duty request UUID

**Response** (200 OK):
```json
{
  "message": "Request approved by tutor"
}
```

---

### 10.4 Approve by HOD

**PUT** `/api/v1/on-duty/{id}/approve/hod`

**Authentication**: Required (Teacher)

**URL Parameters**:
- `id` (string): On-duty request UUID

**Response** (200 OK):
```json
{
  "message": "Request approved by HOD"
}
```

---

### 10.5 Reject Request

**PUT** `/api/v1/on-duty/{id}/reject`

**Authentication**: Required (Teacher)

**URL Parameters**:
- `id` (string): On-duty request UUID

**Request Body**:
```json
{
  "reason": "Insufficient documentation"      // REQUIRED
}
```

**Response** (200 OK):
```json
{
  "message": "Request rejected successfully"
}
```

---

### 10.6 Update On-Duty Request

**PUT** `/api/v1/on-duty/{id}`

**Authentication**: Required

**URL Parameters**:
- `id` (string): On-duty request UUID

**Request Body**: Same as Create On-Duty Request

**Response** (200 OK): Updated on-duty request object

**Authorization**: Students can update their own, Teachers/Admins can update assigned ones

---

### 10.7 Delete On-Duty Request

**DELETE** `/api/v1/on-duty/{id}`

**Authentication**: Required

**URL Parameters**:
- `id` (string): On-duty request UUID

**Response** (200 OK):
```json
{
  "message": "On-duty request deleted successfully"
}
```

**Authorization**: Students can delete their own, Teachers/Admins can delete assigned ones

---

## 1️⃣1️⃣ Leave Requests

### 11.1 Create Leave Request

**POST** `/api/v1/leave-requests`

**Authentication**: Required (Student)

**Request Body**:
```json
{
  "tutor_id": "uuid-string",                  // REQUIRED
  "parent_contact": "+1234567890",            // REQUIRED
  "reason": "Medical appointment",            // REQUIRED
  "document_url": "https://...",              // OPTIONAL: Document URL
  "start_date": "2024-01-20",                 // REQUIRED: YYYY-MM-DD
  "end_date": "2024-01-22"                    // REQUIRED: YYYY-MM-DD (>= start_date)
}
```

**Response** (201 Created):
```json
{
  "id": "uuid",
  "student_id": "uuid",
  "tutor_id": "uuid",
  "parent_contact": "+1234567890",
  "reason": "Medical appointment",
  "document_url": "https://...",
  "status": "pending",
  "start_date": "2024-01-20",
  "end_date": "2024-01-22",
  "created_at": "2024-01-20T09:00:00Z",
  "is_deleted": false
}
```

---

### 11.2 List Leave Requests

**GET** `/api/v1/leave-requests`

**Authentication**: Required

**Query Parameters** (All Optional):
- `limit` (integer): Default 10
- `offset` (integer): Default 0

**Response** (200 OK):
- **Students**: Only their own requests
- **Teachers/Admins**: All requests

**Response**: Array of leave request objects

---

### 11.3 Update Leave Request Status

**PUT** `/api/v1/leave-requests/{id}/status`

**Authentication**: Required (Teacher)

**URL Parameters**:
- `id` (string): Leave request UUID

**Request Body**:
```json
{
  "status": "approved"                        // REQUIRED: "approved"|"rejected"|"pending"
}
```

**Response** (200 OK): Updated leave request object

---

### 11.4 Update Leave Request

**PUT** `/api/v1/leave-requests/{id}`

**Authentication**: Required

**URL Parameters**:
- `id` (string): Leave request UUID

**Request Body**:
```json
{
  "tutor_id": "uuid-string",                  // REQUIRED
  "parent_contact": "+1234567890",            // REQUIRED
  "reason": "Updated reason",                 // REQUIRED
  "document_url": "https://...",              // OPTIONAL
  "status": "pending",                        // OPTIONAL
  "start_date": "2024-01-20",                 // REQUIRED
  "end_date": "2024-01-22"                    // REQUIRED
}
```

**Response** (200 OK): Updated leave request object

**Authorization**: Students can update their own, Teachers/Admins can update assigned ones

---

### 11.5 Delete Leave Request

**DELETE** `/api/v1/leave-requests/{id}`

**Authentication**: Required

**URL Parameters**:
- `id` (string): Leave request UUID

**Response** (200 OK):
```json
{
  "message": "Leave request deleted successfully"
}
```

**Authorization**: Students can delete their own, Teachers/Admins can delete assigned ones

---

### 11.6 Get My Requests (Unified)

**GET** `/api/v1/requests/my`

**Authentication**: Required

**Query Parameters** (All Optional):
- `type` (string): Filter by type - "on_duty" or "leave" (empty = all types)
- `status` (string): Filter by status - "pending", "approved", or "rejected" (empty = all statuses)
- `limit` (integer): Results per page (default: 50, max: 100)
- `offset` (integer): Pagination offset (default: 0)

**Response** (200 OK):
```json
{
  "requests": [
    {
      "id": "uuid",
      "type": "on_duty",
      "student_id": "uuid",
      "tutor_id": "uuid",
      "hod_id": "uuid",
      "reason": "College fest participation",
      "status": "pending",
      "start_date": "2024-01-20",
      "end_date": "2024-01-22",
      "created_at": "2024-01-20T09:00:00Z",
      "updated_at": "2024-01-20T09:00:00Z"
    },
    {
      "id": "uuid",
      "type": "leave",
      "student_id": "uuid",
      "tutor_id": "uuid",
      "parent_contact": "+1234567890",
      "reason": "Medical appointment",
      "status": "approved",
      "start_date": "2024-01-15",
      "end_date": "2024-01-16",
      "document_url": "https://...",
      "created_at": "2024-01-15T08:00:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "total": 2,
  "filters": {
    "type": "",
    "status": ""
  }
}
```

**Features**:
- Combines both on-duty and leave requests in one response
- Sorted by created_at (most recent first)
- Role-based filtering (students see only their own, teachers/admins see all)
- Optional filtering by type and status
- Perfect for "My Requests" screen in Flutter app

**Flutter Example**:
```dart
Future<List<UnifiedRequest>> getMyRequests({
  String? type,
  String? status,
  int limit = 50,
}) async {
  final queryParams = <String, String>{
    'limit': limit.toString(),
  };
  
  if (type != null) queryParams['type'] = type;
  if (status != null) queryParams['status'] = status;
  
  final uri = Uri.parse('$baseUrl/api/v1/requests/my')
      .replace(queryParameters: queryParams);
  
  final response = await http.get(
    uri,
    headers: {'Authorization': 'Bearer $accessToken'},
  );
  
  if (response.statusCode == 200) {
    final data = json.decode(response.body);
    final List<dynamic> requests = data['requests'];
    return requests.map((json) => UnifiedRequest.fromJson(json)).toList();
  }
  
  throw ApiException.fromResponse(response);
}

// Usage examples:
// Get all requests
final allRequests = await getMyRequests();

// Get only on-duty requests
final onDutyRequests = await getMyRequests(type: 'on_duty');

// Get only pending leave requests
final pendingLeave = await getMyRequests(type: 'leave', status: 'pending');

// Get all approved requests
final approvedRequests = await getMyRequests(status: 'approved');
```

**Use Cases**:
- Display unified "My Requests" screen
- Filter by request type (dropdown: All Types, On-duty, Leave)
- Filter by status (dropdown: All Statuses, Pending, Approved, Rejected)
- Show combined timeline of all student requests

---

## 1️⃣2️⃣ File Management

### 12.1 Generate Upload URL

**POST** `/api/v1/files/upload-url`

**Authentication**: Required

**Request Body**:
```json
{
  "filename": "document.pdf",                 // REQUIRED
  "content_type": "application/pdf",          // REQUIRED
  "category": "documents"                     // REQUIRED: "on_duty"|"substitution"|"profile"|"documents"
}
```

**Response** (200 OK):
```json
{
  "upload_url": "https://storage.googleapis.com/...",
  "file_key": "documents/user-uuid/filename.pdf",
  "expires_in": "900"
}
```

**Category Limits**:
- `profile`: 5MB
- `on_duty`: 10MB
- `substitution`: 10MB
- `documents`: 25MB

**Allowed Types**: `.pdf`, `.jpg`, `.jpeg`, `.png`, `.doc`, `.docx`

---

### 12.2 Upload File to GCS

**PUT** `<upload_url>` (from step 12.1)

**Authentication**: None (URL is pre-signed)

**Headers**:
```
Content-Type: <same as requested>
```

**Body**: Binary file data

**Note**: Use the exact Content-Type specified when generating the URL

---

### 12.3 Generate Download URL

**GET** `/api/v1/files/download/{file_key}`

**Authentication**: Required

**URL Parameters**:
- `file_key` (string): File key from upload response

**Response** (200 OK):
```json
{
  "download_url": "https://storage.googleapis.com/...",
  "expires_in": "3600"
}
```

**Authorization**: Users can only download their own files

---

### 12.4 List User Files

**GET** `/api/v1/files`

**Authentication**: Required

**Query Parameters** (All Optional):
- `category` (string): Filter by category (default: "documents")

**Response** (200 OK):
```json
{
  "files": [
    {
      "key": "documents/user-uuid/file.pdf",
      "name": "file.pdf",
      "size": 102400,
      "last_modified": "2024-01-15T10:00:00Z",
      "download_url": "https://..."
    }
  ]
}
```

---

### 12.5 Delete File

**DELETE** `/api/v1/files/{file_key}`

**Authentication**: Required

**URL Parameters**:
- `file_key` (string): File key to delete

**Response** (204 No Content)

**Authorization**: Users can only delete their own files

---

### 12.6 List My Files

**GET** `/api/v1/files/my`

**Authentication**: Required

**Query Parameters** (All Optional):
- `category` (string): Filter by category (default: "documents")

**Response** (200 OK):
```json
{
  "files": [
    {
      "key": "documents/user-uuid/file.pdf",
      "name": "file.pdf",
      "size": 102400,
      "last_modified": "2024-01-15T10:00:00Z",
      "download_url": "https://..."
    }
  ]
}
```

**Note**: Same as 12.4 but explicitly for current user's files

---

### 12.7 List Shared Files

**GET** `/api/v1/files/shared`

**Authentication**: Required

**Response** (200 OK):
```json
{
  "user_id": "uuid",
  "files": [
    {
      "key": "documents/owner-uuid/shared-file.pdf",
      "name": "shared-file.pdf",
      "size": 204800,
      "last_modified": "2024-01-15T10:00:00Z",
      "download_url": "https://...",
      "owner_id": "uuid",
      "permission": "read"
    }
  ]
}
```

**Features**:
- Lists files shared with current user
- Includes owner information
- Shows permission level (read/write)

---

### 12.8 Share File

**POST** `/api/v1/files/{id}/share`

**Authentication**: Required

**URL Parameters**:
- `id` (string): File key to share

**Request Body**:
```json
{
  "share_with_user_id": "uuid",               // REQUIRED
  "permission": "read"                        // REQUIRED: "read" or "write"
}
```

**Response** (201 Created):
```json
{
  "message": "File shared successfully",
  "file_key": "documents/user-uuid/file.pdf",
  "owner_id": "uuid",
  "shared_with": "uuid",
  "permission": "read"
}
```

**Flutter Example**:
```dart
Future<void> shareFile(String fileKey, String userId, String permission) async {
  final response = await api.post(
    '/api/v1/files/$fileKey/share',
    body: json.encode({
      'share_with_user_id': userId,
      'permission': permission,
    }),
  );
  
  if (response.statusCode == 201) {
    // File shared successfully
  }
}
```

---

### 12.9 Get File Statistics

**GET** `/api/v1/files/stats`

**Authentication**: Required

**Response** (200 OK):
```json
{
  "user_id": "uuid",
  "total_files": 15,
  "total_size": 52428800,
  "total_size_mb": 50.0,
  "by_category": {
    "documents": {
      "count": 10,
      "size": 41943040
    },
    "on_duty": {
      "count": 3,
      "size": 6291456
    },
    "substitution": {
      "count": 2,
      "size": 4194304
    },
    "profile": {
      "count": 0,
      "size": 0
    }
  },
  "storage_limit": 104857600,
  "storage_used_pct": 50.0
}
```

**Features**:
- Total file count and size
- Breakdown by category
- Storage limit and usage percentage
- Sizes in bytes and MB

---

## 1️⃣3️⃣ WebSocket Real-time

### 13.1 Connect to WebSocket

**GET** `/ws`

**Authentication**: Required (via query parameter or header)

**Connection**:
```dart
final channel = WebSocketChannel.connect(
  Uri.parse('ws://localhost:8080/ws'),
  protocols: ['Bearer', accessToken],
);
```

**Message Types Received**:
- Substitution updates
- On-duty status changes
- Announcements
- System messages

**Example Message**:
```json
{
  "type": "substitution",
  "data": {
    "section_id": "uuid",
    "period_id": "uuid",
    "substitute_teacher": "Dr. Smith",
    "reason": "Medical leave"
  },
  "timestamp": "2024-01-15T10:30:00Z"
}
```

---

### 13.2 Send Ping

**Message to Send**:
```json
{
  "type": "ping",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

**Response**:
```json
{
  "type": "pong",
  "timestamp": "2024-01-15T10:30:01Z"
}
```

---

### 13.3 Get WebSocket Stats

**GET** `/api/v1/ws/stats`

**Authentication**: Required (Admin)

**Response** (200 OK):
```json
{
  "active_connections": 25,
  "total_messages_sent": 1500,
  "uptime_seconds": 86400
}
```

---

## 1️⃣4️⃣ Error Handling

### HTTP Status Codes

| Code | Meaning | Description |
|------|---------|-------------|
| 200 | OK | Request successful |
| 201 | Created | Resource created successfully |
| 204 | No Content | Success with no response body |
| 400 | Bad Request | Invalid request data |
| 401 | Unauthorized | Authentication required or failed |
| 403 | Forbidden | Insufficient permissions |
| 404 | Not Found | Resource doesn't exist |
| 409 | Conflict | Duplicate resource or constraint violation |
| 410 | Gone | Resource has been deleted (soft delete) |
| 429 | Too Many Requests | Rate limit exceeded |
| 500 | Internal Server Error | Server error |

### Error Response Format

```json
{
  "error": "Detailed error message"
}
```

### Common Errors

**Invalid UUID**:
```json
{
  "error": "Invalid user ID: must be a valid UUID"
}
```

**Weak Password**:
```json
{
  "error": "Password does not meet strength requirements: password must contain at least one symbol"
}
```

**Unauthorized**:
```json
{
  "error": "User not authenticated"
}
```

**Forbidden**:
```json
{
  "error": "Only admins can delete users"
}
```

**Not Found**:
```json
{
  "error": "User with ID uuid not found"
}
```

**Conflict**:
```json
{
  "error": "Department 'Computer Science' already exists"
}
```

**Gone (Soft Deleted)**:
```json
{
  "error": "Subject with ID uuid has already been deleted"
}
```

**Rate Limit**:
```json
{
  "error": "Daily limit exceeded: You can only submit one on-duty request per day",
  "code": "DAILY_LIMIT_EXCEEDED"
}
```

---

## 1️⃣5️⃣ Flutter Code Examples

### Complete API Client

```dart
import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

class ApiClient {
  final String baseUrl;
  final _storage = const FlutterSecureStorage();
  
  ApiClient(this.baseUrl);
  
  // Get access token
  Future<String?> _getAccessToken() async {
    return await _storage.read(key: 'access_token');
  }
  
  // Refresh token if expired
  Future<String?> _refreshToken() async {
    final refreshToken = await _storage.read(key: 'refresh_token');
    if (refreshToken == null) return null;
    
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/auth/refresh'),
      headers: {'Content-Type': 'application/json'},
      body: json.encode({'refresh_token': refreshToken}),
    );
    
    if (response.statusCode == 200) {
      final data = json.decode(response.body);
      await _storage.write(key: 'access_token', value: data['access_token']);
      return data['access_token'];
    }
    
    return null;
  }
  
  // Authenticated request with auto-retry
  Future<http.Response> authenticatedRequest(
    String method,
    String endpoint, {
    Map<String, String>? headers,
    Object? body,
  }) async {
    headers ??= {};
    headers['Content-Type'] = 'application/json';
    
    // Add auth token
    final token = await _getAccessToken();
    if (token != null) {
      headers['Authorization'] = 'Bearer $token';
    }
    
    // Make request
    final uri = Uri.parse('$baseUrl$endpoint');
    late http.Response response;
    
    switch (method.toUpperCase()) {
      case 'GET':
        response = await http.get(uri, headers: headers);
        break;
      case 'POST':
        response = await http.post(uri, headers: headers, body: body);
        break;
      case 'PUT':
        response = await http.put(uri, headers: headers, body: body);
        break;
      case 'DELETE':
        response = await http.delete(uri, headers: headers, body: body);
        break;
    }
    
    // Handle 401 - try to refresh token
    if (response.statusCode == 401) {
      final newToken = await _refreshToken();
      if (newToken != null) {
        headers['Authorization'] = 'Bearer $newToken';
        
        // Retry request with new token
        switch (method.toUpperCase()) {
          case 'GET':
            response = await http.get(uri, headers: headers);
            break;
          case 'POST':
            response = await http.post(uri, headers: headers, body: body);
            break;
          case 'PUT':
            response = await http.put(uri, headers: headers, body: body);
            break;
          case 'DELETE':
            response = await http.delete(uri, headers: headers, body: body);
            break;
        }
      }
    }
    
    return response;
  }
  
  // GET request
  Future<http.Response> get(String endpoint) {
    return authenticatedRequest('GET', endpoint);
  }
  
  // POST request
  Future<http.Response> post(String endpoint, Map<String, dynamic> data) {
    return authenticatedRequest('POST', endpoint, body: json.encode(data));
  }
  
  // PUT request
  Future<http.Response> put(String endpoint, Map<String, dynamic> data) {
    return authenticatedRequest('PUT', endpoint, body: json.encode(data));
  }
  
  // DELETE request
  Future<http.Response> delete(String endpoint) {
    return authenticatedRequest('DELETE', endpoint);
  }
}
```

### Usage Examples

```dart
// Initialize
final api = ApiClient('http://localhost:8080');

// Login
final loginResponse = await api.post('/api/v1/auth/login', {
  'email': 'student@university.edu',
  'password': 'SecurePass123!',
});

if (loginResponse.statusCode == 200) {
  final data = json.decode(loginResponse.body);
  // Save tokens
  await _storage.write(key: 'access_token', value: data['token']);
  await _storage.write(key: 'refresh_token', value: data['refresh_token']);
}

// Get departments (public)
final deptResponse = await http.get(
  Uri.parse('$baseUrl/api/v1/public/departments'),
);

// Create on-duty request
final onDutyResponse = await api.post('/api/v1/on-duty', {
  'tutor_id': tutorId,
  'hod_id': hodId,
  'reason': 'Family emergency',
  'start_date': '2024-01-15',
  'end_date': '2024-01-17',
});

// List leave requests
final leaveResponse = await api.get('/api/v1/leave-requests?limit=20&offset=0');

// Upload file
// Step 1: Get upload URL
final uploadUrlResponse = await api.post('/api/v1/files/upload-url', {
  'filename': 'document.pdf',
  'content_type': 'application/pdf',
  'category': 'documents',
});

final uploadData = json.decode(uploadUrlResponse.body);

// Step 2: Upload to GCS
final file = File('path/to/document.pdf');
final uploadResponse = await http.put(
  Uri.parse(uploadData['upload_url']),
  headers: {'Content-Type': 'application/pdf'},
  body: await file.readAsBytes(),
);

// WebSocket connection
final channel = WebSocketChannel.connect(
  Uri.parse('ws://localhost:8080/ws'),
  protocols: ['Bearer', accessToken],
);

channel.stream.listen((message) {
  final data = json.decode(message);
  print('Received: ${data['type']}');
});

// Send ping
channel.sink.add(json.encode({
  'type': 'ping',
  'timestamp': DateTime.now().toIso8601String(),
}));
```

---

## 📝 Notes

1. **All IDs are UUIDs**: Use `uuid.Parse()` in Go, `Uuid.parse()` in Dart
2. **Date Format**: Always use `YYYY-MM-DD` for dates
3. **Timestamps**: ISO 8601 format with timezone
4. **Soft Deletes**: Deleted resources return 410 Gone
5. **Rate Limiting**: On-duty requests limited to 1 per day per student
6. **File Upload**: Two-step process (get URL, then upload)
7. **WebSocket**: Requires authentication via protocol header
8. **Pagination**: Use `limit` and `offset` query parameters
9. **Token Expiry**: Access tokens expire in 15 minutes, refresh in 7 days
10. **Password Security**: 12+ chars with uppercase, lowercase, digit, symbol

---

**Last Updated**: 2025-09-30
**API Version**: v1
**Base URL**: `http://localhost:8080/api/v1`
