package services

import (
	"fmt"
	"strings"

	"az-food-trailer-temp/backend/internal/models"
	"az-food-trailer-temp/backend/internal/repositories"
)

// TrailerService handles trailer business logic
type TrailerService struct {
	trailerRepo  *repositories.TrailerRepository
	alertService *AlertService
}

// NewTrailerService creates a new trailer service
func NewTrailerService(trailerRepo *repositories.TrailerRepository, alertService *AlertService) *TrailerService {
	return &TrailerService{
		trailerRepo:  trailerRepo,
		alertService: alertService,
	}
}

// CreateTrailerRequest represents the request to create/update a trailer
type CreateTrailerRequest struct {
	TrailerNumber       int                         `json:"trailerNumber" validate:"required"`
	Area                string                      `json:"area" validate:"required"`
	SlotNumber          *int                        `json:"slotNumber,omitempty"`
	GasLevel            string                      `json:"gasLevel" validate:"required"`
	Notes               *string                     `json:"notes,omitempty"`
	PhotoURL            *string                     `json:"photoUrl,omitempty"`
	PhotoFilename       *string                     `json:"photoFilename,omitempty"`
	GPSLatitude         *float64                    `json:"gpsLatitude,omitempty"`
	GPSLongitude        *float64                    `json:"gpsLongitude,omitempty"`
	GPSAccuracy         *float64                    `json:"gpsAccuracy,omitempty"`
	CaptureMethod       string                      `json:"captureMethod"`
	TemperatureReadings []TemperatureReadingRequest `json:"temperatureReadings,omitempty"`
}

// TemperatureReadingRequest represents temperature reading data
type TemperatureReadingRequest struct {
	CompartmentNumber int      `json:"compartmentNumber" validate:"required,min=1"`
	SetpointTemp      *float64 `json:"setpointTemp,omitempty"`
	ActualTemp        *float64 `json:"actualTemp,omitempty"`
}

// CreateTrailer creates a new trailer in an inspection
func (s *TrailerService) CreateTrailer(inspectionID int, req *CreateTrailerRequest) (*models.Trailer, error) {
	// Validate gas level
	if !s.isValidGasLevel(req.GasLevel) {
		return nil, fmt.Errorf("invalid gas level: %s", req.GasLevel)
	}

	// Convert gas level to numeric
	gasLevelNumeric := s.convertGasLevelToNumeric(req.GasLevel)

	// Generate maps link if GPS coordinates are provided
	var mapsLink *string
	if req.GPSLatitude != nil && req.GPSLongitude != nil {
		link := fmt.Sprintf("https://www.google.com/maps?q=%f,%f", *req.GPSLatitude, *req.GPSLongitude)
		mapsLink = &link
	}

	// Set capture method default
	captureMethod := req.CaptureMethod
	if captureMethod == "" {
		if req.GPSLatitude != nil && req.GPSLongitude != nil {
			captureMethod = models.CaptureModeGPS
		} else {
			captureMethod = models.CaptureModeManual
		}
	}

	// Create trailer
	trailer := &models.Trailer{
		InspectionID:    inspectionID,
		TrailerNumber:   req.TrailerNumber,
		Area:            req.Area,
		SlotNumber:      req.SlotNumber,
		GasLevel:        req.GasLevel,
		GasLevelNumeric: gasLevelNumeric,
		Notes:           req.Notes,
		PhotoURL:        req.PhotoURL,
		PhotoFilename:   req.PhotoFilename,
		GPSLatitude:     req.GPSLatitude,
		GPSLongitude:    req.GPSLongitude,
		GPSAccuracy:     req.GPSAccuracy,
		MapsLink:        mapsLink,
		CaptureMethod:   captureMethod,
		HasAlerts:       false, // Will be updated after alert generation
	}

	if err := s.trailerRepo.Create(trailer); err != nil {
		return nil, fmt.Errorf("failed to create trailer: %w", err)
	}

	// Create temperature readings
	if len(req.TemperatureReadings) > 0 {
		if err := s.createTemperatureReadings(trailer.ID, req.TemperatureReadings); err != nil {
			return nil, fmt.Errorf("failed to create temperature readings: %w", err)
		}
	}

	// Generate alerts based on business rules
	if err := s.alertService.GenerateAlertsForTrailer(trailer); err != nil {
		// Log error but don't fail the trailer creation
		fmt.Printf("Warning: failed to generate alerts for trailer %d: %v\n", trailer.ID, err)
	}

	// Reload trailer with temperature readings and alerts
	fullTrailer, err := s.trailerRepo.GetByID(trailer.ID, true)
	if err != nil {
		return nil, fmt.Errorf("failed to reload trailer: %w", err)
	}

	return fullTrailer, nil
}

