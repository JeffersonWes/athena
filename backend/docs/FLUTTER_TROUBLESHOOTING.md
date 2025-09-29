# 🔧 Flutter Integration Troubleshooting Guide

## 🚨 Common Issues and Solutions

### 1. "Failed to load departments: Unauthorized" Error

**Problem**: Flutter app shows "Unauthorized" error when loading departments during registration.

**Root Cause**: The `/api/v1/departments` endpoint requires authentication, but the registration form needs to load departments before the user is logged in.

#### ✅ Solution Options:

#### Option A: Create Public Departments Endpoint (Recommended)

Add a public endpoint that doesn't require authentication for registration purposes:

**Backend Changes Needed:**

1. **Add Public Route** in `cmd/server/main.go`:
```go
// Add this to the public routes section (before auth middleware)
r.Get("/api/v1/public/departments", departmentHandler.ListDepartmentsPublic)
```

2. **Add Public Handler Method** in `internal/handlers/department_handler.go`:
```go
// ListDepartmentsPublic retrieves departments for public use (registration)
func (h *DepartmentHandler) ListDepartmentsPublic(w http.ResponseWriter, r *http.Request) {
    departments, err := h.store.ListDepartments(r.Context(), db.ListDepartmentsParams{
        Limit:  100, // Get all departments for dropdown
        Offset: 0,
    })
    if err != nil {
        log.Printf("List departments public failed - Database error: %v", err)
        auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve departments")
        return
    }

    // Return simplified response for public use
    response := map[string]interface{}{
        "departments": departments,
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(response)
}
```

**Flutter Changes:**

Update your Flutter app to use the public endpoint:

```dart
// Change from:
// GET /api/v1/departments

// To:
// GET /api/v1/public/departments

Future<List<Department>> loadDepartments() async {
  final response = await http.get(
    Uri.parse('$baseUrl/api/v1/public/departments'),
    headers: {'Content-Type': 'application/json'},
    // No Authorization header needed
  );
  
  if (response.statusCode == 200) {
    final data = json.decode(response.body);
    return (data['departments'] as List)
        .map((dept) => Department.fromJson(dept))
        .toList();
  } else {
    throw Exception('Failed to load departments');
  }
}
```

#### Option B: Use Admin Token for Registration

**Backend Changes:**

1. **Create Registration Helper Endpoint**:
```go
// Add to public routes
r.Get("/api/v1/public/registration-data", departmentHandler.GetRegistrationData)
```

2. **Add Handler Method**:
```go
func (h *DepartmentHandler) GetRegistrationData(w http.ResponseWriter, r *http.Request) {
    // Get departments
    departments, err := h.store.ListDepartments(r.Context(), db.ListDepartmentsParams{
        Limit:  100,
        Offset: 0,
    })
    if err != nil {
        auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve registration data")
        return
    }

    response := map[string]interface{}{
        "departments": departments,
        // Can add sections, years, etc. here too
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(response)
}
```

### 2. Authentication Flow Issues

#### Problem: Token Management in Flutter

**Solution**: Implement proper token storage and refresh:

```dart
class AuthService {
  static const String _accessTokenKey = 'access_token';
  static const String _refreshTokenKey = 'refresh_token';
  
  // Store tokens securely
  Future<void> saveTokens(String accessToken, String refreshToken) async {
    final storage = FlutterSecureStorage();
    await storage.write(key: _accessTokenKey, value: accessToken);
    await storage.write(key: _refreshTokenKey, value: refreshToken);
  }
  
  // Get access token
  Future<String?> getAccessToken() async {
    final storage = FlutterSecureStorage();
    return await storage.read(key: _accessTokenKey);
  }
  
  // Auto-refresh on 401 errors
  Future<String?> refreshToken() async {
    final storage = FlutterSecureStorage();
    final refreshToken = await storage.read(key: _refreshTokenKey);
    
    if (refreshToken == null) return null;
    
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/auth/refresh'),
      headers: {'Content-Type': 'application/json'},
      body: json.encode({'refresh_token': refreshToken}),
    );
    
    if (response.statusCode == 200) {
      final data = json.decode(response.body);
      await saveTokens(data['access_token'], data['refresh_token']);
      return data['access_token'];
    }
    
    return null;
  }
}
```

### 3. HTTP Client with Auto-Retry

**Problem**: Manual token refresh handling

**Solution**: Create an HTTP client that handles auth automatically:

```dart
class ApiClient {
  final String baseUrl;
  final AuthService authService;
  
  ApiClient(this.baseUrl, this.authService);
  
  Future<http.Response> authenticatedRequest(
    String method,
    String endpoint, {
    Map<String, String>? headers,
    String? body,
  }) async {
    headers ??= {};
    headers['Content-Type'] = 'application/json';
    
    // Add auth token
    final token = await authService.getAccessToken();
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
        response = await http.delete(uri, headers: headers);
        break;
    }
    
    // Handle 401 - try to refresh token
    if (response.statusCode == 401) {
      final newToken = await authService.refreshToken();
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
          // ... other methods
        }
      }
    }
    
    return response;
  }
}
```

