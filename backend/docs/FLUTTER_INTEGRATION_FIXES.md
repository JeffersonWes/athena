# Flutter Integration Fixes

## Issues Identified and Fixed

### Issue 1: 403 Forbidden on GET /api/v1/users/{id}

**Problem:**
```
403 http://localhost:8080/api/v1/users/1ee7958b-4d6a-4017-a2f6-add5138a2f19
Data: {error: Insufficient permissions}
```

**Root Cause:**
The `GET /api/v1/users/{id}` endpoint was inside an admin-only route group, preventing regular users from fetching user information needed for the file uploader name provider.

**Fix Applied:**
Moved `GET /api/v1/users/{id}` outside the admin-only group so any authenticated user can access it. This is necessary for:
- File uploader name resolution (`fileUploaderNameProvider`)
- Displaying user information in file listings
- General user profile viewing

**Code Change in `/cmd/server/main.go`:**
```go
// Before: All routes required admin role
r.Route("/users", func(r chi.Router) {
    r.Use(custommiddleware.RequireRole("admin"))
    r.Get("/{id}", userHandler.GetUser)  // ❌ Admin only
    // ... other routes
})

// After: User info endpoint is public (authenticated users only)
r.Route("/users", func(r chi.Router) {
    // Public user info endpoint (for file uploader names, etc.)
    r.Get("/{id}", userHandler.GetUser)  // ✅ Any authenticated user
    
    // Admin-only routes
    r.Group(func(r chi.Router) {
        r.Use(custommiddleware.RequireRole("admin"))
        r.Get("/", userHandler.ListUsers)
        // ... other admin routes
    })
})
```

### Issue 2: WebSocket Pong Message Type Error

**Problem:**
```
WebSocket: Error parsing message: type 'Null' is not a subtype of type 'Map<String, dynamic>' in type cast
Message was: {"type":"pong","title":"","message":"pong","timestamp":"2025-09-30T09:12:44.807724209Z"}
```

**Root Cause:**
The Flutter WebSocket client expects all messages to have a `data` field that is a `Map<String, dynamic>`. The pong response was sending `data: null`, which caused a type cast error when Flutter tried to parse it.

**Fix Applied:**
Changed the pong response to include an empty map for the `data` field instead of `null`.

**Code Change in `/internal/service/websocket_service.go`:**
```go
// Before: data field was omitted (null)
response := NotificationMessage{
    Type:      "pong",
    Message:   "pong",
    Timestamp: time.Now(),
}

// After: data field is an empty map
response := NotificationMessage{
    Type:      "pong",
    Message:   "pong",
    Data:      map[string]interface{}{}, // Empty map instead of nil
    Timestamp: time.Now(),
}
```

## Testing

After applying these fixes, the following should work:

### Test User Endpoint
```bash
# Any authenticated user should be able to access user info
curl -H "Authorization: Bearer <token>" \
  http://localhost:8080/api/v1/users/1ee7958b-4d6a-4017-a2f6-add5138a2f19

# Expected: 200 OK with user data
# {
#   "id": "1ee7958b-4d6a-4017-a2f6-add5138a2f19",
#   "full_name": "John Doe",
#   "email": "john@example.com",
#   ...
# }
```

### Test WebSocket Pong
```javascript
// Flutter should now successfully parse pong messages
// Expected message structure:
{
  "type": "pong",
  "title": "",
  "message": "pong",
  "data": {},  // Empty map, not null
  "timestamp": "2025-09-30T09:12:44.807724209Z"
}
```

## Impact

### User Endpoint Fix
- ✅ File uploader names will now display correctly in the Flutter app
- ✅ `fileUploaderNameProvider` will work without errors
- ✅ Users can view other users' public profile information
- ✅ No security issue: endpoint still requires authentication, just not admin role

### WebSocket Fix
- ✅ WebSocket ping/pong keepalive will work without errors
- ✅ No more type cast exceptions in Flutter logs
- ✅ Consistent message structure across all WebSocket messages

## Security Considerations

**User Endpoint Access:**
- Still requires authentication (JWT token)
- Returns only basic user information (no sensitive data like password hashes)
- Password hash is explicitly removed before sending response
- Appropriate for public profile viewing and file metadata

## Deployment

Both fixes have been applied and the server has been rebuilt successfully:
```bash
go build -o bin/server cmd/server/main.go
# Exit code: 0 ✅
```

Restart the server to apply changes:
```bash
make dev
# or
./bin/server
```
