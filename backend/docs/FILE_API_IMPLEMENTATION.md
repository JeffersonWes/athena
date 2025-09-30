# File API Implementation Summary

## Overview
Implemented complete file management system with database-backed metadata tracking and Google Cloud Storage integration.

## Database Schema

### Files Table
- **id**: UUID (primary key)
- **original_name**: VARCHAR(500) - Original filename
- **file_key**: VARCHAR(500) - GCS storage key (unique)
- **file_type**: VARCHAR(100) - MIME type
- **file_size**: BIGINT - File size in bytes
- **uploaded_by_id**: UUID - User who uploaded (FK to users)
- **uploaded_by_name**: VARCHAR(255) - Cached uploader name
- **visibility**: VARCHAR(20) - public|private|section|department
- **category**: VARCHAR(50) - documents|on_duty|substitution|profile|media
- **section_id**: UUID (nullable) - FK to sections
- **department_id**: UUID (nullable) - FK to departments
- **description**: TEXT (nullable)
- **created_at**: TIMESTAMPTZ
- **updated_at**: TIMESTAMPTZ
- **is_deleted**: BOOLEAN (soft delete)

### Indexes
- Full-text search on original_name and description
- Indexes on uploaded_by_id, visibility, category, section_id, department_id, file_type

## Implemented Endpoints

### 1. GET /api/v1/files
**Description**: Lists files uploaded by the current user  
**Query Parameters**:
- `limit` (optional, default: 50) - Pagination limit
- `offset` (optional, default: 0) - Pagination offset
- `category` (optional) - Filter by category

**Response**: Array of FileModel objects
```json
[
  {
    "id": "uuid",
    "original_name": "document.pdf",
    "file_key": "documents/user-id/timestamp-document.pdf",
    "file_type": "application/pdf",
    "file_size": 1024000,
    "uploaded_by_id": "uuid",
    "uploaded_by_name": "John Doe",
    "visibility": "private",
    "category": "documents",
    "section_id": "uuid",
    "department_id": "uuid",
    "description": "Important document",
    "created_at": "2025-09-30T14:00:00Z",
    "updated_at": "2025-09-30T14:00:00Z",
    "download_url": "https://storage.googleapis.com/..."
  }
]
```

### 2. GET /api/v1/files/shared
**Description**: Lists files shared with the current user  
**Query Parameters**:
- `limit` (optional, default: 50)
- `offset` (optional, default: 0)

**Response**: Array of FileModel objects (same structure as above)

### 3. GET /api/v1/files/search
**Description**: Search files with multiple filters  
**Query Parameters**:
- `q` (optional) - Full-text search term
- `type` (optional) - File type filter (e.g., "pdf", "image")
- `visibility` (optional) - public|private|section|department
- `section_id` (optional) - UUID to filter by section
- `department_id` (optional) - UUID to filter by department
- `category` (optional) - documents|media|etc
- `limit` (optional, default: 50)
- `offset` (optional, default: 0)

**Response**: Array of FileModel objects

**Permission Logic**:
- Users can see their own files
- Users can see public files
- Users can see section files if they belong to that section
- Users can see department files if they belong to that department

### 4. GET /api/v1/users/{id}
**Description**: Get user information by ID (used for fileUploaderNameProvider)  
**Path Parameters**:
- `id` - User UUID

**Response**: User object
```json
{
  "id": "uuid",
  "email": "user@example.com",
  "full_name": "John Doe",
  "role": "student",
  "department_id": "uuid",
  "section_id": "uuid",
  "year": 2,
  "created_at": "2025-09-30T14:00:00Z",
  "updated_at": "2025-09-30T14:00:00Z"
}
```

### 5. POST /api/v1/files/upload-url
**Description**: Generate pre-signed upload URL and create file metadata  
**Request Body**:
```json
{
  "filename": "document.pdf",
  "content_type": "application/pdf",
  "category": "documents",
  "visibility": "private",
  "section_id": "uuid",
  "department_id": "uuid",
  "description": "Optional description"
}
```

**Response**:
```json
{
  "upload_url": "https://storage.googleapis.com/...",
  "file_key": "documents/user-id/timestamp-document.pdf",
  "file_id": "uuid",
  "expires_at": "2025-09-30T15:00:00Z"
}
```

## Additional Existing Endpoints

- **GET /api/v1/files/download/{file-key}** - Generate download URL
- **GET /api/v1/files/my** - List user's files (legacy, similar to GET /files)
- **GET /api/v1/files/stats** - Get file storage statistics
- **POST /api/v1/files/{id}/share** - Share file with another user
- **DELETE /api/v1/files/{file-key}** - Delete file

## Migration Applied

Migration `000006_add_files_table` has been successfully applied to the database.

## SQLC Code Generation

All SQL queries have been generated into Go code at:
- `/db/sqlc/files.sql.go`
- `/db/sqlc/models.go` (File struct)

## Key Features

1. **Database-backed metadata**: All file information is stored in PostgreSQL
2. **Full-text search**: Search files by name and description
3. **Permission-based filtering**: Visibility controls (public, private, section, department)
4. **Cached uploader names**: Reduces need for joins when displaying file lists
5. **Soft deletes**: Files are marked as deleted, not physically removed
6. **Pre-signed URLs**: Secure direct upload/download to/from GCS
7. **Pagination support**: All list endpoints support limit/offset
8. **Category organization**: Files organized by category (documents, media, etc.)

## Flutter Integration

The Flutter app can now:
1. Call `GET /api/v1/files` to get complete FileModel with all metadata
2. Use `GET /api/v1/files/shared` to get shared files
3. Use `GET /api/v1/files/search` with filters for advanced search
4. Call `GET /api/v1/users/{id}` to get uploader name when needed
5. All responses use the FileModel structure expected by `FileModel.fromJson()`

## Testing

To test the endpoints:
```bash
# Start the server
make dev

# Test file listing
curl -H "Authorization: Bearer <token>" http://localhost:8080/api/v1/files

# Test search
curl -H "Authorization: Bearer <token>" "http://localhost:8080/api/v1/files/search?q=document&visibility=public"

# Test shared files
curl -H "Authorization: Bearer <token>" http://localhost:8080/api/v1/files/shared

# Test user lookup
curl -H "Authorization: Bearer <token>" http://localhost:8080/api/v1/users/<user-id>
```
