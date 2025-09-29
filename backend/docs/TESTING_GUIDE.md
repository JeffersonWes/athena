# 🧪 Complete API Testing Guide

This guide provides step-by-step instructions for testing all AcadSync backend APIs using Postman.

## 📋 Prerequisites

1. **Postman** installed and configured
2. **Backend server** running on `http://localhost:8080`
3. **Google Cloud Storage** bucket set up and configured
4. **Environment variables** set up in Postman:
   - `base_url`: `http://localhost:8080`
   - Other variables will be set automatically via test scripts

## 🔧 GCS Setup for Testing

Before running file upload tests, ensure your Google Cloud Storage is properly configured:

1. **Create GCS Bucket**:
   ```bash
   gsutil mb gs://acadsync-documents-test
   ```

2. **Set Environment Variables**:
   ```env
   GCS_BUCKET=acadsync-documents-test
   GCS_PROJECT_ID=your-test-project-id
   GCS_CREDENTIALS_PATH=/path/to/test-service-account-key.json
   ```

3. **Verify Bucket Access**:
   ```bash
   gsutil ls gs://acadsync-documents-test
   ```

## 🚀 Testing Steps

### Step 1: Health Check

**GET** `{{base_url}}/health`

Expected Response:
```json
{
  "status": "ok",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

---

### Step 2: Register Admin User

**POST** `{{base_url}}/api/v1/auth/register`

Headers:
```
Content-Type: application/json
```

Body:
```json
{
  "email": "admin@acadsync.com",
  "password": "admin123",
  "full_name": "Admin User",
  "role": "admin",
  "department_id": null,
  "section_id": null,
  "year": null
}
```

**Test Script**:
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("admin_id", response.id);
}
```

---

### Step 3: Login as Admin

**POST** `{{base_url}}/api/v1/auth/login`

Headers:
```
Content-Type: application/json
```

Body:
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
    pm.environment.set("auth_token", response.access_token);
    pm.environment.set("refresh_token", response.refresh_token);
    console.log("Access token expires at:", response.expires_at);
}
```

---

### Step 4: Get Current User Profile

**GET** `{{base_url}}/api/v1/auth/me`

Headers:
```
Authorization: Bearer {{auth_token}}
```

---

### Step 5: Create Department

**POST** `{{base_url}}/api/v1/departments`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "name": "Computer Science"
}
```

**Test Script**:
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("department_id", response.id);
}
```

---

### Step 6: Create Section

**POST** `{{base_url}}/api/v1/sections`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "department_id": {{department_id}},
  "name": "A",
  "year": 1
}
```

**Test Script**:
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("section_id", response.id);
}
```

---

### Step 7: Create Day Orders

**POST** `{{base_url}}/api/v1/day-orders`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "order_number": 1,
  "name": "First Period Block"
}
```

**Test Script**:
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("day_order_id", response.id);
}
```

---

### Step 8: Create Subjects

**POST** `{{base_url}}/api/v1/subjects`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "code": "CS101",
  "name": "Introduction to Computer Science",
  "department_id": {{department_id}},
  "year": 1
}
```

**Test Script**:
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("subject_id", response.id);
    pm.environment.set("subject_code", response.code);
}
```

Create another subject:

**POST** `{{base_url}}/api/v1/subjects`

Body:
```json
{
  "code": "MATH101",
  "name": "Calculus I",
  "department_id": {{department_id}},
  "year": 1
}
```

**Test Script**:
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("subject_id_2", response.id);
}
```

---

### Step 9: Create Student User

**POST** `{{base_url}}/api/v1/users`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "email": "student@acadsync.com",
  "password": "student123",
  "full_name": "John Doe",
  "role": "student",
  "department_id": {{department_id}},
  "section_id": {{section_id}},
  "year": 1
}
```

**Test Script**:
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("student_id", response.id);
}
```

---

### Step 10: Create Teacher User

**POST** `{{base_url}}/api/v1/users`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "email": "teacher@acadsync.com",
  "password": "teacher123",
  "full_name": "Jane Smith",
  "role": "teacher",
  "department_id": {{department_id}},
  "section_id": null,
  "year": null
}
```

**Test Script**:
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("teacher_id", response.id);
}
```

