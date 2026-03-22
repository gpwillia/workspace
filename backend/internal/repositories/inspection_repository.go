package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"az-food-trailer-temp/backend/internal/models"
)

// InspectionRepository handles inspection data operations
type InspectionRepository struct {
	db *sql.DB
}

// NewInspectionRepository creates a new inspection repository
func NewInspectionRepository(db *sql.DB) *InspectionRepository {
	return &InspectionRepository{db: db}
}

// Create creates a new inspection
func (r *InspectionRepository) Create(inspection *models.Inspection) error {
	query := `
		INSERT INTO inspections (title, inspector_id, status, route_type, notes)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, total_trailers, alert_count, created_at, updated_at`

	err := r.db.QueryRow(
		query,
		inspection.Title,
		inspection.InspectorID,
		inspection.Status,
		inspection.RouteType,
		inspection.Notes,
	).Scan(
		&inspection.ID,
		&inspection.TotalTrailers,
		&inspection.AlertCount,
		&inspection.CreatedAt,
		&inspection.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create inspection: %w", err)
	}

	return nil
}

// GetByID retrieves an inspection by ID with optional related data
func (r *InspectionRepository) GetByID(id int, includeTrailers bool) (*models.Inspection, error) {
	query := `
		SELECT i.id, i.title, i.inspector_id, i.status, i.route_type, i.total_trailers, i.alert_count, i.notes,
		       i.created_at, i.submitted_at, i.reviewed_at, i.updated_at,
		       u.id, u.username, u.first_name, u.last_name
		FROM inspections i
		LEFT JOIN users u ON i.inspector_id = u.id
		WHERE i.id = $1`

	inspection := &models.Inspection{}
	inspector := &models.User{}

	err := r.db.QueryRow(query, id).Scan(
		&inspection.ID,
		&inspection.Title,
		&inspection.InspectorID,
		&inspection.Status,
		&inspection.RouteType,
		&inspection.TotalTrailers,
		&inspection.AlertCount,
		&inspection.Notes,
		&inspection.CreatedAt,
		&inspection.SubmittedAt,
		&inspection.ReviewedAt,
		&inspection.UpdatedAt,
		&inspector.ID,
		&inspector.Username,
		&inspector.FirstName,
		&inspector.LastName,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("inspection not found")
		}
		return nil, fmt.Errorf("failed to get inspection: %w", err)
	}

	inspection.Inspector = inspector

	// Load trailers if requested
	if includeTrailers {
		trailers, err := r.GetTrailersByInspectionID(id)
		if err != nil {
			return nil, fmt.Errorf("failed to load trailers: %w", err)
		}
		inspection.Trailers = trailers
	}

	return inspection, nil
}

