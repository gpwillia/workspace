package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"az-food-trailer-temp/backend/internal/models"
)

// AlertRepository handles alert data operations
type AlertRepository struct {
	db *sql.DB
}

// NewAlertRepository creates a new alert repository
func NewAlertRepository(db *sql.DB) *AlertRepository {
	return &AlertRepository{db: db}
}

// Create creates a new alert
func (r *AlertRepository) Create(alert *models.Alert) error {
	query := `
		INSERT INTO alerts (trailer_id, inspection_id, alert_type, severity, title, message, 
		                   compartment_number, trigger_value, threshold_value, is_resolved, is_acknowledged,
		                   sms_sent)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at`

	err := r.db.QueryRow(
		query,
		alert.TrailerID,
		alert.InspectionID,
		alert.AlertType,
		alert.Severity,
		alert.Title,
		alert.Message,
		alert.CompartmentNumber,
		alert.TriggerValue,
		alert.ThresholdValue,
		alert.IsResolved,
		alert.IsAcknowledged,
		alert.SMSSent,
	).Scan(&alert.ID, &alert.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create alert: %w", err)
	}

	return nil
}

// GetByID retrieves an alert by ID
func (r *AlertRepository) GetByID(id int) (*models.Alert, error) {
	query := `
		SELECT id, trailer_id, inspection_id, alert_type, severity, title, message,
		       compartment_number, trigger_value, threshold_value, is_resolved, is_acknowledged,
		       resolved_at, acknowledged_at, sms_sent, sms_sent_at, created_at
		FROM alerts
		WHERE id = $1`

	alert := &models.Alert{}
	err := r.db.QueryRow(query, id).Scan(
		&alert.ID,
		&alert.TrailerID,
		&alert.InspectionID,
		&alert.AlertType,
		&alert.Severity,
		&alert.Title,
		&alert.Message,
		&alert.CompartmentNumber,
		&alert.TriggerValue,
		&alert.ThresholdValue,
		&alert.IsResolved,
		&alert.IsAcknowledged,
		&alert.ResolvedAt,
		&alert.AcknowledgedAt,
		&alert.SMSSent,
		&alert.SMSSentAt,
		&alert.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("alert not found")
		}
		return nil, fmt.Errorf("failed to get alert: %w", err)
	}

	return alert, nil
}

