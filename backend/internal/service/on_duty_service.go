package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/repository"
)

type OnDutyService struct {
	repo *repository.Repository
}

func NewOnDutyService(repo *repository.Repository) *OnDutyService {
	return &OnDutyService{
		repo: repo,
	}
}

// CreateOnDutyRequestWithValidation creates an on-duty request with daily limit validation
func (s *OnDutyService) CreateOnDutyRequestWithValidation(ctx context.Context, params db.CreateOnDutyRequestParams) (db.OnDutyRequest, error) {
	var request db.OnDutyRequest

	err := s.repo.WithTx(ctx, func(qtx *db.Queries) error {
		// Check daily limit (1 per student per day)
		count, err := qtx.CheckDailyOnDutyLimit(ctx, params.StudentID)
		if err != nil {
			return fmt.Errorf("failed to check daily limit: %w", err)
		}

		if count > 0 {
			return fmt.Errorf("daily limit exceeded: student can only submit 1 on-duty request per day")
		}

		// Create the request
		request, err = qtx.CreateOnDutyRequest(ctx, params)
		if err != nil {
			return fmt.Errorf("failed to create on-duty request: %w", err)
		}

		return nil
	})

	if err != nil {
		return db.OnDutyRequest{}, err
	}

	return request, nil
}

// ApproveByTutor approves an on-duty request by tutor
func (s *OnDutyService) ApproveByTutor(ctx context.Context, requestID uuid.UUID, tutorID uuid.UUID) (db.OnDutyRequest, error) {
	// Verify the tutor is authorized for this request
	request, err := s.repo.GetQueries().GetOnDutyRequest(ctx, requestID)
	if err != nil {
		return db.OnDutyRequest{}, fmt.Errorf("failed to get request: %w", err)
	}

	if request.TutorID != tutorID {
		return db.OnDutyRequest{}, fmt.Errorf("unauthorized: tutor not assigned to this request")
	}

	if request.Status.String != "pending" {
		return db.OnDutyRequest{}, fmt.Errorf("request is not in pending state")
	}

	params := db.UpdateOnDutyRequestStatusParams{
		ID:     requestID,
		Status: pgtype.Text{String: "tutor_approved", Valid: true},
	}

	return s.repo.GetQueries().UpdateOnDutyRequestStatus(ctx, params)
}

// ApproveByHOD approves an on-duty request by HOD
func (s *OnDutyService) ApproveByHOD(ctx context.Context, requestID uuid.UUID, hodID uuid.UUID) (db.OnDutyRequest, error) {
	// Verify the HOD is authorized for this request
	request, err := s.repo.GetQueries().GetOnDutyRequest(ctx, requestID)
	if err != nil {
		return db.OnDutyRequest{}, fmt.Errorf("failed to get request: %w", err)
	}

	if request.HodID != hodID {
		return db.OnDutyRequest{}, fmt.Errorf("unauthorized: HOD not assigned to this request")
	}

	if request.Status.String != "tutor_approved" {
		return db.OnDutyRequest{}, fmt.Errorf("request must be tutor approved first")
	}

	params := db.UpdateOnDutyRequestStatusParams{
		ID:     requestID,
		Status: pgtype.Text{String: "hod_approved", Valid: true},
	}

	return s.repo.GetQueries().UpdateOnDutyRequestStatus(ctx, params)
}

// RejectRequest rejects an on-duty request
func (s *OnDutyService) RejectRequest(ctx context.Context, requestID uuid.UUID, userID uuid.UUID, userRole string) (db.OnDutyRequest, error) {
	// Verify authorization based on role
	request, err := s.repo.GetQueries().GetOnDutyRequest(ctx, requestID)
	if err != nil {
		return db.OnDutyRequest{}, fmt.Errorf("failed to get request: %w", err)
	}

	switch userRole {
	case "teacher":
		if request.TutorID != userID && request.HodID != userID {
			return db.OnDutyRequest{}, fmt.Errorf("unauthorized: teacher not assigned to this request")
		}
	case "admin":
		// Admins can reject any request
	default:
		return db.OnDutyRequest{}, fmt.Errorf("unauthorized: insufficient permissions")
	}

	params := db.UpdateOnDutyRequestStatusParams{
		ID:     requestID,
		Status: pgtype.Text{String: "rejected", Valid: true},
	}

	return s.repo.GetQueries().UpdateOnDutyRequestStatus(ctx, params)
}