// GetTrailer retrieves a trailer by ID with related data
func (s *TrailerService) GetTrailer(id int, includeTemperatures bool) (*models.Trailer, error) {
	trailer, err := s.trailerRepo.GetByID(id, includeTemperatures)
	if err != nil {
		return nil, fmt.Errorf("failed to get trailer: %w", err)
	}

	return trailer, nil
}

// GetTrailersByInspection retrieves all trailers for an inspection
func (s *TrailerService) GetTrailersByInspection(inspectionID int) ([]models.Trailer, error) {
	trailers, err := s.trailerRepo.GetByInspectionID(inspectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get trailers by inspection: %w", err)
	}

	// Load temperature readings for each trailer
	for i := range trailers {
		temperatures, err := s.trailerRepo.GetTemperatureReadingsByTrailerID(trailers[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to load temperature readings: %w", err)
		}
		trailers[i].TemperatureReadings = temperatures
	}

	return trailers, nil
}

// UpdateTrailer updates an existing trailer
func (s *TrailerService) UpdateTrailer(id int, req *CreateTrailerRequest) (*models.Trailer, error) {
	// Get existing trailer
	existingTrailer, err := s.trailerRepo.GetByID(id, false)
	if err != nil {
		return nil, fmt.Errorf("trailer not found: %w", err)
	}

	// Validate gas level
	if !s.isValidGasLevel(req.GasLevel) {
		return nil, fmt.Errorf("invalid gas level: %s", req.GasLevel)
	}

	// Convert gas level to numeric
	gasLevelNumeric := s.convertGasLevelToNumeric(req.GasLevel)

	// Generate maps link if GPS coordinates are provided
	var mapsLink *string
	if req.GPSLatitude != nil && req.GPSLongitude != nil {
		link := fmt.Sprintf("https://www.google.com/maps?q=%f,%f", *req.GPSLatitude, *req.GPSLongitude)
		mapsLink = &link
	}

	// Set capture method default
	captureMethod := req.CaptureMethod
	if captureMethod == "" {
		if req.GPSLatitude != nil && req.GPSLongitude != nil {
			captureMethod = models.CaptureModeGPS
		} else {
			captureMethod = models.CaptureModeManual
		}
	}

	// Update trailer fields
	existingTrailer.TrailerNumber = req.TrailerNumber
	existingTrailer.Area = req.Area
	existingTrailer.SlotNumber = req.SlotNumber
	existingTrailer.GasLevel = req.GasLevel
	existingTrailer.GasLevelNumeric = gasLevelNumeric
	existingTrailer.Notes = req.Notes
	existingTrailer.PhotoURL = req.PhotoURL
	existingTrailer.PhotoFilename = req.PhotoFilename
	existingTrailer.GPSLatitude = req.GPSLatitude
	existingTrailer.GPSLongitude = req.GPSLongitude
	existingTrailer.GPSAccuracy = req.GPSAccuracy
	existingTrailer.MapsLink = mapsLink
	existingTrailer.CaptureMethod = captureMethod

	if err := s.trailerRepo.Update(existingTrailer); err != nil {
		return nil, fmt.Errorf("failed to update trailer: %w", err)
	}

	// Delete existing temperature readings and recreate them
	if len(req.TemperatureReadings) > 0 {
		// Note: In a real implementation, you might want to update existing readings
		// instead of deleting and recreating them for better audit trail
		if err := s.replaceTemperatureReadings(id, req.TemperatureReadings); err != nil {
			return nil, fmt.Errorf("failed to update temperature readings: %w", err)
		}
	}

	// Re-generate alerts for updated trailer
	if err := s.alertService.RegenerateAlertsForTrailer(existingTrailer); err != nil {
		// Log error but don't fail the update
		fmt.Printf("Warning: failed to regenerate alerts for trailer %d: %v\n", id, err)
	}

	// Reload trailer with temperature readings
	fullTrailer, err := s.trailerRepo.GetByID(id, true)
	if err != nil {
		return nil, fmt.Errorf("failed to reload trailer: %w", err)
	}

	return fullTrailer, nil
}

// DeleteTrailer removes a trailer and its related data
func (s *TrailerService) DeleteTrailer(id int) error {
	if err := s.trailerRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete trailer: %w", err)
	}

	return nil
}

