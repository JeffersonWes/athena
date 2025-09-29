# 🗄️ Database Migrations for Missing Features

**Date**: 2025-09-30  
**Status**: ✅ **READY TO APPLY**

---

## 📋 Overview

This document describes the database migrations created to support the previously placeholder endpoints:
1. **File Sharing** - Share files between users
2. **Substitution Approval** - Approve/reject substitution requests

---

## 🆕 Migration 000004: File Sharing

### Purpose
Enable users to share files with other users with read/write permissions.

### Files Created
- `db/migration/000004_add_file_sharing.up.sql`
- `db/migration/000004_add_file_sharing.down.sql`
- `db/query/file_shares.sql`

### Schema Changes

#### New Table: `file_shares`
```sql
CREATE TABLE file_shares (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    file_key VARCHAR(500) NOT NULL,
    owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    shared_with_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    permission VARCHAR(20) NOT NULL DEFAULT 'read',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    CONSTRAINT valid_permission CHECK (permission IN ('read', 'write')),
    CONSTRAINT no_self_share CHECK (owner_id != shared_with_id)
);
```

#### Indexes Created
- `idx_file_shares_owner` - Fast lookup by owner
- `idx_file_shares_shared_with` - Fast lookup by recipient
- `idx_file_shares_file_key` - Fast lookup by file
- `idx_file_shares_unique` - Prevent duplicate shares

### SQL Queries Added (12 queries)
1. **CreateFileShare** - Share a file
2. **GetFileShare** - Get share by ID
3. **GetFileShareByKey** - Get specific share
4. **ListFileSharesByOwner** - List files I've shared
5. **ListFileSharesWithUser** - List files shared with me
6. **ListFileSharesForFile** - List all shares for a file
7. **UpdateFileSharePermission** - Change permission
8. **DeleteFileShare** - Remove share by ID
9. **DeleteFileShareByKey** - Remove specific share
10. **CountFileSharesByOwner** - Count shares by owner
11. **CountFileSharesWithUser** - Count shares with user

### Features
✅ Read/write permissions  
✅ Prevent self-sharing  
✅ Cascade delete when user deleted  
✅ Soft delete support  
✅ Unique constraint per file/owner/recipient  

---

## 🆕 Migration 000005: Substitution Status

### Purpose
Add approval workflow for substitution requests with status tracking.

### Files Created
- `db/migration/000005_add_substitution_status.up.sql`
- `db/migration/000005_add_substitution_status.down.sql`
- Updated `db/query/substitutions.sql` (4 new queries)

### Schema Changes

#### Modified Table: `substitutions`
```sql
ALTER TABLE substitutions 
ADD COLUMN status VARCHAR(20) NOT NULL DEFAULT 'pending',
ADD COLUMN approved_by UUID REFERENCES users(id),
ADD COLUMN rejected_by UUID REFERENCES users(id),
ADD COLUMN rejection_reason TEXT,
ADD COLUMN status_updated_at TIMESTAMPTZ;
```

#### Constraints Added
- `valid_substitution_status` - Status must be 'pending', 'approved', or 'rejected'
- `status_consistency` - Ensures only one of approved_by/rejected_by is set

#### Index Created
- `idx_substitutions_status` - Fast status queries

### SQL Queries Added (4 queries)
1. **ApproveSubstitution** - Approve with approver ID
2. **RejectSubstitution** - Reject with reason
3. **GetSubstitutionsByStatus** - Filter by status
4. **CountSubstitutionsByStatus** - Count by status

### Features
✅ Three-state workflow (pending/approved/rejected)  
✅ Track who approved/rejected  
✅ Rejection reason required  
✅ Timestamp of status change  
✅ Data consistency constraints  

---

## 📂 File Structure

```
db/
├── migration/
│   ├── 000004_add_file_sharing.up.sql          ✅ NEW
│   ├── 000004_add_file_sharing.down.sql        ✅ NEW
│   ├── 000005_add_substitution_status.up.sql   ✅ NEW
│   └── 000005_add_substitution_status.down.sql ✅ NEW
└── query/
    ├── file_shares.sql                          ✅ NEW (12 queries)
    └── substitutions.sql                        ✅ UPDATED (+4 queries)
```

---

## 🚀 How to Apply Migrations

### Step 1: Run Migrations
```bash
# Navigate to backend directory
cd /Users/jefferson/Developer/ProjectAcadSync/athena/backend

# Run migrations
make migrateup

# Or manually:
migrate -path db/migration -database "postgresql://user:pass@localhost:5432/dbname?sslmode=disable" up
```

### Step 2: Generate SQLC Code
```bash
# Generate Go code from SQL queries
make sqlc

# Or manually:
sqlc generate
```

This will generate:
- `db/sqlc/file_shares.sql.go` - File sharing queries
- Update `db/sqlc/substitutions.sql.go` - Add approval queries
- Update `db/sqlc/models.go` - Add FileShare model, update Substitution model

### Step 3: Update Handlers (After SQLC Generation)