---

### Step 11: List All Users

**GET** `{{base_url}}/api/v1/users`

Headers:
```
Authorization: Bearer {{auth_token}}
```

---

### Step 12: Token Refresh Testing

**POST** `{{base_url}}/api/v1/auth/refresh`

Headers:
```
Content-Type: application/json
```

Body:
```json
{
  "refresh_token": "{{refresh_token}}"
}
```

**Test Script**:
```javascript
if (pm.response.code === 200) {
    const response = pm.response.json();
    pm.environment.set("auth_token", response.access_token);
    // Keep original refresh_token for logout step
    console.log("New access token expires at:", response.expires_at);
}
```

---

### Step 13: Password Reset Flow

#### 13a: Request Password Reset

**POST** `{{base_url}}/api/v1/auth/forgot-password`

Headers:
```
Content-Type: application/json
```

Body:
```json
{
  "email": "student@acadsync.com"
}
```

Expected Response (200):
```json
{
  "message": "If the email exists, a password reset link has been sent"
}
```

**Note**: Check server logs for the reset token. In production, this would be sent via email.

**Test Script**:
```javascript
// Copy the reset token from server logs and set it manually
// pm.environment.set("reset_token", "token-from-logs");
```

#### 13b: Reset Password with Token

**POST** `{{base_url}}/api/v1/auth/reset-password`

Headers:
```
Content-Type: application/json
```

Body:
```json
{
  "token": "{{reset_token}}",
  "new_password": "NewSecurePass123!"
}
```

Expected Response (200):
```json
{
  "message": "Password has been successfully reset"
}
```

#### 13c: Login with New Password

**POST** `{{base_url}}/api/v1/auth/login`

Headers:
```
Content-Type: application/json
```

Body:
```json
{
  "email": "student@acadsync.com",
  "password": "NewSecurePass123!"
}
```

Expected: 200 OK with new access and refresh tokens

**Test Script**:
```javascript
if (pm.response.code === 200) {
    const response = pm.response.json();
    pm.environment.set("auth_token", response.access_token);
    pm.environment.set("refresh_token", response.refresh_token);
}
```

#### 13d: Test Invalid/Expired Token

**POST** `{{base_url}}/api/v1/auth/reset-password`

Body:
```json
{
  "token": "invalid-or-expired-token",
  "new_password": "AnotherPass123!"
}
```

Expected: 400 Bad Request - "Invalid or expired reset token"

#### 13e: Test Weak Password on Reset

**POST** `{{base_url}}/api/v1/auth/reset-password`

Body:
```json
{
  "token": "{{reset_token}}",
  "new_password": "weak"
}
```

Expected: 400 Bad Request with password strength error

---

### Step 14: Logout & Test Token Expiry (Wait 15+ minutes)

After waiting for access token to expire (15 minutes), try:

**GET** `{{base_url}}/api/v1/auth/me`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected: 401 Unauthorized

Then use refresh token from Step 12 to get new access token.

Finally, revoke the refresh token to fully end the session:

**POST** `{{base_url}}/api/v1/auth/logout`

Headers:
```
Content-Type: application/json
```

Body:
```json
{
  "refresh_token": "{{refresh_token}}"
}
```

Expected Response:
```json
{
  "message": "Logout successful"
}
```

Attempting another refresh with the same token should now return **401 Unauthorized**, confirming revocation.

---

### Step 15: Create Periods

**POST** `{{base_url}}/api/v1/periods`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "section_id": {{section_id}},
  "day_order_id": {{day_order_id}},
  "period_number": 1,
  "subject_id": {{subject_id}},
  "teacher_id": {{teacher_id}},
  "venue": "Room 101"
}
```

**Test Script**:
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("period_id", response.id);
}
```

Create additional periods:

**POST** `{{base_url}}/api/v1/periods`

Body:
```json
{
  "section_id": {{section_id}},
  "day_order_id": {{day_order_id}},
  "period_number": 2,
  "subject_id": {{subject_id_2}},
  "teacher_id": {{teacher_id}},
  "venue": "Room 102"
}
```