// createTemperatureReadings creates temperature readings for a trailer
func (s *TrailerService) createTemperatureReadings(trailerID int, readings []TemperatureReadingRequest) error {
	for _, req := range readings {
		reading := &models.TemperatureReading{
			TrailerID:         trailerID,
			CompartmentNumber: req.CompartmentNumber,
			SetpointTemp:      req.SetpointTemp,
			ActualTemp:        req.ActualTemp,
		}

		if err := s.trailerRepo.CreateTemperatureReading(reading); err != nil {
			return fmt.Errorf("failed to create temperature reading for compartment %d: %w", req.CompartmentNumber, err)
		}
	}

	return nil
}

// replaceTemperatureReadings replaces all temperature readings for a trailer
func (s *TrailerService) replaceTemperatureReadings(trailerID int, readings []TemperatureReadingRequest) error {
	// Get existing readings
	existingReadings, err := s.trailerRepo.GetTemperatureReadingsByTrailerID(trailerID)
	if err != nil {
		return fmt.Errorf("failed to get existing readings: %w", err)
	}

	// Delete existing readings
	for _, reading := range existingReadings {
		if err := s.trailerRepo.DeleteTemperatureReading(reading.ID); err != nil {
			return fmt.Errorf("failed to delete existing reading: %w", err)
		}
	}

	// Create new readings
	return s.createTemperatureReadings(trailerID, readings)
}

// isValidGasLevel validates the gas level value
func (s *TrailerService) isValidGasLevel(gasLevel string) bool {
	validLevels := []string{
		models.GasLevelFull,
		models.GasLevelSevenEighths,
		models.GasLevelThreeQuarter,
		models.GasLevelFiveEighths,
		models.GasLevelHalf,
		models.GasLevelThreeEighths,
		models.GasLevelQuarter,
		models.GasLevelOneEighth,
	}

	for _, valid := range validLevels {
		if gasLevel == valid {
			return true
		}
	}

	return false
}

// convertGasLevelToNumeric converts string gas level to numeric value
func (s *TrailerService) convertGasLevelToNumeric(gasLevel string) *float64 {
	var numeric float64

	switch gasLevel {
	case models.GasLevelFull:
		numeric = 1.00
	case models.GasLevelSevenEighths:
		numeric = 0.875
	case models.GasLevelThreeQuarter:
		numeric = 0.75
	case models.GasLevelFiveEighths:
		numeric = 0.625
	case models.GasLevelHalf:
		numeric = 0.50
	case models.GasLevelThreeEighths:
		numeric = 0.375
	case models.GasLevelQuarter:
		numeric = 0.25
	case models.GasLevelOneEighth:
		numeric = 0.125
	default:
		return nil
	}

	return &numeric
}

// GetTrailerStats returns statistics for a trailer
func (s *TrailerService) GetTrailerStats(id int) (*TrailerStats, error) {
	trailer, err := s.trailerRepo.GetByID(id, true)
	if err != nil {
		return nil, fmt.Errorf("failed to get trailer: %w", err)
	}

	stats := &TrailerStats{
		TrailerID:     trailer.ID,
		TrailerNumber: trailer.TrailerNumber,
		Area:          trailer.Area,
		SlotNumber:    trailer.SlotNumber,
		GasLevel:      trailer.GasLevel,
		HasGPS:        trailer.GPSLatitude != nil && trailer.GPSLongitude != nil,
		HasPhoto:      trailer.PhotoURL != nil,
		HasNotes:      trailer.Notes != nil && strings.TrimSpace(*trailer.Notes) != "",
	}

	// Calculate temperature statistics
	for _, reading := range trailer.TemperatureReadings {
		stats.TotalCompartments++

		if reading.SetpointTemp != nil && reading.ActualTemp != nil {
			stats.CompartmentsWithData++

			if !reading.IsWithinRange {
				stats.CompartmentsOutOfRange++
			}
		}
	}

	return stats, nil
}

// TrailerStats represents trailer statistics
type TrailerStats struct {
	TrailerID              int    `json:"trailerId"`
	TrailerNumber          int    `json:"trailerNumber"`
	Area                   string `json:"area"`
	SlotNumber             *int   `json:"slotNumber,omitempty"`
	GasLevel               string `json:"gasLevel"`
	HasGPS                 bool   `json:"hasGps"`
	HasPhoto               bool   `json:"hasPhoto"`
	HasNotes               bool   `json:"hasNotes"`
	TotalCompartments      int    `json:"totalCompartments"`
	CompartmentsWithData   int    `json:"compartmentsWithData"`
	CompartmentsOutOfRange int    `json:"compartmentsOutOfRange"`
}