#### File Handler Updates Needed
```go
// In internal/handlers/file_handler.go

// ListSharedFiles - After SQLC generation
func (h *FileHandler) ListSharedFiles(w http.ResponseWriter, r *http.Request) {
    claims, _ := r.Context().Value("user").(*auth.PasetoClaims)
    
    // Use generated query
    shares, err := h.repo.GetQueries().ListFileSharesWithUser(r.Context(), 
        db.ListFileSharesWithUserParams{
            SharedWithID: claims.UserID,
            Limit: 100,
            Offset: 0,
        })
    
    // Convert shares to file list and generate download URLs
    // ... implementation
}

// ShareFile - After SQLC generation
func (h *FileHandler) ShareFile(w http.ResponseWriter, r *http.Request) {
    claims, _ := r.Context().Value("user").(*auth.PasetoClaims)
    
    // Parse request...
    shareWithID, _ := uuid.Parse(req.ShareWithUserID)
    
    // Create share
    share, err := h.repo.GetQueries().CreateFileShare(r.Context(),
        db.CreateFileShareParams{
            FileKey: fileID,
            OwnerID: claims.UserID,
            SharedWithID: shareWithID,
            Permission: req.Permission,
        })
    
    // Return share details
    // ... implementation
}
```

#### Substitution Handler Updates Needed
```go
// In internal/handlers/substitution_handler.go

// ApproveSubstitution - After SQLC generation
func (h *SubstitutionHandler) ApproveSubstitution(w http.ResponseWriter, r *http.Request) {
    id, _ := uuid.Parse(chi.URLParam(r, "id"))
    userID, _ := auth.GetUserIDFromContext(r.Context())
    
    // Use generated query
    substitution, err := h.service.ApproveSubstitution(r.Context(),
        db.ApproveSubstitutionParams{
            ID: id,
            ApprovedBy: userID,
        })
    
    // Return updated substitution
    // ... implementation
}

// RejectSubstitution - After SQLC generation
func (h *SubstitutionHandler) RejectSubstitution(w http.ResponseWriter, r *http.Request) {
    id, _ := uuid.Parse(chi.URLParam(r, "id"))
    userID, _ := auth.GetUserIDFromContext(r.Context())
    
    // Parse request for reason...
    
    // Use generated query
    substitution, err := h.service.RejectSubstitution(r.Context(),
        db.RejectSubstitutionParams{
            ID: id,
            RejectedBy: userID,
            RejectionReason: req.Reason,
        })
    
    // Return updated substitution
    // ... implementation
}
```

---

## 🧪 Testing After Migration

### Test File Sharing
```bash
# Share a file
curl -X POST http://localhost:8080/api/v1/files/documents/user-uuid/file.pdf/share \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "share_with_user_id": "recipient-uuid",
    "permission": "read"
  }'

# List shared files
curl http://localhost:8080/api/v1/files/shared \
  -H "Authorization: Bearer $TOKEN"

# List my files
curl http://localhost:8080/api/v1/files/my \
  -H "Authorization: Bearer $TOKEN"
```

### Test Substitution Approval
```bash
# Approve substitution
curl -X PUT http://localhost:8080/api/v1/substitutions/{id}/approve \
  -H "Authorization: Bearer $TEACHER_TOKEN"

# Reject substitution
curl -X PUT http://localhost:8080/api/v1/substitutions/{id}/reject \
  -H "Authorization: Bearer $TEACHER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "reason": "Insufficient notice provided"
  }'

# Get substitutions by status
curl "http://localhost:8080/api/v1/substitutions?status=pending" \
  -H "Authorization: Bearer $TOKEN"
```

---

## 📊 Database Schema Diagram

### File Sharing Relationships
```
users ──┐
        ├──> file_shares (owner_id)
        └──> file_shares (shared_with_id)
```

### Substitution Status Relationships
```
substitutions ──┬──> users (approved_by)
                └──> users (rejected_by)
```

---

## ⚠️ Important Notes

### Before Migration
1. **Backup Database**: Always backup before running migrations
2. **Test Environment**: Test in dev/staging first
3. **Check Dependencies**: Ensure PostgreSQL UUID extension is enabled

### After Migration
1. **Run SQLC**: Must regenerate code after migration
2. **Update Handlers**: Replace placeholder implementations
3. **Test Thoroughly**: Test all file sharing and approval flows
4. **Update Documentation**: Update API docs with new features

### Rollback
If needed, rollback migrations:
```bash
make migratedown

# Or manually:
migrate -path db/migration -database "..." down 2
```

---

## 🎯 Implementation Checklist

- [x] Create file_shares migration
- [x] Create substitution_status migration
- [x] Add file_shares SQL queries
- [x] Add substitution approval SQL queries
- [ ] Run `make migrateup`
- [ ] Run `make sqlc`
- [ ] Update file_handler.go with database calls
- [ ] Update substitution_handler.go with database calls
- [ ] Test file sharing endpoints
- [ ] Test substitution approval endpoints
- [ ] Update API documentation
- [ ] Deploy to production

---

## 📝 Migration Commands Reference

```bash
# Apply all pending migrations
make migrateup

# Rollback last migration
make migratedown

# Check migration status
migrate -path db/migration -database "..." version

# Force specific version
migrate -path db/migration -database "..." force VERSION

# Generate SQLC code
make sqlc

# Run tests
make test
```

---

## 🔗 Related Files

- **Migrations**: `db/migration/000004_*.sql`, `db/migration/000005_*.sql`
- **Queries**: `db/query/file_shares.sql`, `db/query/substitutions.sql`
- **Handlers**: `internal/handlers/file_handler.go`, `internal/handlers/substitution_handler.go`
- **Documentation**: `docs/MISSING_ENDPOINTS_IMPLEMENTATION.md`

---

**Created**: 2025-09-30  
**Status**: ✅ **MIGRATIONS READY - AWAITING DATABASE APPLICATION**  
**Next Step**: Run `make migrateup` and `make sqlc`
