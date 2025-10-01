package models

// StandardResponse represents the standard API response format
type StandardResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// ListResponse represents a paginated list response
type ListResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Meta    *ListMeta   `json:"meta"`
}

// ListMeta contains pagination metadata
type ListMeta struct {
	Total  int64 `json:"total"`
	Limit  int32 `json:"limit"`
	Offset int32 `json:"offset"`
	Page   int32 `json:"page,omitempty"`
}

// MapResponse represents a single object response (matches frontend expectation)
type MapResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Message string      `json:"message,omitempty"`
}

// ListMapResponse represents a list response (matches frontend expectation)
type ListMapResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Meta    *ListMeta   `json:"meta,omitempty"`
}

// StatsResponse represents statistics response
type StatsResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
}

// BulkOperationResponse represents bulk operation results
type BulkOperationResponse struct {
	Success   bool        `json:"success"`
	Total     int         `json:"total"`
	Processed int         `json:"processed"`
	Failed    int         `json:"failed"`
	Errors    []string    `json:"errors,omitempty"`
	Data      interface{} `json:"data,omitempty"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
}

// AuthResponse represents authentication response (matches frontend expectation)
type AuthResponse struct {
	Success      bool        `json:"success"`
	Token        string      `json:"token"`
	RefreshToken string      `json:"refresh_token,omitempty"`
	User         interface{} `json:"user"`
}

// TokenResponse represents token refresh response
type TokenResponse struct {
	Success     bool   `json:"success"`
	AccessToken string `json:"access_token"`
}

// Helper functions to create standardized responses

// NewSuccessResponse creates a successful response
func NewSuccessResponse(data interface{}) *StandardResponse {
	return &StandardResponse{
		Success: true,
		Data:    data,
	}
}

// NewSuccessResponseWithMessage creates a successful response with message
func NewSuccessResponseWithMessage(data interface{}, message string) *StandardResponse {
	return &StandardResponse{
		Success: true,
		Data:    data,
		Message: message,
	}
}

// NewErrorResponse creates an error response
func NewErrorResponse(error string) *ErrorResponse {
	return &ErrorResponse{
		Success: false,
		Error:   error,
	}
}

// NewListResponse creates a paginated list response
func NewListResponse(data interface{}, meta *ListMeta) *ListResponse {
	return &ListResponse{
		Success: true,
		Data:    data,
		Meta:    meta,
	}
}

// NewMapResponse creates a single object response
func NewMapResponse(data interface{}) *MapResponse {
	return &MapResponse{
		Success: true,
		Data:    data,
	}
}

// NewMapResponseWithMessage creates a single object response with message
func NewMapResponseWithMessage(data interface{}, message string) *MapResponse {
	return &MapResponse{
		Success: true,
		Data:    data,
		Message: message,
	}
}

// NewStatsResponse creates a statistics response
func NewStatsResponse(data interface{}) *StatsResponse {
	return &StatsResponse{
		Success: true,
		Data:    data,
	}
}

// NewBulkOperationResponse creates a bulk operation response
func NewBulkOperationResponse(total, processed, failed int, data interface{}, errors []string) *BulkOperationResponse {
	return &BulkOperationResponse{
		Success:   failed == 0,
		Total:     total,
		Processed: processed,
		Failed:    failed,
		Errors:    errors,
		Data:      data,
	}
}

// NewAuthResponse creates an authentication response
func NewAuthResponse(token, refreshToken string, user interface{}) *AuthResponse {
	return &AuthResponse{
		Success:      true,
		Token:        token,
		RefreshToken: refreshToken,
		User:         user,
	}
}

// NewTokenResponse creates a token refresh response
func NewTokenResponse(accessToken string) *TokenResponse {
	return &TokenResponse{
		Success:     true,
		AccessToken: accessToken,
	}
}
