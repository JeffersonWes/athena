package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/repository"
)

type SubstitutionService struct {
	repo *repository.Repository
	nats *nats.Conn
}

type SubstitutionEvent struct {
	Type              string    `json:"type"`
	SubstitutionID    uuid.UUID `json:"substitution_id"`
	SectionID         uuid.UUID `json:"section_id"`
	DayOrderID        uuid.UUID `json:"day_order_id"`
	PeriodNumber      int32     `json:"period_number"`
	SubjectName       string    `json:"subject_name"`
	AbsentTeacher     string    `json:"absent_teacher"`
	SubstituteTeacher string    `json:"substitute_teacher"`
	Timestamp         time.Time `json:"timestamp"`
}

func NewSubstitutionService(repo *repository.Repository, natsConn *nats.Conn) *SubstitutionService {
	return &SubstitutionService{
		repo: repo,
		nats: natsConn,
	}
}

// CreateSubstitutionWithNotification creates a substitution and publishes notification
func (s *SubstitutionService) CreateSubstitutionWithNotification(ctx context.Context, params db.CreateSubstitutionParams) (db.Substitution, error) {
	var substitution db.Substitution
	var period db.Period
	var subject db.Subject
	var absentTeacher, substituteTeacher db.User

	err := s.repo.WithTx(ctx, func(qtx *db.Queries) error {
		// Get period with lock to prevent race conditions
		var err error
		period, err = qtx.GetPeriodForUpdate(ctx, params.PeriodID)
		if err != nil {
			return fmt.Errorf("failed to get period: %w", err)
		}

		// Create substitution
		substitution, err = qtx.CreateSubstitution(ctx, params)
		if err != nil {
			return fmt.Errorf("failed to create substitution: %w", err)
		}

		// Get related data for notification
		subject, err = qtx.GetSubject(ctx, period.SubjectID)
		if err != nil {
			return fmt.Errorf("failed to get subject: %w", err)
		}

		absentTeacher, err = qtx.GetUser(ctx, params.AbsentTeacherID)
		if err != nil {
			return fmt.Errorf("failed to get absent teacher: %w", err)
		}

		substituteTeacher, err = qtx.GetUser(ctx, params.SubstituteTeacherID)
		if err != nil {
			return fmt.Errorf("failed to get substitute teacher: %w", err)
		}

		return nil
	})

	if err != nil {
		return db.Substitution{}, err
	}

	// Publish notification after successful transaction
	event := SubstitutionEvent{
		Type:              "substitution.created",
		SubstitutionID:    substitution.ID,
		SectionID:         period.SectionID,
		DayOrderID:        period.DayOrderID,
		PeriodNumber:      period.PeriodNumber,
		SubjectName:       subject.Name,
		AbsentTeacher:     absentTeacher.FullName,
		SubstituteTeacher: substituteTeacher.FullName,
		Timestamp:         time.Now(),
	}

	if err := s.publishEvent(event); err != nil {
		log.Printf("Failed to publish substitution event: %v", err)
		// Don't fail the operation if notification fails
	}

	return substitution, nil
}

// UpdateSubstitutionWithNotification updates a substitution and publishes notification
func (s *SubstitutionService) UpdateSubstitutionWithNotification(ctx context.Context, params db.UpdateSubstitutionParams) (db.Substitution, error) {
	var substitution db.Substitution
	var period db.Period
	var subject db.Subject
	var absentTeacher, substituteTeacher db.User

	err := s.repo.WithTx(ctx, func(qtx *db.Queries) error {
		// Get period with lock to prevent race conditions
		var err error
		period, err = qtx.GetPeriodForUpdate(ctx, params.PeriodID)
		if err != nil {
			return fmt.Errorf("failed to get period: %w", err)
		}

		// Get existing substitution for lock
		_, err = qtx.GetSubstitutionForUpdate(ctx, params.ID)
		if err != nil {
			return fmt.Errorf("failed to get substitution: %w", err)
		}

		// Update substitution
		substitution, err = qtx.UpdateSubstitution(ctx, params)
		if err != nil {
			return fmt.Errorf("failed to update substitution: %w", err)
		}

		// Get related data for notification
		subject, err = qtx.GetSubject(ctx, period.SubjectID)
		if err != nil {
			return fmt.Errorf("failed to get subject: %w", err)
		}

		absentTeacher, err = qtx.GetUser(ctx, params.AbsentTeacherID)
		if err != nil {
			return fmt.Errorf("failed to get absent teacher: %w", err)
		}

		substituteTeacher, err = qtx.GetUser(ctx, params.SubstituteTeacherID)
		if err != nil {
			return fmt.Errorf("failed to get substitute teacher: %w", err)
		}

		return nil
	})

	if err != nil {
		return db.Substitution{}, err
	}

	// Publish notification after successful transaction
	event := SubstitutionEvent{
		Type:              "substitution.updated",
		SubstitutionID:    substitution.ID,
		SectionID:         period.SectionID,
		DayOrderID:        period.DayOrderID,
		PeriodNumber:      period.PeriodNumber,
		SubjectName:       subject.Name,
		AbsentTeacher:     absentTeacher.FullName,
		SubstituteTeacher: substituteTeacher.FullName,
		Timestamp:         time.Now(),
	}

	if err := s.publishEvent(event); err != nil {
		log.Printf("Failed to publish substitution event: %v", err)
	}

	return substitution, nil
}