**Test Script**:
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("period_id_2", response.id);
}
```

---

### Step 16: List Periods

**GET** `{{base_url}}/api/v1/periods?limit=10&offset=0`

Headers:
```
Authorization: Bearer {{auth_token}}
```

---

### Step 17: Get Schedule by Day Order

**GET** `{{base_url}}/api/v1/periods/schedule/{{section_id}}/{{day_order_id}}`

Headers:
```
Authorization: Bearer {{auth_token}}
```

---

### Step 18: Create Substitution (Login as Teacher)

First login as teacher:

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

Body:
```json
{
  "period_id": {{period_id}},
  "absent_teacher_id": {{teacher_id}},
  "substitute_teacher_id": {{teacher_id}},
  "substitution_date": "2024-01-15"
}
```

---

### Step 19: Get Active Substitutions

#### Step 19.1: Get My Active Substitutions (Recommended)

**GET** `{{base_url}}/api/v1/substitutions/active/my`

Headers:
```
Authorization: Bearer {{auth_token}}
```

This endpoint automatically returns:
- For **students**: Substitutions affecting their section for today
- For **teachers**: Substitutions they are involved in (as absent or substitute teacher) for today
- For **admins**: All substitutions they are involved in for today

#### Step 18.2: Get All Active Substitutions Today (Admin/Teachers)

**GET** `{{base_url}}/api/v1/substitutions/active/today`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Returns all active substitutions for today with complete details including section and department information.

#### Step 18.3: Get Active Substitutions by Section and Day (Legacy)

**GET** `{{base_url}}/api/v1/substitutions/active/{{section_id}}/{{day_order_id}}`

Headers:
```
Authorization: Bearer {{auth_token}}
```

**Note**: This endpoint is kept for backward compatibility but the new endpoints above are recommended for better user experience.

---

### Step 20: File Upload Testing

#### Step 20.1: Generate Upload URL

**POST** `{{base_url}}/api/v1/files/upload-url`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "filename": "test-document.pdf",
  "category": "documents",
  "content_type": "application/pdf"
}
```

**Test Script**:
```javascript
if (pm.response.code === 200) {
    const response = pm.response.json();
    pm.environment.set("file_key", response.file_key);
    pm.environment.set("upload_url", response.upload_url);
    console.log("Upload URL expires at:", response.expires_at);
}
```

#### Step 19.2: Upload File to Google Cloud Storage

**PUT** `{{upload_url}}`

Headers:
```
Content-Type: application/pdf
```

Body: 
1. Select "Binary" in Postman
2. Choose "Select File" and upload a PDF file
3. **Important**: Set Content-Type header to match what was specified in upload URL generation
4. **Critical**: Set Authorization to "No Auth" for this request (signed URL handles authentication)

**Note**: GCS signed URLs require the exact Content-Type header that was specified during URL generation. The upload will fail if Content-Type doesn't match exactly.

#### Step 20.3: Generate Download URL

**GET** `{{base_url}}/api/v1/files/download/{{file_key}}`

Headers:
```
Authorization: Bearer {{auth_token}}
```

**Test Script**:
```javascript
if (pm.response.code === 200) {
    const response = pm.response.json();
    console.log("Download URL:", response.download_url);
    console.log("Expires in:", response.expires_in, "seconds");
}
```

#### Step 20.4: List User Files

**GET** `{{base_url}}/api/v1/files?category=documents`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected Response:
```json
{
  "files": [
    {
      "key": "documents/1/1642234567_test-document.pdf",
      "name": "test-document.pdf",
      "size": 1024576,
      "last_modified": "2024-01-15T10:30:00Z",
      "download_url": "https://storage.googleapis.com/acadsync-documents/..."
    }
  ]
}
```

#### Step 19.5: Test Different File Categories

Test uploads for different categories with their respective size limits:

**Profile Images** (5MB limit):
```json
{
  "filename": "profile.jpg",
  "category": "profile",
  "content_type": "image/jpeg"
}
```

**On-Duty Documents** (10MB limit):
```json
{
  "filename": "medical-certificate.pdf",
  "category": "on_duty",
  "content_type": "application/pdf"
}
```

**Substitution Files** (10MB limit):
```json
{
  "filename": "lesson-plan.docx",
  "category": "substitution",
  "content_type": "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
}
```

#### Step 19.6: Delete File

