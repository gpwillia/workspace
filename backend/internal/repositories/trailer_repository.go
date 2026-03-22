package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"az-food-trailer-temp/backend/internal/models"
)

// TrailerRepository handles trailer data operations
type TrailerRepository struct {
	db *sql.DB
}

// NewTrailerRepository creates a new trailer repository
func NewTrailerRepository(db *sql.DB) *TrailerRepository {
	return &TrailerRepository{db: db}
}

// Create creates a new trailer record
func (r *TrailerRepository) Create(trailer *models.Trailer) error {
	query := `
		INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric,
		                     notes, photo_url, photo_filename, gps_latitude, gps_longitude, gps_accuracy, 
		                     maps_link, capture_method, has_alerts)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING id, created_at, updated_at`

	err := r.db.QueryRow(
		query,
		trailer.InspectionID,
		trailer.TrailerNumber,
		trailer.Area,
		trailer.SlotNumber,
		trailer.GasLevel,
		trailer.GasLevelNumeric,
		trailer.Notes,
		trailer.PhotoURL,
		trailer.PhotoFilename,
		trailer.GPSLatitude,
		trailer.GPSLongitude,
		trailer.GPSAccuracy,
		trailer.MapsLink,
		trailer.CaptureMethod,
		trailer.HasAlerts,
	).Scan(&trailer.ID, &trailer.CreatedAt, &trailer.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create trailer: %w", err)
	}

	return nil
}

// GetByID retrieves a trailer by ID with optional temperature readings
func (r *TrailerRepository) GetByID(id int, includeTemperatures bool) (*models.Trailer, error) {
	query := `
		SELECT id, inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric,
		       notes, photo_url, photo_filename, gps_latitude, gps_longitude, gps_accuracy, maps_link,
		       capture_method, has_alerts, created_at, updated_at
		FROM trailers
		WHERE id = $1`

	trailer := &models.Trailer{}
	err := r.db.QueryRow(query, id).Scan(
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
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("trailer not found")
		}
		return nil, fmt.Errorf("failed to get trailer: %w", err)
	}

	// Load temperature readings if requested
	if includeTemperatures {
		temperatures, err := r.GetTemperatureReadingsByTrailerID(id)
		if err != nil {
			return nil, fmt.Errorf("failed to load temperature readings: %w", err)
		}
		trailer.TemperatureReadings = temperatures
	}

	return trailer, nil
}

// GetByInspectionID retrieves all trailers for an inspection
func (r *TrailerRepository) GetByInspectionID(inspectionID int) ([]models.Trailer, error) {
	query := `
		SELECT id, inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric,
		       notes, photo_url, photo_filename, gps_latitude, gps_longitude, gps_accuracy, maps_link,
		       capture_method, has_alerts, created_at, updated_at
		FROM trailers
		WHERE inspection_id = $1
		ORDER BY created_at ASC`

	rows, err := r.db.Query(query, inspectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get trailers by inspection: %w", err)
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

// Update updates an existing trailer
func (r *TrailerRepository) Update(trailer *models.Trailer) error {
	query := `
		UPDATE trailers
		SET trailer_number = $2, area = $3, slot_number = $4, gas_level = $5, gas_level_numeric = $6,
		    notes = $7, photo_url = $8, photo_filename = $9, gps_latitude = $10, gps_longitude = $11,
		    gps_accuracy = $12, maps_link = $13, capture_method = $14, has_alerts = $15, updated_at = $16
		WHERE id = $1`

	trailer.UpdatedAt = time.Now()

	_, err := r.db.Exec(
		query,
		trailer.ID,
		trailer.TrailerNumber,
		trailer.Area,
		trailer.SlotNumber,
		trailer.GasLevel,
		trailer.GasLevelNumeric,
		trailer.Notes,
		trailer.PhotoURL,
		trailer.PhotoFilename,
		trailer.GPSLatitude,
		trailer.GPSLongitude,
		trailer.GPSAccuracy,
		trailer.MapsLink,
		trailer.CaptureMethod,
		trailer.HasAlerts,
		trailer.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update trailer: %w", err)
	}

	return nil
}

// Delete removes a trailer and its related data
func (r *TrailerRepository) Delete(id int) error {
	// Delete temperature readings first (foreign key constraint)
	_, err := r.db.Exec("DELETE FROM temperature_readings WHERE trailer_id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete temperature readings: %w", err)
	}

	// Delete alerts
	_, err = r.db.Exec("DELETE FROM alerts WHERE trailer_id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete alerts: %w", err)
	}

	// Delete trailer
	result, err := r.db.Exec("DELETE FROM trailers WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete trailer: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("trailer not found")
	}

	return nil
}