func (s *SubstitutionService) publishEvent(event SubstitutionEvent) error {
	if s.nats == nil {
		return fmt.Errorf("NATS connection not available")
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	subject := fmt.Sprintf("acadsync.substitution.%s", event.Type)
	return s.nats.Publish(subject, data)
}

// GetActiveSubstitutionsBySectionAndDay gets active substitutions for a section and day
func (s *SubstitutionService) GetActiveSubstitutionsBySectionAndDay(ctx context.Context, sectionID uuid.UUID, dayOrderID uuid.UUID) ([]db.GetActiveSubstitutionsBySectionAndDayRow, error) {
	params := db.GetActiveSubstitutionsBySectionAndDayParams{
		SectionID:  sectionID,
		DayOrderID: dayOrderID,
	}

	return s.repo.GetQueries().GetActiveSubstitutionsBySectionAndDay(ctx, params)
}

// GetActiveSubstitutionsToday gets all active substitutions for today (admin only)
func (s *SubstitutionService) GetActiveSubstitutionsToday(ctx context.Context) ([]db.GetActiveSubstitutionsTodayRow, error) {
	return s.repo.GetQueries().GetActiveSubstitutionsToday(ctx)
}

// GetMyActiveSubstitutions gets active substitutions for the authenticated user
func (s *SubstitutionService) GetMyActiveSubstitutions(ctx context.Context, claims *auth.PasetoClaims) (interface{}, error) {
	// Check user role to determine which substitutions to return
	if claims.Role == "student" {
		// For students, return substitutions affecting their section
		if claims.SectionID == nil {
			return []interface{}{}, nil // No section assigned
		}
		return s.repo.GetQueries().GetMyActiveSubstitutionsAsStudent(ctx, *claims.SectionID)
	} else {
		// For teachers and admins, return substitutions they are involved in
		return s.repo.GetQueries().GetMyActiveSubstitutionsAsTeacher(ctx, claims.UserID)
	}
}

// DeleteSubstitution deletes a substitution with authorization checks
func (s *SubstitutionService) DeleteSubstitution(ctx context.Context, substitutionID uuid.UUID, userID uuid.UUID, userRole string) error {
	// Get the substitution to check authorization
	substitution, err := s.repo.GetQueries().GetSubstitution(ctx, substitutionID)
	if err != nil {
		return fmt.Errorf("failed to get substitution: %w", err)
	}

	// Check authorization based on role
	switch userRole {
	case "teacher":
		// Teachers can delete substitutions they are involved in (as absent or substitute teacher)
		if substitution.AbsentTeacherID != userID && substitution.SubstituteTeacherID != userID {
			return fmt.Errorf("unauthorized: teachers can only delete substitutions they are involved in")
		}
	case "admin":
		// Admins can delete any substitution
	default:
		return fmt.Errorf("unauthorized: insufficient permissions")
	}

	// Delete the substitution
	err = s.repo.GetQueries().DeleteSubstitution(ctx, substitutionID)
	if err != nil {
		return fmt.Errorf("failed to delete substitution: %w", err)
	}

	return nil
}

// UpdateSubstitution updates a substitution with authorization checks
func (s *SubstitutionService) UpdateSubstitution(ctx context.Context, params db.UpdateSubstitutionParams, userID uuid.UUID, userRole string) (db.Substitution, error) {
	// Get the substitution to check authorization
	substitution, err := s.repo.GetQueries().GetSubstitution(ctx, params.ID)
	if err != nil {
		return db.Substitution{}, fmt.Errorf("failed to get substitution: %w", err)
	}

	// Check authorization based on role
	switch userRole {
	case "teacher":
		// Teachers can only update substitutions they are involved in
		if substitution.AbsentTeacherID != userID && substitution.SubstituteTeacherID != userID {
			return db.Substitution{}, fmt.Errorf("unauthorized: teachers can only update substitutions they are involved in")
		}
	case "admin":
		// Admins can update any substitution
	default:
		return db.Substitution{}, fmt.Errorf("unauthorized: insufficient permissions")
	}

	return s.repo.GetQueries().UpdateSubstitution(ctx, params)
}
