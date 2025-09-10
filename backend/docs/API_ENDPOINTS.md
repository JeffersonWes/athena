# 🔗 API Endpoints

## 🔐 Authentication & Security
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login (returns access + refresh tokens)
- `POST /api/v1/auth/refresh` - Refresh access token using refresh token
- `GET /api/v1/auth/me` - Get current user profile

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

## Substitutions
- `GET /api/v1/substitutions` - List substitutions (with filters)
- `POST /api/v1/substitutions` - Create substitution (Teachers only)
- `GET /api/v1/substitutions/{id}` - Get substitution details
- `PUT /api/v1/substitutions/{id}` - Update substitution (Creator only)
- `DELETE /api/v1/substitutions/{id}` - Delete substitution (Creator only)

## On-Duty Requests
- `GET /api/v1/on-duty` - List on-duty requests
- `POST /api/v1/on-duty` - Create on-duty request (Students only)
- `GET /api/v1/on-duty/{id}` - Get on-duty request details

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
GET /api/v1/schedules/{section_id}/{day_order_id}
Authorization: Bearer <token>
```