**DELETE** `{{base_url}}/api/v1/files/{{file_key}}`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected: 204 No Content

---

### Step 21: Create On-Duty Request (Login as Student)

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

Body:
```json
{
  "tutor_id": {{teacher_id}},
  "hod_id": {{teacher_id}},
  "document_url": "{{file_key}}",
  "reason": "Medical appointment - urgent consultation required",
  "start_date": "2024-01-15",
  "end_date": "2024-01-17"
}
```

**Note**: Use the `file_key` from Step 19

**Test Script**:
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("on_duty_id", response.id);
}
```

---

### Step 22: Create Leave Request (Student)

**POST** `{{base_url}}/api/v1/leave-requests`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "tutor_id": "{{teacher_id}}",
  "parent_contact": "+1234567890",
  "reason": "Family emergency - need to travel home urgently",
  "document_url": "{{file_key}}",
  "start_date": "2024-01-20",
  "end_date": "2024-01-22"
}
```

**Test Script**:
```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("leave_request_id", response.id);
}
```

---

### Step 23: List On-Duty Requests

**GET** `{{base_url}}/api/v1/on-duty?limit=10&offset=0`

Headers:
```
Authorization: Bearer {{auth_token}}
```

---

### Step 24: List Leave Requests

**GET** `{{base_url}}/api/v1/leave-requests?limit=10&offset=0`

Headers:
```
Authorization: Bearer {{auth_token}}
```

---

### Step 25: Approve On-Duty Request (Login as Teacher)

Login as teacher:

**POST** `{{base_url}}/api/v1/auth/login`

Body:
```json
{
  "email": "teacher@acadsync.com",
  "password": "teacher123"
}
```

Approve request:

**PUT** `{{base_url}}/api/v1/on-duty/{{on_duty_id}}/approve/tutor`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "reason": "Approved by tutor - valid medical reason"
}
```

---

### Step 26: Approve Leave Request Status (Teacher)

**PUT** `{{base_url}}/api/v1/leave-requests/{{leave_request_id}}/status`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "status": "approved"
}
```

---

### Step 27: WebSocket Testing

#### Step 27.1: Connect to WebSocket

Use WebSocket client (Postman WebSocket or browser console):

**WebSocket URL**: `ws://localhost:8080/ws`

**Headers**:
```
Authorization: Bearer {{auth_token}}
```

#### Step 23.2: Send Ping Message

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

#### Step 23.3: Test Real-time Notifications

1. Keep WebSocket connection open
2. Create substitution from another session
3. Receive real-time notification:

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

---

### Step 28: Rate Limiting Test

Make multiple rapid requests:

**GET** `{{base_url}}/api/v1/auth/me` (repeat quickly)

After exceeding limit:
```json
{
  "error": "Rate limit exceeded"
}
```

---

### Step 29: Error Scenarios Testing

#### Step 29.1: Daily Limit Testing (On-Duty)

Try creating multiple on-duty requests same day:

**POST** `{{base_url}}/api/v1/on-duty` (repeat)

Expected after first request:
```json
{
  "error": "Daily limit exceeded: You can only submit one on-duty request per day",
  "code": "DAILY_LIMIT_EXCEEDED"
}
```

#### Step 25.2: File Size Limit Testing

**POST** `{{base_url}}/api/v1/files/upload-url`

Body with large file:
```json
{
  "filename": "large-file.pdf",
  "category": "profile",
  "content_type": "application/pdf"
}
```

Expected (profile limit 5MB):
```json
{
  "error": "file size 10485760 bytes exceeds maximum allowed size 5242880 bytes"
}
```

#### Step 25.3: Invalid File Type Testing

**POST** `{{base_url}}/api/v1/files/upload-url`

Body:
```json
{
  "filename": "script.exe",
  "category": "documents",
  "content_type": "application/x-executable"
}
```

Expected:
```json
{
  "error": "file extension .exe is not allowed"
}
```

#### Step 25.4: GCS Access Testing

Test with invalid credentials or bucket access:

Expected errors:
- `failed to access bucket`: Bucket doesn't exist or no permissions
- `failed to generate signed URL`: Service account lacks proper permissions
- `file not found`: Attempting to download non-existent file