// UpdateHasAlerts updates the has_alerts flag for a trailer
func (r *TrailerRepository) UpdateHasAlerts(trailerID int, hasAlerts bool) error {
	query := `UPDATE trailers SET has_alerts = $1, updated_at = $2 WHERE id = $3`

	_, err := r.db.Exec(query, hasAlerts, time.Now(), trailerID)
	if err != nil {
		return fmt.Errorf("failed to update trailer alerts flag: %w", err)
	}

	return nil
}

// === Temperature Reading Methods ===

// CreateTemperatureReading creates a new temperature reading
func (r *TrailerRepository) CreateTemperatureReading(reading *models.TemperatureReading) error {
	// Calculate variance if both temps are provided
	var variance *float64
	var isWithinRange bool = true

	if reading.SetpointTemp != nil && reading.ActualTemp != nil {
		diff := *reading.ActualTemp - *reading.SetpointTemp
		if diff < 0 {
			diff = -diff
		}
		variance = &diff

		// Temperature variance threshold: 10 degrees
		if diff >= 10.0 {
			isWithinRange = false
		}
	}

	query := `
		INSERT INTO temperature_readings (trailer_id, compartment_number, setpoint_temp, actual_temp, temp_variance, is_within_range)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`

	err := r.db.QueryRow(
		query,
		reading.TrailerID,
		reading.CompartmentNumber,
		reading.SetpointTemp,
		reading.ActualTemp,
		variance,
		isWithinRange,
	).Scan(&reading.ID, &reading.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create temperature reading: %w", err)
	}

	reading.TempVariance = variance
	reading.IsWithinRange = isWithinRange

	return nil
}

// GetTemperatureReadingsByTrailerID retrieves all temperature readings for a trailer
func (r *TrailerRepository) GetTemperatureReadingsByTrailerID(trailerID int) ([]models.TemperatureReading, error) {
	query := `
		SELECT id, trailer_id, compartment_number, setpoint_temp, actual_temp, temp_variance, is_within_range, created_at
		FROM temperature_readings
		WHERE trailer_id = $1
		ORDER BY compartment_number ASC`

	rows, err := r.db.Query(query, trailerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get temperature readings: %w", err)
	}
	defer rows.Close()

	var readings []models.TemperatureReading
	for rows.Next() {
		var reading models.TemperatureReading
		err := rows.Scan(
			&reading.ID,
			&reading.TrailerID,
			&reading.CompartmentNumber,
			&reading.SetpointTemp,
			&reading.ActualTemp,
			&reading.TempVariance,
			&reading.IsWithinRange,
			&reading.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan temperature reading: %w", err)
		}
		readings = append(readings, reading)
	}

	return readings, nil
}

// UpdateTemperatureReading updates an existing temperature reading
func (r *TrailerRepository) UpdateTemperatureReading(reading *models.TemperatureReading) error {
	// Recalculate variance and range check
	var variance *float64
	var isWithinRange bool = true

	if reading.SetpointTemp != nil && reading.ActualTemp != nil {
		diff := *reading.ActualTemp - *reading.SetpointTemp
		if diff < 0 {
			diff = -diff
		}
		variance = &diff

		// Temperature variance threshold: 10 degrees
		if diff >= 10.0 {
			isWithinRange = false
		}
	}

	query := `
		UPDATE temperature_readings
		SET setpoint_temp = $2, actual_temp = $3, temp_variance = $4, is_within_range = $5
		WHERE id = $1`

	_, err := r.db.Exec(
		query,
		reading.ID,
		reading.SetpointTemp,
		reading.ActualTemp,
		variance,
		isWithinRange,
	)

	if err != nil {
		return fmt.Errorf("failed to update temperature reading: %w", err)
	}

	reading.TempVariance = variance
	reading.IsWithinRange = isWithinRange

	return nil
}

// DeleteTemperatureReading removes a temperature reading
func (r *TrailerRepository) DeleteTemperatureReading(id int) error {
	result, err := r.db.Exec("DELETE FROM temperature_readings WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete temperature reading: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("temperature reading not found")
	}

	return nil
}
