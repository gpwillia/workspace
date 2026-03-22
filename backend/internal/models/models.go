package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// User represents a user in the system
type User struct {
	ID           int       `json:"id" db:"id"`
	Username     string    `json:"username" db:"username"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"` // Never return password in JSON
	FirstName    string    `json:"firstName" db:"first_name"`
	LastName     string    `json:"lastName" db:"last_name"`
	Phone        *string   `json:"phone,omitempty" db:"phone"`
	Role         string    `json:"role" db:"role"`
	IsActive     bool      `json:"isActive" db:"is_active"`
	CreatedAt    time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt    time.Time `json:"updatedAt" db:"updated_at"`
}

// Role constants
const (
	RoleAdmin                = "admin"
	RoleSecurityProfessional = "security_professional"
	RoleSupervisor           = "supervisor"
)

// Inspection represents a main inspection session
type Inspection struct {
	ID            int        `json:"id" db:"id"`
	Title         string     `json:"title" db:"title"`
	InspectorID   int        `json:"inspectorId" db:"inspector_id"`
	Status        string     `json:"status" db:"status"`
	RouteType     *string    `json:"routeType,omitempty" db:"route_type"`
	TotalTrailers int        `json:"totalTrailers" db:"total_trailers"`
	AlertCount    int        `json:"alertCount" db:"alert_count"`
	Notes         *string    `json:"notes,omitempty" db:"notes"`
	CreatedAt     time.Time  `json:"createdAt" db:"created_at"`
	SubmittedAt   *time.Time `json:"submittedAt,omitempty" db:"submitted_at"`
	ReviewedAt    *time.Time `json:"reviewedAt,omitempty" db:"reviewed_at"`
	UpdatedAt     time.Time  `json:"updatedAt" db:"updated_at"`

	// Related data - loaded separately if needed
	Inspector *User     `json:"inspector,omitempty"`
	Trailers  []Trailer `json:"trailers,omitempty"`
	Alerts    []Alert   `json:"alerts,omitempty"`
}

// InspectionStatus constants
const (
	InspectionStatusDraft     = "draft"
	InspectionStatusSubmitted = "submitted"
	InspectionStatusReviewed  = "reviewed"
	InspectionStatusApproved  = "approved"

	// Shorter aliases for backward compatibility
	StatusDraft     = InspectionStatusDraft
	StatusSubmitted = InspectionStatusSubmitted
	StatusReviewed  = InspectionStatusReviewed
	StatusApproved  = InspectionStatusApproved
)

// Trailer represents a trailer in an inspection
type Trailer struct {
	ID              int       `json:"id" db:"id"`
	InspectionID    int       `json:"inspectionId" db:"inspection_id"`
	TrailerNumber   int       `json:"trailerNumber" db:"trailer_number"`
	Area            string    `json:"area" db:"area"`
	SlotNumber      *int      `json:"slotNumber,omitempty" db:"slot_number"`
	GasLevel        string    `json:"gasLevel" db:"gas_level"`                          // "Full", "3/4", "1/2", "1/4", "Empty"
	GasLevelNumeric *float64  `json:"gasLevelNumeric,omitempty" db:"gas_level_numeric"` // 1.00, 0.75, 0.50, 0.25, 0.00
	Notes           *string   `json:"notes,omitempty" db:"notes"`
	PhotoURL        *string   `json:"photoUrl,omitempty" db:"photo_url"`
	PhotoFilename   *string   `json:"photoFilename,omitempty" db:"photo_filename"`
	GPSLatitude     *float64  `json:"gpsLatitude,omitempty" db:"gps_latitude"`
	GPSLongitude    *float64  `json:"gpsLongitude,omitempty" db:"gps_longitude"`
	GPSAccuracy     *float64  `json:"gpsAccuracy,omitempty" db:"gps_accuracy"`
	MapsLink        *string   `json:"mapsLink,omitempty" db:"maps_link"`
	CaptureMethod   string    `json:"captureMethod" db:"capture_method"`
	HasAlerts       bool      `json:"hasAlerts" db:"has_alerts"`
	CreatedAt       time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time `json:"updatedAt" db:"updated_at"`

	// Related data
	TemperatureReadings []TemperatureReading `json:"temperatureReadings,omitempty"`
	Alerts              []Alert              `json:"alerts,omitempty"`
}

// TemperatureReading represents a temperature reading from a trailer compartment
type TemperatureReading struct {
	ID                int       `json:"id" db:"id"`
	TrailerID         int       `json:"trailerId" db:"trailer_id"`
	CompartmentNumber int       `json:"compartmentNumber" db:"compartment_number"`
	SetpointTemp      *float64  `json:"setpointTemp,omitempty" db:"setpoint_temp"`
	ActualTemp        *float64  `json:"actualTemp,omitempty" db:"actual_temp"`
	TempVariance      *float64  `json:"tempVariance,omitempty" db:"temp_variance"`
	IsWithinRange     bool      `json:"isWithinRange" db:"is_within_range"`
	CreatedAt         time.Time `json:"createdAt" db:"created_at"`
}

