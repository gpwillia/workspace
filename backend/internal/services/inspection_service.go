package services

import (
	"fmt"

	"az-food-trailer-temp/backend/internal/models"
	"az-food-trailer-temp/backend/internal/repositories"
)

// InspectionService handles inspection business logic
type InspectionService struct {
	inspectionRepo *repositories.InspectionRepository
	trailerRepo    *repositories.TrailerRepository
	alertRepo      *repositories.AlertRepository
	alertService   *AlertService
}

// NewInspectionService creates a new inspection service
func NewInspectionService(inspectionRepo *repositories.InspectionRepository, trailerRepo *repositories.TrailerRepository, alertRepo *repositories.AlertRepository, alertService *AlertService) *InspectionService {
	return &InspectionService{
		inspectionRepo: inspectionRepo,
		trailerRepo:    trailerRepo,
		alertRepo:      alertRepo,
		alertService:   alertService,
	}
}

// CreateInspectionRequest represents the request to create a new inspection
type CreateInspectionRequest struct {
	Title     string  `json:"title" validate:"required"`
	RouteType *string `json:"routeType,omitempty"`
	Notes     *string `json:"notes,omitempty"`
}

// CreateInspection creates a new inspection session
func (s *InspectionService) CreateInspection(req *CreateInspectionRequest, inspectorID int) (*models.Inspection, error) {
	inspection := &models.Inspection{
		Title:       req.Title,
		InspectorID: inspectorID,
		Status:      models.StatusDraft,
		RouteType:   req.RouteType,
		Notes:       req.Notes,
	}

	if err := s.inspectionRepo.Create(inspection); err != nil {
		return nil, fmt.Errorf("failed to create inspection: %w", err)
	}

	return inspection, nil
}

// GetInspection retrieves an inspection by ID with related data
func (s *InspectionService) GetInspection(id int, includeTrailers bool) (*models.Inspection, error) {
	inspection, err := s.inspectionRepo.GetByID(id, includeTrailers)
	if err != nil {
		return nil, fmt.Errorf("failed to get inspection: %w", err)
	}

	// Load alerts if trailers are included
	if includeTrailers {
		alerts, err := s.alertRepo.GetByInspectionID(id, false) // Get all alerts
		if err != nil {
			return nil, fmt.Errorf("failed to load alerts: %w", err)
		}
		inspection.Alerts = alerts
	}

	return inspection, nil
}

// GetInspectionsByInspector retrieves paginated inspections for a specific security guard
func (s *InspectionService) GetInspectionsByInspector(inspectorID int, limit, offset int) ([]models.Inspection, error) {
	inspections, err := s.inspectionRepo.GetByInspectorID(inspectorID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get inspections by security guard: %w", err)
	}

	return inspections, nil
}

// UpdateInspection updates an existing inspection
func (s *InspectionService) UpdateInspection(id int, req *CreateInspectionRequest, inspectorID int) (*models.Inspection, error) {
	// Get existing inspection to verify ownership
	inspection, err := s.inspectionRepo.GetByID(id, false)
	if err != nil {
		return nil, fmt.Errorf("inspection not found: %w", err)
	}

	// Verify inspector owns this inspection
	if inspection.InspectorID != inspectorID {
		return nil, fmt.Errorf("unauthorized: cannot update inspection")
	}

	// Only allow updates if inspection is still in draft
	if inspection.Status != models.StatusDraft {
		return nil, fmt.Errorf("cannot update submitted inspection")
	}

	// Update fields
	inspection.Title = req.Title
	inspection.RouteType = req.RouteType
	inspection.Notes = req.Notes

	if err := s.inspectionRepo.Update(inspection); err != nil {
		return nil, fmt.Errorf("failed to update inspection: %w", err)
	}

	return inspection, nil
}

// SubmitInspection submits an inspection for review
func (s *InspectionService) SubmitInspection(id int, inspectorID int) error {
	// Get existing inspection to verify ownership
	inspection, err := s.inspectionRepo.GetByID(id, false)
	if err != nil {
		return fmt.Errorf("inspection not found: %w", err)
	}

	// Verify inspector owns this inspection
	if inspection.InspectorID != inspectorID {
		return fmt.Errorf("unauthorized: cannot submit inspection")
	}

	// Only allow submission if inspection is in draft
	if inspection.Status != models.StatusDraft {
		return fmt.Errorf("inspection already submitted")
	}

	// Update counts before submission
	if err := s.inspectionRepo.UpdateCounts(id); err != nil {
		return fmt.Errorf("failed to update counts: %w", err)
	}

	// Submit the inspection
	if err := s.inspectionRepo.Submit(id); err != nil {
		return fmt.Errorf("failed to submit inspection: %w", err)
	}

	return nil
}

// DeleteInspection deletes a draft inspection
func (s *InspectionService) DeleteInspection(id int, inspectorID int) error {
	// Get existing inspection to verify ownership
	inspection, err := s.inspectionRepo.GetByID(id, false)
	if err != nil {
		return fmt.Errorf("inspection not found: %w", err)
	}

	// Verify security guard owns this inspection
	if inspection.InspectorID != inspectorID {
		return fmt.Errorf("unauthorized: cannot delete inspection")
	}

	// Only allow deletion of draft inspections
	if inspection.Status != models.StatusDraft {
		return fmt.Errorf("cannot delete submitted inspection")
	}

	if err := s.inspectionRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete inspection: %w", err)
	}

	return nil
}

// GetInspectionSummary returns a summary of inspection data
func (s *InspectionService) GetInspectionSummary(id int, inspectorID int) (*InspectionSummary, error) {
	// Get inspection with trailers
	inspection, err := s.inspectionRepo.GetByID(id, true)
	if err != nil {
		return nil, fmt.Errorf("failed to get inspection: %w", err)
	}

	// Verify security guard owns this inspection
	if inspection.InspectorID != inspectorID {
		return nil, fmt.Errorf("unauthorized: cannot access inspection")
	}

	// Get alert counts
	alertCounts, err := s.alertRepo.GetAlertCounts(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get alert counts: %w", err)
	}

	// Calculate statistics
	trailerCount := len(inspection.Trailers)
	trailersWithAlerts := 0
	totalTemperatureReadings := 0

	for _, trailer := range inspection.Trailers {
		if trailer.HasAlerts {
			trailersWithAlerts++
		}
		totalTemperatureReadings += len(trailer.TemperatureReadings)
	}

	return &InspectionSummary{
		Inspection:               inspection,
		TotalTrailers:            trailerCount,
		TrailersWithAlerts:       trailersWithAlerts,
		TotalTemperatureReadings: totalTemperatureReadings,
		AlertCounts:              alertCounts,
	}, nil
}

// InspectionSummary represents a summary of inspection data
type InspectionSummary struct {
	Inspection               *models.Inspection `json:"inspection"`
	TotalTrailers            int                `json:"totalTrailers"`
	TrailersWithAlerts       int                `json:"trailersWithAlerts"`
	TotalTemperatureReadings int                `json:"totalTemperatureReadings"`
	AlertCounts              map[string]int     `json:"alertCounts"`
}

// ListInspections retrieves inspections with filtering
func (s *InspectionService) ListInspections(status string, limit, offset int) ([]models.Inspection, error) {
	inspections, err := s.inspectionRepo.List(status, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list inspections: %w", err)
	}

	return inspections, nil
}