---

### Step 30: Token Lifecycle Testing

#### Short-lived Access Token (15 minutes)
1. Login and note `expires_at` timestamp
2. Use token for API calls
3. Wait 15+ minutes
4. Try API call - should get 401 Unauthorized
5. Use refresh token to get new access token

#### Long-lived Refresh Token (7 days)
1. Store refresh token from login
2. Use it to get new access tokens multiple times
3. After 7 days, refresh token expires
4. Must login again to get new refresh token

#### Test Script for Token Monitoring:
```javascript
// Add to login request
if (pm.response.code === 200) {
    const response = pm.response.json();
    const expiresAt = new Date(response.expires_at);
    const now = new Date();
    const minutesUntilExpiry = (expiresAt - now) / (1000 * 60);
    
    console.log(`Access token expires in ${minutesUntilExpiry.toFixed(1)} minutes`);
    console.log(`Expires at: ${response.expires_at}`);
    
    pm.environment.set("auth_token", response.access_token);
    pm.environment.set("refresh_token", response.refresh_token);
}
```

---

### Step 31: Testing Update APIs

#### Step 31.1: Update User Information
**PUT** `{{base_url}}/api/v1/users/{{student_id}}`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "email": "student.updated@acadsync.com",
  "full_name": "John Doe Updated",
  "role": "student",
  "department_id": {{department_id}},
  "section_id": {{section_id}},
  "year": 2
}
```

#### Step 31.2: Update Department
**PUT** `{{base_url}}/api/v1/departments/{{department_id}}`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "name": "Computer Science & Engineering"
}
```

#### Step 27.3: Update Subject
**PUT** `{{base_url}}/api/v1/subjects/{{subject_id}}`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "code": "CS101",
  "name": "Advanced Computer Science",
  "department_id": {{department_id}},
  "year": 1
}
```

#### Step 27.4: Update Leave Request
**PUT** `{{base_url}}/api/v1/leave-requests/{{leave_request_id}}`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "tutor_id": {{teacher_id}},
  "parent_contact": "9876543210",
  "reason": "Updated medical leave reason",
  "document_url": "{{file_key}}",
  "status": "pending",
  "start_date": "2024-01-20",
  "end_date": "2024-01-22"
}
```

#### Step 27.5: Update On-Duty Request
**PUT** `{{base_url}}/api/v1/on-duty/{{on_duty_id}}`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "tutor_id": {{teacher_id}},
  "hod_id": {{teacher_id}},
  "reason": "Updated emergency medical consultation",
  "start_date": "2024-01-15",
  "end_date": "2024-01-17"
}
```

#### Step 27.6: Update Substitution
**PUT** `{{base_url}}/api/v1/substitutions/{{substitution_id}}`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "period_id": {{period_id}},
  "absent_teacher_id": {{teacher_id}},
  "substitute_teacher_id": {{teacher_id}},
  "substitution_date": "2024-01-16"
}
```

---

### Step 32: Testing Delete APIs

#### Step 32.1: Delete Leave Request
**DELETE** `{{base_url}}/api/v1/leave-requests/{{leave_request_id}}`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected: 200 OK with success message

#### Step 32.2: Delete On-Duty Request
**DELETE** `{{base_url}}/api/v1/on-duty/{{on_duty_id}}`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected: 200 OK with success message

#### Step 32.3: Delete Substitution
**DELETE** `{{base_url}}/api/v1/substitutions/{{substitution_id}}`

Headers:
```
Authorization: Bearer {{auth_token}}
```

Expected: 200 OK with success message

#### Step 28.4: Delete Own Account (Self-Delete)
**DELETE** `{{base_url}}/api/v1/account`

Headers:
```
Authorization: Bearer {{auth_token}}
Content-Type: application/json
```

Body:
```json
{
  "password": "student123"
}
```

Expected: 200 OK with success message

#### Step 28.5: Delete User (Admin Only)
**DELETE** `{{base_url}}/api/v1/users/{{user_id}}`

Headers:
```
Authorization: Bearer {{admin_token}}
```

Expected: 200 OK with success message

#### Step 28.6: Delete Department (Admin Only)
**DELETE** `{{base_url}}/api/v1/departments/{{department_id}}`