### 4. Registration Form Data Loading

**Complete Registration Setup:**

```dart
class RegistrationScreen extends StatefulWidget {
  @override
  _RegistrationScreenState createState() => _RegistrationScreenState();
}

class _RegistrationScreenState extends State<RegistrationScreen> {
  List<Department> departments = [];
  List<Section> sections = [];
  bool isLoading = true;
  String? selectedDepartmentId;
  int? selectedYear;
  
  @override
  void initState() {
    super.initState();
    loadRegistrationData();
  }
  
  Future<void> loadRegistrationData() async {
    try {
      // Use public endpoint
      final response = await http.get(
        Uri.parse('$baseUrl/api/v1/public/departments'),
        headers: {'Content-Type': 'application/json'},
      );
      
      if (response.statusCode == 200) {
        final data = json.decode(response.body);
        setState(() {
          departments = (data['departments'] as List)
              .map((dept) => Department.fromJson(dept))
              .toList();
          isLoading = false;
        });
      } else {
        throw Exception('Failed to load departments');
      }
    } catch (e) {
      setState(() {
        isLoading = false;
      });
      // Show error to user
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Failed to load registration data: $e')),
      );
    }
  }
  
  Future<void> loadSections() async {
    if (selectedDepartmentId == null || selectedYear == null) return;
    
    try {
      // This might need auth - handle accordingly
      final response = await apiClient.authenticatedRequest(
        'GET',
        '/api/v1/sections?department_id=$selectedDepartmentId&year=$selectedYear',
      );
      
      if (response.statusCode == 200) {
        final data = json.decode(response.body);
        setState(() {
          sections = (data['sections'] as List)
              .map((section) => Section.fromJson(section))
              .toList();
        });
      }
    } catch (e) {
      print('Failed to load sections: $e');
    }
  }
}
```

### 5. Error Handling Best Practices

**Comprehensive Error Handler:**

```dart
class ApiException implements Exception {
  final int statusCode;
  final String message;
  
  ApiException(this.statusCode, this.message);
  
  factory ApiException.fromResponse(http.Response response) {
    final data = json.decode(response.body);
    return ApiException(
      response.statusCode,
      data['error'] ?? 'Unknown error occurred',
    );
  }
}

Future<T> handleApiResponse<T>(
  Future<http.Response> request,
  T Function(Map<String, dynamic>) parser,
) async {
  try {
    final response = await request;
    
    switch (response.statusCode) {
      case 200:
      case 201:
        final data = json.decode(response.body);
        return parser(data);
        
      case 400:
        throw ApiException.fromResponse(response);
        
      case 401:
        // Handle unauthorized - redirect to login
        throw ApiException(401, 'Please login again');
        
      case 403:
        throw ApiException(403, 'Access denied');
        
      case 404:
        throw ApiException(404, 'Resource not found');
        
      case 409:
        throw ApiException.fromResponse(response);
        
      case 410:
        throw ApiException(410, 'Resource has been deleted');
        
      case 429:
        throw ApiException(429, 'Too many requests. Please try again later');
        
      default:
        throw ApiException(response.statusCode, 'Server error occurred');
    }
  } catch (e) {
    if (e is ApiException) rethrow;
    throw ApiException(0, 'Network error: $e');
  }
}
```

## 🎯 Quick Fix for Your Current Issue

**Immediate Solution** for the departments loading error:

1. **Backend**: Add this route to your public routes section:
```go
r.Get("/api/v1/public/departments", departmentHandler.ListDepartmentsPublic)
```

2. **Flutter**: Change your API call from:
```dart
GET /api/v1/departments  // Requires auth
```
to:
```dart
GET /api/v1/public/departments  // No auth required
```

This will resolve the "Unauthorized" error and allow users to see departments during registration.

## 📱 Testing Your Fixes

1. **Test Public Endpoint**:
```bash
curl http://localhost:8080/api/v1/public/departments
```

2. **Test Flutter Registration**:
   - Open registration screen
   - Verify departments load without errors
   - Complete registration flow

3. **Test Authentication Flow**:
   - Login with created account
   - Verify token storage and refresh
   - Test authenticated endpoints

## 🔗 Related Documentation

- [Flutter API Reference](FLUTTER_API_REFERENCE.md) - Complete API documentation
- [Security Features](SECURITY_FEATURES.md) - Authentication and security details
- [Testing Guide](TESTING_GUIDE.md) - Backend testing instructions
