package services

import (
	"fmt"

	"az-food-trailer-temp/backend/internal/models"
	"az-food-trailer-temp/backend/internal/repositories"
)

// AlertService handles alert generation and management
type AlertService struct {
	alertRepo   *repositories.AlertRepository
	trailerRepo *repositories.TrailerRepository
}

// NewAlertService creates a new alert service
func NewAlertService(alertRepo *repositories.AlertRepository, trailerRepo *repositories.TrailerRepository) *AlertService {
	return &AlertService{
		alertRepo:   alertRepo,
		trailerRepo: trailerRepo,
	}
}

// GenerateAlertsForTrailer generates alerts based on trailer data and business rules
func (s *AlertService) GenerateAlertsForTrailer(trailer *models.Trailer) error {
	alerts := []models.Alert{}

	// Business Rule 1: Low Gas Alert - Gas level ≤ 1/4 (1/4 or Empty)
	if s.isLowGasLevel(trailer.GasLevel) {
		alert := s.createLowGasAlert(trailer)
		alerts = append(alerts, alert)
	}

	// Business Rule 2: Temperature Variance Alert - Temperature variance ≥ 10 degrees
	temperatureAlerts, err := s.generateTemperatureAlerts(trailer)
	if err != nil {
		return fmt.Errorf("failed to generate temperature alerts: %w", err)
	}
	alerts = append(alerts, temperatureAlerts...)

	// Save all alerts
	hasAlerts := len(alerts) > 0
	for i := range alerts {
		if err := s.alertRepo.Create(&alerts[i]); err != nil {
			return fmt.Errorf("failed to create alert: %w", err)
		}
	}

	// Update trailer has_alerts flag
	if err := s.trailerRepo.UpdateHasAlerts(trailer.ID, hasAlerts); err != nil {
		return fmt.Errorf("failed to update trailer alert flag: %w", err)
	}

	return nil
}

// RegenerateAlertsForTrailer removes existing alerts and generates new ones
func (s *AlertService) RegenerateAlertsForTrailer(trailer *models.Trailer) error {
	// Delete existing alerts for this trailer
	if err := s.alertRepo.DeleteByTrailerID(trailer.ID); err != nil {
		return fmt.Errorf("failed to delete existing alerts: %w", err)
	}

	// Generate new alerts
	return s.GenerateAlertsForTrailer(trailer)
}

// GetAlertsByInspection retrieves alerts for an inspection
func (s *AlertService) GetAlertsByInspection(inspectionID int, onlyUnresolved bool) ([]models.Alert, error) {
	alerts, err := s.alertRepo.GetByInspectionID(inspectionID, onlyUnresolved)
	if err != nil {
		return nil, fmt.Errorf("failed to get alerts by inspection: %w", err)
	}

	return alerts, nil
}

// GetActiveAlerts retrieves all unresolved alerts
func (s *AlertService) GetActiveAlerts(limit, offset int) ([]models.Alert, error) {
	alerts, err := s.alertRepo.GetActiveAlerts(limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get active alerts: %w", err)
	}

	return alerts, nil
}

// ResolveAlert marks an alert as resolved
func (s *AlertService) ResolveAlert(id int) error {
	if err := s.alertRepo.Resolve(id); err != nil {
		return fmt.Errorf("failed to resolve alert: %w", err)
	}

	return nil
}

// AcknowledgeAlert marks an alert as acknowledged
func (s *AlertService) AcknowledgeAlert(id int) error {
	if err := s.alertRepo.Acknowledge(id); err != nil {
		return fmt.Errorf("failed to acknowledge alert: %w", err)
	}

	return nil
}

// GetAlertCounts returns alert counts by severity for an inspection
func (s *AlertService) GetAlertCounts(inspectionID int) (map[string]int, error) {
	counts, err := s.alertRepo.GetAlertCounts(inspectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get alert counts: %w", err)
	}

	return counts, nil
}

// isLowGasLevel checks if gas level triggers low gas alert (less than 1/4)
func (s *AlertService) isLowGasLevel(gasLevel string) bool {
	// Only 1/8 is less than 1/4, so only that should trigger low gas alert
	return gasLevel == models.GasLevelOneEighth
}

// createLowGasAlert creates a low gas alert
func (s *AlertService) createLowGasAlert(trailer *models.Trailer) models.Alert {
	severity := models.SeverityMedium
	if trailer.GasLevel == models.GasLevelOneEighth {
		severity = models.SeverityHigh
	}

	var triggerValue *float64
	if trailer.GasLevelNumeric != nil {
		triggerValue = trailer.GasLevelNumeric
	}

	thresholdValue := 0.25 // 1/4 threshold (low gas alert for anything less than 1/4)

	return models.Alert{
		TrailerID:      trailer.ID,
		InspectionID:   trailer.InspectionID,
		AlertType:      models.AlertTypeLowGas,
		Severity:       severity,
		Title:          fmt.Sprintf("Low Gas Level - Trailer %d", trailer.TrailerNumber),
		Message:        fmt.Sprintf("Trailer %d in %s has low gas level (%s). Please refill gas tank.", trailer.TrailerNumber, trailer.Area, trailer.GasLevel),
		TriggerValue:   triggerValue,
		ThresholdValue: &thresholdValue,
		IsResolved:     false,
		IsAcknowledged: false,
		SMSSent:        false,
	}
}