Headers:
```
Authorization: Bearer {{admin_token}}
```

Expected: 200 OK with success message

#### Step 28.7: Delete Subject (Admin Only)
**DELETE** `{{base_url}}/api/v1/subjects/{{subject_id}}`

Headers:
```
Authorization: Bearer {{admin_token}}
```

Expected: 200 OK with success message

---

### Step 33: Authorization Testing for Update/Delete APIs

#### Step 33.1: Student Authorization Tests
Test that students can only update/delete their own requests:

1. **Valid**: Student updates their own leave request
2. **Invalid**: Student tries to update another student's leave request (should get 403 Forbidden)
3. **Invalid**: Student tries to delete admin-only resources (should get 403 Forbidden)

#### Step 33.2: Teacher Authorization Tests
Test that teachers can update/delete requests they're assigned to:

1. **Valid**: Teacher updates leave request they're assigned as tutor
2. **Valid**: Teacher updates substitution they're involved in
3. **Invalid**: Teacher tries to update unassigned requests (should get 403 Forbidden)

#### Step 29.3: Admin Authorization Tests
Test that admins can update/delete any resource:

1. **Valid**: Admin updates any user, department, subject
2. **Valid**: Admin deletes any request or resource
3. **Valid**: Admin performs all CRUD operations

---

## 📊 Testing Summary

After completing all steps, you should have tested:

- ✅ Authentication & Authorization
- ✅ User Management (Admin, Teacher, Student)
- ✅ Department & Section Management
- ✅ Subject Management
- ✅ Day Order Management
- ✅ Period Management
- ✅ Substitution Workflow
- ✅ On-Duty Request Workflow
- ✅ Leave Request Workflow
- ✅ **Update APIs for all entities**
- ✅ **Delete APIs for all entities**
- ✅ **Self-delete account functionality**
- ✅ **Role-based authorization for updates/deletes**
- ✅ **Google Cloud Storage File Upload/Download System**
- ✅ WebSocket Real-time Communication
- ✅ Rate Limiting
- ✅ Error Handling
- ✅ Token Lifecycle Management
- ✅ **GCS Integration Testing**

## 🔧 Troubleshooting

### Common Issues:

1. **401 Unauthorized**: Check if access token has expired, use refresh token
2. **403 Forbidden**: Ensure user has correct role permissions
3. **Rate Limit Exceeded**: Wait for rate limit window to reset
4. **File Upload Fails**: Check file size and type restrictions
5. **WebSocket Connection Fails**: Verify token is valid and properly formatted
6. **GCS Upload 403 SignatureDoesNotMatch**: 
   - Ensure Content-Type header in upload request matches exactly what was specified in upload URL generation
   - Use the exact upload URL returned from the API without modification
   - Make sure file is selected as "Binary" in Postman body
   - Verify GCS service account has proper permissions
7. **GCS Bucket Access Denied**:
   - Check if bucket exists and is accessible
   - Verify service account has `storage.admin` role
   - Ensure `GCS_CREDENTIALS_PATH` points to valid service account key
8. **File Download 404**:
   - Verify file was uploaded successfully
   - Check if file key is correct
   - Ensure file hasn't been deleted

### Environment Variables Check:

Ensure these variables are set in Postman:
- `base_url`
- `auth_token`
- `refresh_token`
- `admin_id`
- `student_id`
- `teacher_id`
- `department_id`
- `section_id`
- `subject_id`
- `day_order_id`
- `on_duty_id`
- `file_key`
- `upload_url`

### GCS-Specific Troubleshooting:

1. **Service Account Setup**:
   ```bash
   # Verify service account has correct permissions
   gcloud projects get-iam-policy YOUR_PROJECT_ID
   ```

2. **Bucket Permissions**:
   ```bash
   # Check bucket IAM permissions
   gsutil iam get gs://your-bucket-name
   ```

3. **Signed URL Generation**:
   - Ensure system clock is synchronized
   - Verify service account key is not expired
   - Check if bucket has uniform bucket-level access enabled

4. **File Upload Debugging**:
   ```bash
   # Test direct upload to GCS
   gsutil cp test-file.pdf gs://your-bucket-name/test/
   ```
