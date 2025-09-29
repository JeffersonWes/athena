package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/repository"
)

type LeaveRequestService struct {
	repo *repository.Repository
}

func NewLeaveRequestService(repo *repository.Repository) *LeaveRequestService {
	return &LeaveRequestService{
		repo: repo,
	}
}

// CreateLeaveRequest creates a new leave request
func (s *LeaveRequestService) CreateLeaveRequest(ctx context.Context, params db.CreateLeaveRequestParams) (db.LeaveRequest, error) {
	return s.repo.GetQueries().CreateLeaveRequest(ctx, params)
}

// UpdateLeaveRequestStatus updates the status of a leave request with authorization checks
func (s *LeaveRequestService) UpdateLeaveRequestStatus(ctx context.Context, requestID uuid.UUID, status string, userID uuid.UUID, userRole string) (db.LeaveRequest, error) {
	// Get the request to check authorization
	request, err := s.repo.GetQueries().GetLeaveRequest(ctx, requestID)
	if err != nil {
		return db.LeaveRequest{}, fmt.Errorf("failed to get request: %w", err)
	}

	// Check authorization based on role
	switch userRole {
	case "teacher":
		// Teachers can only update requests they are assigned to as tutor
		if request.TutorID != userID {
			return db.LeaveRequest{}, fmt.Errorf("unauthorized: teacher not assigned to this request")
		}
	case "admin":
		// Admins can update any request
	default:
		return db.LeaveRequest{}, fmt.Errorf("unauthorized: insufficient permissions")
	}

	// Validate status
	validStatuses := map[string]bool{
		"pending":  true,
		"approved": true,
		"rejected": true,
	}
	if !validStatuses[status] {
		return db.LeaveRequest{}, fmt.Errorf("invalid status: %s", status)
	}

	params := db.UpdateLeaveRequestStatusParams{
		ID:     requestID,
		Status: pgtype.Text{String: status, Valid: true},
	}

	return s.repo.GetQueries().UpdateLeaveRequestStatus(ctx, params)
}

// ListAllLeaveRequests lists all leave requests with pagination
func (s *LeaveRequestService) ListAllLeaveRequests(ctx context.Context, limit, offset int32) ([]db.LeaveRequest, error) {
	params := db.ListLeaveRequestsParams{
		Limit:  limit,
		Offset: offset,
	}
	return s.repo.GetQueries().ListLeaveRequests(ctx, params)
}

// ListLeaveRequestsByStudent lists leave requests for a specific student with pagination
func (s *LeaveRequestService) ListLeaveRequestsByStudent(ctx context.Context, studentID uuid.UUID, limit, offset int32) ([]db.LeaveRequest, error) {
	params := db.ListLeaveRequestsByStudentParams{
		StudentID: studentID,
		Limit:     limit,
		Offset:    offset,
	}
	return s.repo.GetQueries().ListLeaveRequestsByStudent(ctx, params)
}

// DeleteLeaveRequest deletes a leave request with authorization checks
func (s *LeaveRequestService) DeleteLeaveRequest(ctx context.Context, requestID uuid.UUID, userID uuid.UUID, userRole string) error {
	// Get the request to check authorization
	request, err := s.repo.GetQueries().GetLeaveRequest(ctx, requestID)
	if err != nil {
		return fmt.Errorf("failed to get request: %w", err)
	}

	if request.IsDeleted {
		return fmt.Errorf("request already deleted")
	}

	// Check authorization based on role
	switch userRole {
	case "student":
		// Students can only delete their own requests
		if request.StudentID != userID {
			return fmt.Errorf("unauthorized: students can only delete their own requests")
		}
	case "teacher":
		// Teachers can delete requests they are assigned to as tutor
		if request.TutorID != userID {
			return fmt.Errorf("unauthorized: teachers can only delete requests they are assigned to")
		}
	case "admin":
		// Admins can delete any request
	default:
		return fmt.Errorf("unauthorized: insufficient permissions")
	}

	// Delete the request
	if err := s.repo.GetQueries().DeleteLeaveRequest(ctx, requestID); err != nil {
		return fmt.Errorf("failed to delete leave request: %w", err)
	}

	return nil
}

// UpdateLeaveRequest updates a leave request with authorization checks
func (s *LeaveRequestService) UpdateLeaveRequest(ctx context.Context, params db.UpdateLeaveRequestParams, userID uuid.UUID, userRole string) (db.LeaveRequest, error) {
	// Get the request to check authorization
	request, err := s.repo.GetQueries().GetLeaveRequest(ctx, params.ID)
	if err != nil {
		return db.LeaveRequest{}, fmt.Errorf("failed to get leave request: %w", err)
	}

	// Check authorization based on role
	switch userRole {
	case "student":
		// Students can only update their own requests and only if status is pending
		if request.StudentID != userID {
			return db.LeaveRequest{}, fmt.Errorf("unauthorized: students can only update their own requests")
		}
		if request.Status.String != "pending" {
			return db.LeaveRequest{}, fmt.Errorf("cannot update request that is not in pending status")
		}
	case "teacher":
		// Teachers can update requests they are assigned to as tutor
		if request.TutorID != userID {
			return db.LeaveRequest{}, fmt.Errorf("unauthorized: teachers can only update requests they are assigned to")
		}
	case "admin":
		// Admins can update any request
	default:
		return db.LeaveRequest{}, fmt.Errorf("unauthorized: insufficient permissions")
	}

	return s.repo.GetQueries().UpdateLeaveRequest(ctx, params)
}