// GetByInspectorID retrieves inspections for a specific inspector with pagination
func (r *InspectionRepository) GetByInspectorID(inspectorID int, limit, offset int) ([]models.Inspection, error) {
	query := `
		SELECT i.id, i.title, i.inspector_id, i.status, i.route_type, i.total_trailers, i.alert_count, i.notes,
		       i.created_at, i.submitted_at, i.reviewed_at, i.updated_at
		FROM inspections i
		WHERE i.inspector_id = $1
		ORDER BY i.created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(query, inspectorID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get inspections by security guard: %w", err)
	}
	defer rows.Close()

	var inspections []models.Inspection
	for rows.Next() {
		var inspection models.Inspection
		err := rows.Scan(
			&inspection.ID,
			&inspection.Title,
			&inspection.InspectorID,
			&inspection.Status,
			&inspection.RouteType,
			&inspection.TotalTrailers,
			&inspection.AlertCount,
			&inspection.Notes,
			&inspection.CreatedAt,
			&inspection.SubmittedAt,
			&inspection.ReviewedAt,
			&inspection.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan inspection: %w", err)
		}
		inspections = append(inspections, inspection)
	}

	return inspections, nil
}

// Update updates an existing inspection
func (r *InspectionRepository) Update(inspection *models.Inspection) error {
	query := `
		UPDATE inspections
		SET title = $2, status = $3, route_type = $4, total_trailers = $5, alert_count = $6, notes = $7, updated_at = $8
		WHERE id = $1`

	inspection.UpdatedAt = time.Now()

	_, err := r.db.Exec(
		query,
		inspection.ID,
		inspection.Title,
		inspection.Status,
		inspection.RouteType,
		inspection.TotalTrailers,
		inspection.AlertCount,
		inspection.Notes,
		inspection.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update inspection: %w", err)
	}

	return nil
}

// Submit marks an inspection as submitted
func (r *InspectionRepository) Submit(id int) error {
	query := `
		UPDATE inspections
		SET status = $1, submitted_at = $2, updated_at = $2
		WHERE id = $3 AND status = $4`

	now := time.Now()
	result, err := r.db.Exec(query, models.StatusSubmitted, now, id, models.StatusDraft)
	if err != nil {
		return fmt.Errorf("failed to submit inspection: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("inspection not found or already submitted")
	}

	return nil
}

// UpdateCounts updates trailer and alert counts for an inspection
func (r *InspectionRepository) UpdateCounts(inspectionID int) error {
	query := `
		UPDATE inspections
		SET 
			total_trailers = (SELECT COUNT(*) FROM trailers WHERE inspection_id = $1),
			alert_count = (SELECT COUNT(*) FROM alerts WHERE inspection_id = $1 AND is_resolved = false),
			updated_at = $2
		WHERE id = $1`

	_, err := r.db.Exec(query, inspectionID, time.Now())
	if err != nil {
		return fmt.Errorf("failed to update inspection counts: %w", err)
	}

	return nil
}

// Delete soft deletes an inspection (only if in draft status)
func (r *InspectionRepository) Delete(id int) error {
	// Only allow deletion of draft inspections
	query := `DELETE FROM inspections WHERE id = $1 AND status = $2`

	result, err := r.db.Exec(query, id, models.StatusDraft)
	if err != nil {
		return fmt.Errorf("failed to delete inspection: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("inspection not found or cannot be deleted (not in draft status)")
	}

	return nil
}

// List retrieves all inspections with pagination and filtering
func (r *InspectionRepository) List(status string, limit, offset int) ([]models.Inspection, error) {
	query := `
		SELECT i.id, i.title, i.inspector_id, i.status, i.route_type, i.total_trailers, i.alert_count, i.notes,
			   i.created_at, i.submitted_at, i.reviewed_at, i.updated_at,
			   u.id, u.username, u.first_name, u.last_name
		FROM inspections i
		LEFT JOIN users u ON i.inspector_id = u.id`

	args := []interface{}{}
	argCount := 0

	if status != "" {
		query += " WHERE i.status = $" + fmt.Sprintf("%d", argCount+1)
		args = append(args, status)
		argCount++
	}

	query += " ORDER BY i.created_at DESC LIMIT $" + fmt.Sprintf("%d", argCount+1) + " OFFSET $" + fmt.Sprintf("%d", argCount+2)
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list inspections: %w", err)
	}
	defer rows.Close()

	var inspections []models.Inspection
	for rows.Next() {
		var inspection models.Inspection
		var inspector models.User

		err := rows.Scan(
			&inspection.ID,
			&inspection.Title,
			&inspection.InspectorID,
			&inspection.Status,
			&inspection.RouteType,
			&inspection.TotalTrailers,
			&inspection.AlertCount,
			&inspection.Notes,
			&inspection.CreatedAt,
			&inspection.SubmittedAt,
			&inspection.ReviewedAt,
			&inspection.UpdatedAt,
			&inspector.ID,
			&inspector.Username,
			&inspector.FirstName,
			&inspector.LastName,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan inspection: %w", err)
		}

		inspection.Inspector = &inspector
		inspections = append(inspections, inspection)
	}

	return inspections, nil
}

// GetTrailersByInspectionID retrieves all trailers for an inspection
func (r *InspectionRepository) GetTrailersByInspectionID(inspectionID int) ([]models.Trailer, error) {
	query := `
		SELECT id, inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric,
		       notes, photo_url, photo_filename, gps_latitude, gps_longitude, gps_accuracy, maps_link,
		       capture_method, has_alerts, created_at, updated_at
		FROM trailers
		WHERE inspection_id = $1
		ORDER BY created_at ASC`

	rows, err := r.db.Query(query, inspectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get trailers: %w", err)
	}
	defer rows.Close()

	var trailers []models.Trailer
	for rows.Next() {
		var trailer models.Trailer
		err := rows.Scan(
			&trailer.ID,
			&trailer.InspectionID,
			&trailer.TrailerNumber,
			&trailer.Area,
			&trailer.SlotNumber,
			&trailer.GasLevel,
			&trailer.GasLevelNumeric,
			&trailer.Notes,
			&trailer.PhotoURL,
			&trailer.PhotoFilename,
			&trailer.GPSLatitude,
			&trailer.GPSLongitude,
			&trailer.GPSAccuracy,
			&trailer.MapsLink,
			&trailer.CaptureMethod,
			&trailer.HasAlerts,
			&trailer.CreatedAt,
			&trailer.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan trailer: %w", err)
		}
		trailers = append(trailers, trailer)
	}

	return trailers, nil
}