// Alert represents an alert/notification generated during inspections
type Alert struct {
	ID                int        `json:"id" db:"id"`
	TrailerID         int        `json:"trailerId" db:"trailer_id"`
	InspectionID      int        `json:"inspectionId" db:"inspection_id"`
	AlertType         string     `json:"alertType" db:"alert_type"`
	Severity          string     `json:"severity" db:"severity"`
	Title             string     `json:"title" db:"title"`
	Message           string     `json:"message" db:"message"`
	CompartmentNumber *int       `json:"compartmentNumber,omitempty" db:"compartment_number"`
	TriggerValue      *float64   `json:"triggerValue,omitempty" db:"trigger_value"`
	ThresholdValue    *float64   `json:"thresholdValue,omitempty" db:"threshold_value"`
	IsResolved        bool       `json:"isResolved" db:"is_resolved"`
	IsAcknowledged    bool       `json:"isAcknowledged" db:"is_acknowledged"`
	ResolvedAt        *time.Time `json:"resolvedAt,omitempty" db:"resolved_at"`
	AcknowledgedAt    *time.Time `json:"acknowledgedAt,omitempty" db:"acknowledged_at"`
	SMSSent           bool       `json:"smsSent" db:"sms_sent"`
	SMSSentAt         *time.Time `json:"smsSentAt,omitempty" db:"sms_sent_at"`
	CreatedAt         time.Time  `json:"createdAt" db:"created_at"`

	// Related data
	Trailer    *Trailer    `json:"trailer,omitempty"`
	Inspection *Inspection `json:"inspection,omitempty"`
}

// AlertType constants
const (
	AlertTypeHighTemp    = "high_temp"
	AlertTypeLowTemp     = "low_temp"
	AlertTypeLowGas      = "low_gas"
	AlertTypeMissingData = "missing_data"
)

// AlertSeverity constants
const (
	SeverityLow    = "low"
	SeverityMedium = "medium"
	SeverityHigh   = "high"
)

// Gas level constants
const (
	GasLevelFull         = "Full"
	GasLevelSevenEighths = "7/8"
	GasLevelThreeQuarter = "3/4"
	GasLevelFiveEighths  = "5/8"
	GasLevelHalf         = "1/2"
	GasLevelThreeEighths = "3/8"
	GasLevelQuarter      = "1/4"
	GasLevelOneEighth    = "1/8"

	// Alternative names for backward compatibility
	GasLevel3Q = GasLevelThreeQuarter
)

// Capture mode constants
const (
	CaptureModeManual   = "manual"
	CaptureModeGPS      = "gps"
	CaptureModeFallback = "fallback"
)

// JSONMap type for handling map[string]any with proper database methods
type JSONMap map[string]any

// Value implements driver.Valuer for JSONMap
func (m JSONMap) Value() (driver.Value, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}

// Scan implements sql.Scanner for JSONMap
func (m *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*m = make(JSONMap)
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("cannot scan non-bytes into JSONMap")
	}

	return json.Unmarshal(bytes, m)
}

// AuditLog represents an audit trail entry
type AuditLog struct {
	ID        int       `json:"id" db:"id"`
	TableName string    `json:"tableName" db:"table_name"`
	RecordID  int       `json:"recordId" db:"record_id"`
	Action    string    `json:"action" db:"action"`
	OldValues JSONMap   `json:"oldValues,omitempty" db:"old_values"`
	NewValues JSONMap   `json:"newValues,omitempty" db:"new_values"`
	UserID    *int      `json:"userId,omitempty" db:"user_id"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`

	// Related data
	User *User `json:"user,omitempty"`
}

// Request and Response Models

// CreateUserRequest represents the request to create a new user
type CreateUserRequest struct {
	Username  string  `json:"username" validate:"required"`
	Email     string  `json:"email" validate:"required,email"`
	Password  string  `json:"password" validate:"required,min=8"`
	FirstName string  `json:"firstName" validate:"required"`
	LastName  string  `json:"lastName" validate:"required"`
	Phone     *string `json:"phone,omitempty"`
}

// LoginRequest represents a login request
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// UpdateUserRequest represents a request to update user information
type UpdateUserRequest struct {
	Email     *string `json:"email,omitempty" validate:"omitempty,email"`
	FirstName *string `json:"firstName,omitempty"`
	LastName  *string `json:"lastName,omitempty"`
	Phone     *string `json:"phone,omitempty"`
}

// Utility types and structures

// PaginationQuery represents query parameters for pagination
type PaginationQuery struct {
	Page  int `json:"page" query:"page"`
	Limit int `json:"limit" query:"limit"`
}

// NewPaginationQuery creates a new PaginationQuery with defaults
func NewPaginationQuery() PaginationQuery {
	return PaginationQuery{
		Page:  1,
		Limit: 20,
	}
}

// Offset calculates the offset for database queries
func (p PaginationQuery) Offset() int {
	return (p.Page - 1) * p.Limit
}

// PaginatedResponse represents a paginated API response
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}

// Pagination represents pagination metadata
type Pagination struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}

// NewPagination creates pagination metadata
func NewPagination(page, limit, total int) Pagination {
	totalPages := (total + limit - 1) / limit // Ceiling division
	return Pagination{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}

// APIResponse represents a standard API response
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

// APIError represents an API error response
type APIError struct {
	Success bool         `json:"success"`
	Error   ErrorDetails `json:"error"`
}

// ErrorDetails represents detailed error information
type ErrorDetails struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details []ValidationError `json:"details,omitempty"`
}

// ValidationError represents a field validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Utility functions

// IsValidInspectionStatus checks if a status is valid
func IsValidInspectionStatus(status string) bool {
	validStatuses := []string{
		InspectionStatusDraft,
		InspectionStatusSubmitted,
		InspectionStatusReviewed,
		InspectionStatusApproved,
	}

	for _, valid := range validStatuses {
		if status == valid {
			return true
		}
	}
	return false
}

// IsValidRole checks if a role is valid
func IsValidRole(role string) bool {
	validRoles := []string{RoleAdmin, RoleSecurityProfessional, RoleSupervisor}

	for _, valid := range validRoles {
		if role == valid {
			return true
		}
	}
	return false
}
