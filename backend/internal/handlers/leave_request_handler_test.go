package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
)

type mockLeaveRequestService struct {
	createParams db.CreateLeaveRequestParams
	createResult db.LeaveRequest
	createErr    error

	deleteID     uuid.UUID
	deleteUserID uuid.UUID
	deleteRole   string
	deleteErr    error
}

func (m *mockLeaveRequestService) CreateLeaveRequest(ctx context.Context, params db.CreateLeaveRequestParams) (db.LeaveRequest, error) {
	m.createParams = params
	return m.createResult, m.createErr
}

func (m *mockLeaveRequestService) UpdateLeaveRequestStatus(ctx context.Context, requestID uuid.UUID, status string, userID uuid.UUID, userRole string) (db.LeaveRequest, error) {
	return db.LeaveRequest{}, nil
}

func (m *mockLeaveRequestService) UpdateLeaveRequest(ctx context.Context, params db.UpdateLeaveRequestParams, userID uuid.UUID, userRole string) (db.LeaveRequest, error) {
	return db.LeaveRequest{}, nil
}

func (m *mockLeaveRequestService) ListLeaveRequestsByStudent(ctx context.Context, studentID uuid.UUID, limit, offset int32) ([]db.LeaveRequest, error) {
	return nil, nil
}

func (m *mockLeaveRequestService) ListAllLeaveRequests(ctx context.Context, limit, offset int32) ([]db.LeaveRequest, error) {
	return nil, nil
}

func (m *mockLeaveRequestService) DeleteLeaveRequest(ctx context.Context, requestID uuid.UUID, userID uuid.UUID, userRole string) error {
	m.deleteID = requestID
	m.deleteUserID = userID
	m.deleteRole = userRole
	return m.deleteErr
}

func TestLeaveRequestHandler_CreateLeaveRequest_Success(t *testing.T) {
	svc := &mockLeaveRequestService{}
	handler := NewLeaveRequestHandler(svc)

	userID := uuid.New()
	tutorID := uuid.New()

	payload := map[string]string{
		"tutor_id":       tutorID.String(),
		"parent_contact": "+123456789",
		"reason":         "Medical",
		"document_url":   "https://example.com/doc.pdf",
		"start_date":     "2025-01-01",
		"end_date":       "2025-01-02",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/leave-requests", bytes.NewReader(body))
	ctx := context.WithValue(req.Context(), "user", &auth.PasetoClaims{UserID: userID})
	req = req.WithContext(ctx)

	expectedResult := db.LeaveRequest{
		ID:        uuid.New(),
		StudentID: userID,
		TutorID:   tutorID,
		Status:    pgtype.Text{String: "pending", Valid: true},
		StartDate: pgtype.Date{Time: time.Now(), Valid: true},
		EndDate:   pgtype.Date{Time: time.Now().Add(24 * time.Hour), Valid: true},
	}
	svc.createResult = expectedResult

	rr := httptest.NewRecorder()
	handler.CreateLeaveRequest(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rr.Code)
	}

	if svc.createParams.StudentID != userID {
		t.Fatalf("expected student ID %s, got %s", userID, svc.createParams.StudentID)
	}

	var resp db.LeaveRequest
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.ID != expectedResult.ID {
		t.Fatalf("expected response ID %s, got %s", expectedResult.ID, resp.ID)
	}
}

func TestLeaveRequestHandler_CreateLeaveRequest_InvalidDates(t *testing.T) {
	svc := &mockLeaveRequestService{}
	handler := NewLeaveRequestHandler(svc)

	userID := uuid.New()
	tutorID := uuid.New()

	payload := map[string]string{
		"tutor_id":       tutorID.String(),
		"parent_contact": "+123456789",
		"reason":         "Medical",
		"document_url":   "https://example.com/doc.pdf",
		"start_date":     "2025-02-02",
		"end_date":       "2025-02-01",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/leave-requests", bytes.NewReader(body))
	ctx := context.WithValue(req.Context(), "user", &auth.PasetoClaims{UserID: userID})
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.CreateLeaveRequest(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestLeaveRequestHandler_DeleteLeaveRequest_Success(t *testing.T) {
	svc := &mockLeaveRequestService{}
	handler := NewLeaveRequestHandler(svc)

	requestID := uuid.New()
	userID := uuid.New()

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/leave-requests/"+requestID.String(), nil)
	ctx := context.WithValue(req.Context(), "user", &auth.PasetoClaims{UserID: userID, Role: "student"})
	req = req.WithContext(ctx)
	
	// Set URL parameter for chi router
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", requestID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	rr := httptest.NewRecorder()
	handler.DeleteLeaveRequest(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	if svc.deleteID != requestID {
		t.Fatalf("expected delete ID %s, got %s", requestID, svc.deleteID)
	}
	if svc.deleteUserID != userID {
		t.Fatalf("expected delete user ID %s, got %s", userID, svc.deleteUserID)
	}
	if svc.deleteRole != "student" {
		t.Fatalf("expected delete role student, got %s", svc.deleteRole)
	}
}
