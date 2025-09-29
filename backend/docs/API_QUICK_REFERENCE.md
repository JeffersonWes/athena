# 🚀 API Quick Reference

**Quick lookup for all AcadSync API endpoints**

**Total Endpoints**: 70+ | **Last Updated**: 2025-09-30

### ✨ Recently Added (2025-09-30)
- **User Management**: Bulk create, stats, search, password reset, status toggle (5 new)
- **File Management**: My files, shared files, file sharing, storage stats (4 new)
- **Substitution**: Today's view, approve/reject workflow, statistics (4 new)

---

## 🔐 Authentication (No Auth Required)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Register new user |
| POST | `/api/v1/auth/login` | Login and get tokens |
| POST | `/api/v1/auth/refresh` | Refresh access token |
| POST | `/api/v1/auth/logout` | Logout and revoke token |
| POST | `/api/v1/auth/forgot-password` | Request password reset |
| POST | `/api/v1/auth/reset-password` | Reset password with token |
| GET | `/api/v1/auth/me` | Get current user profile ⚡ |

---

## 🌐 Public Endpoints (No Auth Required)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/public/departments` | List all departments |
| GET | `/api/v1/public/sections` | List sections (filter: department_id, year) |

---

## 👤 User Management (Admin Only)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/users` | List users (pagination) |
| POST | `/api/v1/users` | Create user |
| POST | `/api/v1/users/bulk` | Bulk create users (max 100) |
| GET | `/api/v1/users/stats` | Get user statistics |
| GET | `/api/v1/users/search?q={query}` | Search users by email/name |
| GET | `/api/v1/users/{id}` | Get user by ID |
| PUT | `/api/v1/users/{id}` | Update user |
| DELETE | `/api/v1/users/{id}` | Delete user |
| POST | `/api/v1/users/{id}/reset-password` | Admin reset user password |
| PUT | `/api/v1/users/{id}/status` | Update user active/inactive status |
| DELETE | `/api/v1/account` | Delete own account ⚡ (any role) |

---

## 🏢 Department Management

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/departments` | Admin | Create department |
| GET | `/api/v1/departments/{id}` | ⚡ | Get department |
| GET | `/api/v1/departments` | Admin | List departments (pagination) |
| PUT | `/api/v1/departments/{id}` | Admin | Update department |
| DELETE | `/api/v1/departments/{id}` | Admin | Delete department |

---

## 📚 Section Management

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/sections` | Admin | Create section |
| GET | `/api/v1/sections/{id}` | ⚡ | Get section |
| GET | `/api/v1/sections` | Admin | List sections (filters: department_id, year) |
| PUT | `/api/v1/sections/{id}` | Admin | Update section |
| DELETE | `/api/v1/sections/{id}` | Admin | Delete section |

---

## 📖 Subject Management

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/subjects` | Admin | Create subject |
| GET | `/api/v1/subjects/{id}` | ⚡ | Get subject |
| GET | `/api/v1/subjects/code/{code}` | ⚡ | Get subject by code |
| GET | `/api/v1/subjects` | Admin | List subjects (pagination) |
| GET | `/api/v1/subjects/department/{id}` | ⚡ | List by department |
| GET | `/api/v1/subjects/year/{year}` | ⚡ | List by year (1-4) |
| PUT | `/api/v1/subjects/{id}` | Admin | Update subject |
| DELETE | `/api/v1/subjects/{id}` | Admin | Delete subject |

---

## 📅 Day Order Management

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/day-orders` | Admin | Create day order |
| GET | `/api/v1/day-orders/{id}` | ⚡ | Get day order |
| GET | `/api/v1/day-orders` | Admin | List day orders |
| PUT | `/api/v1/day-orders/{id}` | Admin | Update day order |
| DELETE | `/api/v1/day-orders/{id}` | Admin | Delete day order |

---