// ListAllOnDutyRequests lists all on-duty requests with pagination
func (s *OnDutyService) ListAllOnDutyRequests(ctx context.Context, limit, offset int32) ([]db.OnDutyRequest, error) {
	params := db.ListOnDutyRequestsParams{
		Limit:  limit,
		Offset: offset,
	}
	return s.repo.GetQueries().ListOnDutyRequests(ctx, params)
}

// ListOnDutyRequestsByStudent lists on-duty requests for a specific student with pagination
func (s *OnDutyService) ListOnDutyRequestsByStudent(ctx context.Context, studentID uuid.UUID, limit, offset int32) ([]db.OnDutyRequest, error) {
	params := db.ListOnDutyRequestsByStudentParams{
		StudentID: studentID,
		Limit:     limit,
		Offset:    offset,
	}
	return s.repo.GetQueries().ListOnDutyRequestsByStudent(ctx, params)
}

// DeleteOnDutyRequest deletes an on-duty request with authorization checks
func (s *OnDutyService) DeleteOnDutyRequest(ctx context.Context, requestID uuid.UUID, userID uuid.UUID, userRole string) error {
	// Get the request to check authorization
	request, err := s.repo.GetQueries().GetOnDutyRequest(ctx, requestID)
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
		// Teachers can delete requests they are assigned to (as tutor or HOD)
		if request.TutorID != userID && request.HodID != userID {
			return fmt.Errorf("unauthorized: teachers can only delete requests they are assigned to")
		}
	case "admin":
		// Admins can delete any request
	default:
		return fmt.Errorf("unauthorized: insufficient permissions")
	}

	// Delete the request
	if err := s.repo.GetQueries().DeleteOnDutyRequest(ctx, requestID); err != nil {
		return fmt.Errorf("failed to delete on-duty request: %w", err)
	}

	return nil
}

// UpdateOnDutyRequest updates an on-duty request with authorization checks
func (s *OnDutyService) UpdateOnDutyRequest(ctx context.Context, updateParams db.UpdateOnDutyRequestParams, userID uuid.UUID, userRole string) (db.OnDutyRequest, error) {
	// Get the request to check authorization
	request, err := s.repo.GetQueries().GetOnDutyRequest(ctx, updateParams.ID)
	if err != nil {
		return db.OnDutyRequest{}, fmt.Errorf("failed to get request: %w", err)
	}

	// Check authorization based on role
	switch userRole {
	case "student":
		// Students can only update their own requests and only if status is pending
		if request.StudentID != userID {
			return db.OnDutyRequest{}, fmt.Errorf("unauthorized: students can only update their own requests")
		}
		if request.Status.String != "pending" {
			return db.OnDutyRequest{}, fmt.Errorf("cannot update request that is not in pending status")
		}
	case "teacher":
		// Teachers can update requests they are assigned to (as tutor or HOD)
		if request.TutorID != userID && request.HodID != userID {
			return db.OnDutyRequest{}, fmt.Errorf("unauthorized: teachers can only update requests they are assigned to")
		}
	case "admin":
		// Admins can update any request
	default:
		return db.OnDutyRequest{}, fmt.Errorf("unauthorized: insufficient permissions")
	}

	params := db.UpdateOnDutyRequestParams{
		ID:          updateParams.ID,
		TutorID:     updateParams.TutorID,
		HodID:       updateParams.HodID,
		DocumentUrl: updateParams.DocumentUrl,
		Reason:      updateParams.Reason,
		Status:      updateParams.Status,
		StartDate:   updateParams.StartDate,
		EndDate:     updateParams.EndDate,
	}

	return s.repo.GetQueries().UpdateOnDutyRequest(ctx, params)
}