// generateTemperatureAlerts creates temperature variance alerts
func (s *AlertService) generateTemperatureAlerts(trailer *models.Trailer) ([]models.Alert, error) {
	// Get temperature readings for the trailer
	temperatures, err := s.trailerRepo.GetTemperatureReadingsByTrailerID(trailer.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get temperature readings: %w", err)
	}

	var alerts []models.Alert

	for _, temp := range temperatures {
		// Check if temperature is out of range (variance ≥ 10 degrees)
		if !temp.IsWithinRange && temp.TempVariance != nil && *temp.TempVariance >= 10.0 {
			alert := s.createTemperatureAlert(trailer, &temp)
			alerts = append(alerts, alert)
		}
	}

	return alerts, nil
}

// createTemperatureAlert creates a temperature variance alert
func (s *AlertService) createTemperatureAlert(trailer *models.Trailer, temp *models.TemperatureReading) models.Alert {
	// Determine if it's high or low temperature
	alertType := models.AlertTypeHighTemp
	tempDirection := "high"
	if temp.ActualTemp != nil && temp.SetpointTemp != nil && *temp.ActualTemp < *temp.SetpointTemp {
		alertType = models.AlertTypeLowTemp
		tempDirection = "low"
	}

	// Determine severity based on variance
	severity := models.SeverityMedium
	if temp.TempVariance != nil && *temp.TempVariance >= 20.0 {
		severity = models.SeverityHigh
	}

	var triggerValue *float64
	if temp.ActualTemp != nil {
		triggerValue = temp.ActualTemp
	}

	var thresholdValue *float64
	if temp.SetpointTemp != nil {
		threshold := *temp.SetpointTemp
		if alertType == models.AlertTypeHighTemp {
			threshold += 10.0
		} else {
			threshold -= 10.0
		}
		thresholdValue = &threshold
	}

	title := fmt.Sprintf("Temperature Alert - Trailer %d, Compartment %d", trailer.TrailerNumber, temp.CompartmentNumber)

	var message string
	if temp.SetpointTemp != nil && temp.ActualTemp != nil && temp.TempVariance != nil {
		message = fmt.Sprintf("Trailer %d compartment %d has %s temperature variance of %.1f°F (Setpoint: %.1f°F, Actual: %.1f°F)",
			trailer.TrailerNumber, temp.CompartmentNumber, tempDirection, *temp.TempVariance, *temp.SetpointTemp, *temp.ActualTemp)
	} else {
		message = fmt.Sprintf("Trailer %d compartment %d has temperature variance issue", trailer.TrailerNumber, temp.CompartmentNumber)
	}

	return models.Alert{
		TrailerID:         trailer.ID,
		InspectionID:      trailer.InspectionID,
		AlertType:         alertType,
		Severity:          severity,
		Title:             title,
		Message:           message,
		CompartmentNumber: &temp.CompartmentNumber,
		TriggerValue:      triggerValue,
		ThresholdValue:    thresholdValue,
		IsResolved:        false,
		IsAcknowledged:    false,
		SMSSent:           false,
	}
}

// GetAlertsByTrailer retrieves all alerts for a specific trailer
func (s *AlertService) GetAlertsByTrailer(trailerID int) ([]models.Alert, error) {
	alerts, err := s.alertRepo.GetByTrailerID(trailerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get alerts by trailer: %w", err)
	}

	return alerts, nil
}

// MarkSMSSent marks an alert as SMS sent
func (s *AlertService) MarkSMSSent(alertID int) error {
	if err := s.alertRepo.MarkSMSSent(alertID); err != nil {
		return fmt.Errorf("failed to mark SMS sent: %w", err)
	}

	return nil
}

// GetAlert retrieves a single alert by ID
func (s *AlertService) GetAlert(id int) (*models.Alert, error) {
	alert, err := s.alertRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get alert: %w", err)
	}

	return alert, nil
}

// AlertSummary represents alert summary statistics
type AlertSummary struct {
	TotalAlerts      int            `json:"totalAlerts"`
	UnresolvedAlerts int            `json:"unresolvedAlerts"`
	AlertsBySeverity map[string]int `json:"alertsBySeverity"`
	AlertsByType     map[string]int `json:"alertsByType"`
}

// GetAlertSummary returns summary statistics for alerts in an inspection
func (s *AlertService) GetAlertSummary(inspectionID int) (*AlertSummary, error) {
	// Get all alerts for the inspection
	allAlerts, err := s.alertRepo.GetByInspectionID(inspectionID, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get all alerts: %w", err)
	}

	// Get unresolved alerts
	unresolvedAlerts, err := s.alertRepo.GetByInspectionID(inspectionID, true)
	if err != nil {
		return nil, fmt.Errorf("failed to get unresolved alerts: %w", err)
	}

	// Calculate statistics
	summary := &AlertSummary{
		TotalAlerts:      len(allAlerts),
		UnresolvedAlerts: len(unresolvedAlerts),
		AlertsBySeverity: make(map[string]int),
		AlertsByType:     make(map[string]int),
	}

	// Initialize counters
	summary.AlertsBySeverity[models.SeverityHigh] = 0
	summary.AlertsBySeverity[models.SeverityMedium] = 0
	summary.AlertsBySeverity[models.SeverityLow] = 0

	summary.AlertsByType[models.AlertTypeHighTemp] = 0
	summary.AlertsByType[models.AlertTypeLowTemp] = 0
	summary.AlertsByType[models.AlertTypeLowGas] = 0
	summary.AlertsByType[models.AlertTypeMissingData] = 0

	// Count alerts by severity and type
	for _, alert := range allAlerts {
		summary.AlertsBySeverity[alert.Severity]++
		summary.AlertsByType[alert.AlertType]++
	}

	return summary, nil
}