## ⏰ Period Management

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/periods` | Admin | Create period |
| GET | `/api/v1/periods/{id}` | ⚡ | Get period |
| GET | `/api/v1/periods` | Admin | List periods (pagination) |
| GET | `/api/v1/periods/schedule/{section_id}/{day_order_id}` | ⚡ | Get timetable |
| PUT | `/api/v1/periods/{id}` | Admin | Update period |
| DELETE | `/api/v1/periods/{id}` | Admin | Delete period |

---

## 🔄 Substitution Management

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/substitutions` | Teacher | Create substitution |
| GET | `/api/v1/substitutions/active/{section_id}/{day_order_id}` | ⚡ | Get active (section/day) |
| GET | `/api/v1/substitutions/active/today` | Admin | Get all active today |
| GET | `/api/v1/substitutions/active/my` | ⚡ | Get my substitutions |
| GET | `/api/v1/substitutions/today` | ⚡ | Get today's substitutions |
| GET | `/api/v1/substitutions/stats` | ⚡ | Get substitution statistics |
| PUT | `/api/v1/substitutions/{id}` | Teacher | Update substitution |
| PUT | `/api/v1/substitutions/{id}/approve` | Teacher | Approve substitution |
| PUT | `/api/v1/substitutions/{id}/reject` | Teacher | Reject substitution (reason required) |
| DELETE | `/api/v1/substitutions/{id}` | Teacher | Delete substitution |

---

## 🏃 On-Duty Requests

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/on-duty` | Student | Create request (1/day limit) |
| GET | `/api/v1/on-duty` | ⚡ | List requests (role-based) |
| PUT | `/api/v1/on-duty/{id}/approve/tutor` | Teacher | Approve by tutor |
| PUT | `/api/v1/on-duty/{id}/approve/hod` | Teacher | Approve by HOD |
| PUT | `/api/v1/on-duty/{id}/reject` | Teacher | Reject request |
| PUT | `/api/v1/on-duty/{id}` | ⚡ | Update request |
| DELETE | `/api/v1/on-duty/{id}` | ⚡ | Delete request |

---

## 📝 Leave Requests

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/leave-requests` | Student | Create leave request |
| GET | `/api/v1/leave-requests` | ⚡ | List requests (role-based) |
| PUT | `/api/v1/leave-requests/{id}/status` | Teacher | Update status |
| PUT | `/api/v1/leave-requests/{id}` | ⚡ | Update request |
| DELETE | `/api/v1/leave-requests/{id}` | ⚡ | Delete request |

---

## 📋 Unified Requests

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/api/v1/requests/my?type={type}&status={status}` | ⚡ | Get all requests (on-duty + leave) with filters |

**Query Parameters**:
- `type`: Optional - Filter by "on_duty" or "leave" (empty = all types)
- `status`: Optional - Filter by "pending", "approved", or "rejected" (empty = all statuses)
- `limit`: Optional - Results per page (default: 50)
- `offset`: Optional - Pagination offset (default: 0)

---

## 📁 File Management

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/files/upload-url` | ⚡ | Generate upload URL |
| GET | `/api/v1/files/download/*` | ⚡ | Generate download URL |
| GET | `/api/v1/files` | ⚡ | List user files (filter: category) |
| GET | `/api/v1/files/my` | ⚡ | List current user's files |
| GET | `/api/v1/files/shared` | ⚡ | List files shared with user |
| GET | `/api/v1/files/stats` | ⚡ | Get storage statistics |
| POST | `/api/v1/files/{id}/share` | ⚡ | Share file with user (read/write) |
| DELETE | `/api/v1/files/*` | ⚡ | Delete file |

**File Categories**: `on_duty`, `substitution`, `profile`, `documents`

**Size Limits**: profile (5MB), on_duty/substitution (10MB), documents (25MB)

---