// GetByTrailerID retrieves all alerts for a specific trailer
func (r *AlertRepository) GetByTrailerID(trailerID int) ([]models.Alert, error) {
	query := `
		SELECT id, trailer_id, inspection_id, alert_type, severity, title, message,
		       compartment_number, trigger_value, threshold_value, is_resolved, is_acknowledged,
		       resolved_at, acknowledged_at, sms_sent, sms_sent_at, created_at
		FROM alerts
		WHERE trailer_id = $1
		ORDER BY created_at DESC`

	rows, err := r.db.Query(query, trailerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get alerts by trailer: %w", err)
	}
	defer rows.Close()

	var alerts []models.Alert
	for rows.Next() {
		var alert models.Alert
		err := rows.Scan(
			&alert.ID,
			&alert.TrailerID,
			&alert.InspectionID,
			&alert.AlertType,
			&alert.Severity,
			&alert.Title,
			&alert.Message,
			&alert.CompartmentNumber,
			&alert.TriggerValue,
			&alert.ThresholdValue,
			&alert.IsResolved,
			&alert.IsAcknowledged,
			&alert.ResolvedAt,
			&alert.AcknowledgedAt,
			&alert.SMSSent,
			&alert.SMSSentAt,
			&alert.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert: %w", err)
		}
		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// GetByInspectionID retrieves all alerts for a specific inspection
func (r *AlertRepository) GetByInspectionID(inspectionID int, onlyUnresolved bool) ([]models.Alert, error) {
	query := `
		SELECT a.id, a.trailer_id, a.inspection_id, a.alert_type, a.severity, a.title, a.message,
		       a.compartment_number, a.trigger_value, a.threshold_value, a.is_resolved, a.is_acknowledged,
		       a.resolved_at, a.acknowledged_at, a.sms_sent, a.sms_sent_at, a.created_at,
		       t.trailer_number, t.area, t.slot_number
		FROM alerts a
		LEFT JOIN trailers t ON a.trailer_id = t.id
		WHERE a.inspection_id = $1`

	args := []interface{}{inspectionID}
	if onlyUnresolved {
		query += " AND a.is_resolved = false"
	}

	query += " ORDER BY a.severity DESC, a.created_at DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get alerts by inspection: %w", err)
	}
	defer rows.Close()

	var alerts []models.Alert
	for rows.Next() {
		var alert models.Alert
		var trailer models.Trailer

		err := rows.Scan(
			&alert.ID,
			&alert.TrailerID,
			&alert.InspectionID,
			&alert.AlertType,
			&alert.Severity,
			&alert.Title,
			&alert.Message,
			&alert.CompartmentNumber,
			&alert.TriggerValue,
			&alert.ThresholdValue,
			&alert.IsResolved,
			&alert.IsAcknowledged,
			&alert.ResolvedAt,
			&alert.AcknowledgedAt,
			&alert.SMSSent,
			&alert.SMSSentAt,
			&alert.CreatedAt,
			&trailer.TrailerNumber,
			&trailer.Area,
			&trailer.SlotNumber,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert: %w", err)
		}

		// Attach trailer info
		alert.Trailer = &trailer
		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// GetActiveAlerts retrieves all unresolved alerts across all inspections
func (r *AlertRepository) GetActiveAlerts(limit, offset int) ([]models.Alert, error) {
	query := `
		SELECT a.id, a.trailer_id, a.inspection_id, a.alert_type, a.severity, a.title, a.message,
		       a.compartment_number, a.trigger_value, a.threshold_value, a.is_resolved, a.is_acknowledged,
		       a.resolved_at, a.acknowledged_at, a.sms_sent, a.sms_sent_at, a.created_at,
		       t.trailer_number, t.area, t.slot_number
		FROM alerts a
		LEFT JOIN trailers t ON a.trailer_id = t.id
		WHERE a.is_resolved = false
		ORDER BY a.severity DESC, a.created_at DESC
		LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get active alerts: %w", err)
	}
	defer rows.Close()

	var alerts []models.Alert
	for rows.Next() {
		var alert models.Alert
		var trailer models.Trailer

		err := rows.Scan(
			&alert.ID,
			&alert.TrailerID,
			&alert.InspectionID,
			&alert.AlertType,
			&alert.Severity,
			&alert.Title,
			&alert.Message,
			&alert.CompartmentNumber,
			&alert.TriggerValue,
			&alert.ThresholdValue,
			&alert.IsResolved,
			&alert.IsAcknowledged,
			&alert.ResolvedAt,
			&alert.AcknowledgedAt,
			&alert.SMSSent,
			&alert.SMSSentAt,
			&alert.CreatedAt,
			&trailer.TrailerNumber,
			&trailer.Area,
			&trailer.SlotNumber,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert: %w", err)
		}

		// Attach trailer info
		alert.Trailer = &trailer
		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// Resolve marks an alert as resolved
func (r *AlertRepository) Resolve(id int) error {
	query := `
		UPDATE alerts
		SET is_resolved = true, resolved_at = $1
		WHERE id = $2 AND is_resolved = false`

	now := time.Now()
	result, err := r.db.Exec(query, now, id)
	if err != nil {
		return fmt.Errorf("failed to resolve alert: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("alert not found or already resolved")
	}

	return nil
}

// Acknowledge marks an alert as acknowledged
func (r *AlertRepository) Acknowledge(id int) error {
	query := `
		UPDATE alerts
		SET is_acknowledged = true, acknowledged_at = $1
		WHERE id = $2 AND is_acknowledged = false`

	now := time.Now()
	result, err := r.db.Exec(query, now, id)
	if err != nil {
		return fmt.Errorf("failed to acknowledge alert: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("alert not found or already acknowledged")
	}

	return nil
}

// MarkSMSSent marks an alert as SMS sent
func (r *AlertRepository) MarkSMSSent(id int) error {
	query := `
		UPDATE alerts
		SET sms_sent = true, sms_sent_at = $1
		WHERE id = $2`

	now := time.Now()
	_, err := r.db.Exec(query, now, id)
	if err != nil {
		return fmt.Errorf("failed to mark SMS sent: %w", err)
	}

	return nil
}

// Delete removes an alert (typically only in draft inspection scenarios)
func (r *AlertRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM alerts WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete alert: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("alert not found")
	}

	return nil
}

// DeleteByTrailerID removes all alerts for a specific trailer
func (r *AlertRepository) DeleteByTrailerID(trailerID int) error {
	_, err := r.db.Exec("DELETE FROM alerts WHERE trailer_id = $1", trailerID)
	if err != nil {
		return fmt.Errorf("failed to delete alerts by trailer ID: %w", err)
	}

	return nil
}

// GetAlertCounts returns counts by severity for an inspection
func (r *AlertRepository) GetAlertCounts(inspectionID int) (map[string]int, error) {
	query := `
		SELECT severity, COUNT(*)
		FROM alerts
		WHERE inspection_id = $1 AND is_resolved = false
		GROUP BY severity`

	rows, err := r.db.Query(query, inspectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get alert counts: %w", err)
	}
	defer rows.Close()

	counts := map[string]int{
		models.SeverityHigh:   0,
		models.SeverityMedium: 0,
		models.SeverityLow:    0,
	}

	for rows.Next() {
		var severity string
		var count int
		err := rows.Scan(&severity, &count)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert count: %w", err)
		}
		counts[severity] = count
	}

	return counts, nil
}