## 🔌 WebSocket

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/ws` | ⚡ | WebSocket connection |
| GET | `/api/v1/ws/stats` | Admin | Connection statistics |

---

## 📊 Parameter Types

### Common Query Parameters

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `limit` | integer | 10 | Results per page (max: 100) |
| `offset` | integer | 0 | Pagination offset |
| `department_id` | string | - | Filter by department UUID |
| `year` | integer | - | Filter by year (1-4) |
| `category` | string | documents | File category filter |

### Date Format
- **Format**: `YYYY-MM-DD` (e.g., `2024-01-15`)
- **Used in**: On-duty requests, leave requests, substitutions

### UUID Format
- **Format**: `xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx`
- **All IDs**: Users, departments, sections, subjects, periods, etc.

---

## 🔑 Authentication Headers

### For Protected Endpoints (⚡)
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

### For Public Endpoints
```
Content-Type: application/json
```

---

## 📱 Flutter Quick Start

```dart
// 1. Login
final response = await http.post(
  Uri.parse('$baseUrl/api/v1/auth/login'),
  headers: {'Content-Type': 'application/json'},
  body: json.encode({
    'email': 'user@example.com',
    'password': 'SecurePass123!',
  }),
);

// 2. Save tokens
final data = json.decode(response.body);
await storage.write(key: 'access_token', value: data['token']);
await storage.write(key: 'refresh_token', value: data['refresh_token']);

// 3. Make authenticated request
final token = await storage.read(key: 'access_token');
final apiResponse = await http.get(
  Uri.parse('$baseUrl/api/v1/auth/me'),
  headers: {
    'Authorization': 'Bearer $token',
    'Content-Type': 'application/json',
  },
);

// 4. Handle 401 (token expired)
if (apiResponse.statusCode == 401) {
  // Refresh token and retry
  final refreshToken = await storage.read(key: 'refresh_token');
  final refreshResponse = await http.post(
    Uri.parse('$baseUrl/api/v1/auth/refresh'),
    headers: {'Content-Type': 'application/json'},
    body: json.encode({'refresh_token': refreshToken}),
  );
  
  final newToken = json.decode(refreshResponse.body)['access_token'];
  await storage.write(key: 'access_token', value: newToken);
  // Retry original request with new token
}
```

---

## 🎯 Common Use Cases

### Student Registration Flow
1. `GET /api/v1/public/departments` - Get departments
2. `GET /api/v1/public/sections?department_id=X&year=2` - Get sections
3. `POST /api/v1/auth/register` - Register with selected data

### Timetable Display
1. `GET /api/v1/periods/schedule/{section_id}/{day_order_id}` - Get schedule
2. `GET /api/v1/substitutions/active/my` - Get active substitutions

### On-Duty Request Flow
1. `POST /api/v1/on-duty` - Student creates request
2. `PUT /api/v1/on-duty/{id}/approve/tutor` - Tutor approves
3. `PUT /api/v1/on-duty/{id}/approve/hod` - HOD approves

### File Upload Flow
1. `POST /api/v1/files/upload-url` - Get pre-signed URL
2. `PUT <upload_url>` - Upload file to GCS
3. `GET /api/v1/files` - List uploaded files

---

## ⚠️ Important Notes

1. **All IDs are UUIDs** - No integer IDs
2. **Soft Deletes** - Deleted resources return 410 Gone
3. **Token Expiry** - Access: 15min, Refresh: 7 days
4. **Rate Limits** - On-duty: 1 per day per student
5. **Password Rules** - 12+ chars, uppercase, lowercase, digit, symbol
6. **Date Format** - Always `YYYY-MM-DD`
7. **File Upload** - Two-step process (URL then upload)
8. **WebSocket Auth** - Via protocol header
9. **Pagination** - Use limit/offset for large lists
10. **Role-Based** - Students see own data, Teachers/Admins see all

---

## 📚 Full Documentation

For complete details, request/response examples, and Flutter code:
- **[Complete Flutter API Guide](COMPLETE_FLUTTER_API_GUIDE.md)** - Full documentation
- **[API Endpoints](API_ENDPOINTS.md)** - Endpoint reference
- **[Security Features](SECURITY_FEATURES.md)** - Security details
- **[Testing Guide](TESTING_GUIDE.md)** - Testing instructions

---

**Legend**: ⚡ = Requires Authentication | Admin/Teacher/Student = Role-specific

**Base URL**: `http://localhost:8080` (Development)

**Last Updated**: 2025-09-30
