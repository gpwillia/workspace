package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// User represents an inspector or admin user
type User struct {
	ID           int       `json:"id" db:"id"`
	Username     string    `json:"username" db:"username"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"` // Never include password in JSON
	FirstName    string    `json:"firstName" db:"first_name"`
	LastName     string    `json:"lastName" db:"last_name"`
	Phone        *string   `json:"phone,omitempty" db:"phone"`
	Role         string    `json:"role" db:"role"`
	IsActive     bool      `json:"isActive" db:"is_active"`
	CreatedAt    time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt    time.Time `json:"updatedAt" db:"updated_at"`
}

// UserRole constants
const (
	RoleInspector  = "inspector"
	RoleSupervisor = "supervisor"
	RoleAdmin      = "admin"
)

// Inspection represents an inspection session
type Inspection struct {
	ID             int        `json:"id" db:"id"`
	Title          string     `json:"title" db:"title"`
	InspectorID    int        `json:"inspectorId" db:"inspector_id"`
	Status         string     `json:"status" db:"status"`
	RouteType      *string    `json:"routeType,omitempty" db:"route_type"`
	TotalTrailers  int        `json:"totalTrailers" db:"total_trailers"`
	AlertCount     int        `json:"alertCount" db:"alert_count"`
	Notes          *string    `json:"notes,omitempty" db:"notes"`
	CreatedAt      time.Time  `json:"createdAt" db:"created_at"`
	SubmittedAt    *time.Time `json:"submittedAt,omitempty" db:"submitted_at"`
	ReviewedAt     *time.Time `json:"reviewedAt,omitempty" db:"reviewed_at"`
	UpdatedAt      time.Time  `json:"updatedAt" db:"updated_at"`
	
	// Related data (not in DB, populated via joins/queries)
	Inspector *User     `json:"inspector,omitempty"`
	Trailers  []Trailer `json:"trailers,omitempty"`
	Alerts    []Alert   `json:"alerts,omitempty"`
}

// InspectionStatus constants
const (
	StatusDraft     = "draft"
	StatusSubmitted = "submitted"
	StatusReviewed  = "reviewed"
	StatusApproved  = "approved"
)

// RouteType constants
const (
	RouteTypeMorning = "morning_route"
	RouteTypeEvening = "evening_route"
	RouteTypeSpecial = "special_inspection"
)

// Trailer represents a food trailer inspection record
type Trailer struct {
	ID               int                    `json:"id" db:"id"`
	InspectionID     int                    `json:"inspectionId" db:"inspection_id"`
	TrailerNumber    string                 `json:"trailerNumber" db:"trailer_number"`
	Area             string                 `json:"area" db:"area"`
	SlotNumber       *int                   `json:"slotNumber,omitempty" db:"slot_number"`
	GasLevel         string                 `json:"gasLevel" db:"gas_level"`
	GasLevelNumeric  *float64               `json:"gasLevelNumeric,omitempty" db:"gas_level_numeric"`
	Notes            *string                `json:"notes,omitempty" db:"notes"`
	PhotoURL         *string                `json:"photoUrl,omitempty" db:"photo_url"`
	PhotoFilename    *string                `json:"photoFilename,omitempty" db:"photo_filename"`
	GPSLatitude      *float64               `json:"gpsLatitude,omitempty" db:"gps_latitude"`
	GPSLongitude     *float64               `json:"gpsLongitude,omitempty" db:"gps_longitude"`
	GPSAccuracy      *float64               `json:"gpsAccuracy,omitempty" db:"gps_accuracy"`
	MapsLink         *string                `json:"mapsLink,omitempty" db:"maps_link"`
	CaptureMethod    string                 `json:"captureMethod" db:"capture_method"`
	HasAlerts        bool                   `json:"hasAlerts" db:"has_alerts"`
	CreatedAt        time.Time              `json:"createdAt" db:"created_at"`
	UpdatedAt        time.Time              `json:"updatedAt" db:"updated_at"`
	
	// Related data
	TemperatureReadings []TemperatureReading `json:"temperatureReadings,omitempty"`
	Alerts              []Alert              `json:"alerts,omitempty"`
}

// GasLevel constants
const (
	GasLevelFull   = "Full"
	GasLevel3Q     = "3/4"
	GasLevelHalf   = "1/2"
	GasLevelQuarter = "1/4"
	GasLevelEmpty  = "Empty"
)

// Area constants (common trailer areas)
const (
	AreaPAD = "PAD"
	AreaMP  = "MP"
)

// CaptureMethod constants
const (
	CaptureModeManual   = "manual"
	CaptureModeGPS      = "gps"
	CaptureModeFallback = "fallback"
)

// TemperatureReading represents a compartment temperature reading
type TemperatureReading struct {
	ID                int      `json:"id" db:"id"`
	TrailerID         int      `json:"trailerId" db:"trailer_id"`
	CompartmentNumber int      `json:"compartmentNumber" db:"compartment_number"`
	SetpointTemp      *float64 `json:"setpointTemp,omitempty" db:"setpoint_temp"`
	ActualTemp        *float64 `json:"actualTemp,omitempty" db:"actual_temp"`
	TempVariance      *float64 `json:"tempVariance,omitempty" db:"temp_variance"`
	IsWithinRange     bool     `json:"isWithinRange" db:"is_within_range"`
	CreatedAt         time.Time `json:"createdAt" db:"created_at"`
}

// Alert represents a business rule violation alert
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
	Trailer *Trailer `json:"trailer,omitempty"`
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
	SeverityHigh   = "high"
	SeverityMedium = "medium"
	SeverityLow    = "low"
)

// AuditLog represents a change tracking record
type AuditLog struct {
	ID         int             `json:"id" db:"id"`
	TableName  string          `json:"tableName" db:"table_name"`
	RecordID   int             `json:"recordId" db:"record_id"`
	Action     string          `json:"action" db:"action"`
	OldValues  *map[string]any `json:"oldValues,omitempty" db:"old_values"`
	NewValues  *map[string]any `json:"newValues,omitempty" db:"new_values"`
	UserID     int             `json:"userId" db:"user_id"`
	UserIP     *string         `json:"userIp,omitempty" db:"user_ip"`
	UserAgent  *string         `json:"userAgent,omitempty" db:"user_agent"`
	CreatedAt  time.Time       `json:"createdAt" db:"created_at"`
}

// AuditAction constants
const (
	AuditActionCreate = "create"
	AuditActionUpdate = "update"
	AuditActionDelete = "delete"
)

// AppSetting represents application configuration
type AppSetting struct {
	ID          int       `json:"id" db:"id"`
	Key         string    `json:"key" db:"key"`
	Value       string    `json:"value" db:"value"`
	DataType    string    `json:"dataType" db:"data_type"`
	Description *string   `json:"description,omitempty" db:"description"`
	IsSystem    bool      `json:"isSystem" db:"is_system"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

// SettingDataType constants
const (
	DataTypeString  = "string"
	DataTypeNumber  = "number"
	DataTypeBoolean = "boolean"
	DataTypeJSON    = "json"
)

// API Response structures

// APIResponse represents a standard API response
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorDetails `json:"error,omitempty"`
	Meta    *ResponseMeta `json:"meta,omitempty"`
}

// ErrorDetails represents error information
type ErrorDetails struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// ResponseMeta represents pagination and other metadata
type ResponseMeta struct {
	Page       int `json:"page,omitempty"`
	PerPage    int `json:"perPage,omitempty"`
	Total      int `json:"total,omitempty"`
	TotalPages int `json:"totalPages,omitempty"`
}

// Request/Response DTOs

// CreateInspectionRequest represents the request to create a new inspection
type CreateInspectionRequest struct {
	Title     string  `json:"title" validate:"required,max=255"`
	RouteType *string `json:"routeType,omitempty" validate:"omitempty,oneof=morning_route evening_route special_inspection"`
	Notes     *string `json:"notes,omitempty" validate:"omitempty,max=1000"`
}

// UpdateInspectionRequest represents the request to update an inspection
type UpdateInspectionRequest struct {
	Title  *string `json:"title,omitempty" validate:"omitempty,max=255"`
	Notes  *string `json:"notes,omitempty" validate:"omitempty,max=1000"`
	Status *string `json:"status,omitempty" validate:"omitempty,oneof=draft submitted reviewed approved"`
}

// CreateTrailerRequest represents the request to add a trailer to an inspection
type CreateTrailerRequest struct {
	TrailerNumber       string                     `json:"trailerNumber" validate:"required,max=50"`
	Area                string                     `json:"area" validate:"required,max=50"`
	SlotNumber          *int                       `json:"slotNumber,omitempty" validate:"omitempty,min=1"`
	GasLevel            string                     `json:"gasLevel" validate:"required,oneof=Full 3/4 1/2 1/4 Empty"`
	Notes               *string                    `json:"notes,omitempty" validate:"omitempty,max=1000"`
	GPSLatitude         *float64                   `json:"gpsLatitude,omitempty" validate:"omitempty,min=-90,max=90"`
	GPSLongitude        *float64                   `json:"gpsLongitude,omitempty" validate:"omitempty,min=-180,max=180"`
	GPSAccuracy         *float64                   `json:"gpsAccuracy,omitempty" validate:"omitempty,min=0"`
	TemperatureReadings []CreateTemperatureRequest `json:"temperatureReadings" validate:"required,min=1,dive"`
}

// CreateTemperatureRequest represents a temperature reading in a trailer request
type CreateTemperatureRequest struct {
	CompartmentNumber int     `json:"compartmentNumber" validate:"required,min=1"`
	SetpointTemp      float64 `json:"setpointTemp" validate:"required"`
	ActualTemp        float64 `json:"actualTemp" validate:"required"`
}

// Helper methods for JSON marshaling of custom types

// Value implements driver.Valuer for map[string]any (used in AuditLog)
func (m map[string]any) Value() (driver.Value, error) {
	return json.Marshal(m)
}

// Scan implements sql.Scanner for map[string]any
func (m *map[string]any) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("cannot scan non-bytes into map[string]any")
	}

	return json.Unmarshal(bytes, m)
}

// Utility functions

// GetGasLevelNumeric converts gas level string to numeric value
func GetGasLevelNumeric(gasLevel string) float64 {
	switch gasLevel {
	case GasLevelFull:
		return 1.0
	case GasLevel3Q:
		return 0.75
	case GasLevelHalf:
		return 0.5
	case GasLevelQuarter:
		return 0.25
	case GasLevelEmpty:
		return 0.0
	default:
		return 0.0
	}
}

// IsLowGas checks if gas level is at or below threshold
func IsLowGas(gasLevel string, threshold float64) bool {
	return GetGasLevelNumeric(gasLevel) <= threshold
}

// CalculateTempVariance calculates temperature variance
func CalculateTempVariance(actual, setpoint float64) float64 {
	return actual - setpoint
}

// IsTemperatureOutOfRange checks if temperature variance exceeds threshold
func IsTemperatureOutOfRange(variance, threshold float64) bool {
	if variance < 0 {
		variance = -variance // Use absolute value
	}
	return variance >= threshold
}

// MenuItem represents a menu item for a food trailer
type MenuItem struct {
	ID          int     `json:"id" db:"id"`
	Name        string  `json:"name" db:"name"`
	Description string  `json:"description" db:"description"`
	Price       float64 `json:"price" db:"price"`
	Category    string  `json:"category" db:"category"`
	Available   bool    `json:"available" db:"available"`
	ImageURL    *string `json:"imageUrl,omitempty" db:"image_url"`
	TrailerID   int     `json:"trailerId" db:"trailer_id"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

// CustomerInfo represents customer contact information for an order
type CustomerInfo struct {
	Phone string  `json:"phone" db:"phone"`
	Notes *string `json:"notes,omitempty" db:"notes"`
}

// Value implements driver.Valuer for database storage
func (c CustomerInfo) Value() (driver.Value, error) {
	return json.Marshal(c)
}

// Scan implements sql.Scanner for database retrieval
func (c *CustomerInfo) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("cannot scan non-bytes into CustomerInfo")
	}

	return json.Unmarshal(bytes, c)
}

// Order represents a customer order
type Order struct {
	ID             int            `json:"id" db:"id"`
	TrailerID      int            `json:"trailerId" db:"trailer_id"`
	UserID         int            `json:"userId" db:"user_id"`
	Status         string         `json:"status" db:"status"`
	Total          float64        `json:"total" db:"total"`
	CustomerInfo   CustomerInfo   `json:"customerInfo" db:"customer_info"`
	EstimatedTime  *int           `json:"estimatedTime,omitempty" db:"estimated_time"`
	CreatedAt      time.Time      `json:"createdAt" db:"created_at"`
	UpdatedAt      time.Time      `json:"updatedAt" db:"updated_at"`
	
	// Related data (loaded separately)
	Items   []OrderItem   `json:"items,omitempty"`
	Trailer *FoodTrailer  `json:"trailer,omitempty"`
	User    *User         `json:"user,omitempty"`
}

// OrderStatus constants
const (
	OrderStatusPending   = "pending"
	OrderStatusConfirmed = "confirmed"
	OrderStatusPreparing = "preparing"
	OrderStatusReady     = "ready"
	OrderStatusCompleted = "completed"
	OrderStatusCancelled = "cancelled"
)

// OrderItem represents an item within an order
type OrderItem struct {
	ID                  int       `json:"id" db:"id"`
	OrderID             int       `json:"orderId" db:"order_id"`
	MenuItemID          int       `json:"menuItemId" db:"menu_item_id"`
	Quantity            int       `json:"quantity" db:"quantity"`
	Price               float64   `json:"price" db:"price"`
	SpecialInstructions *string   `json:"specialInstructions,omitempty" db:"special_instructions"`
	CreatedAt           time.Time `json:"createdAt" db:"created_at"`
	
	// Related data (loaded separately)
	MenuItem *MenuItem `json:"menuItem,omitempty"`
}

// CreateUserRequest represents the request to create a new user
type CreateUserRequest struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
	FirstName string `json:"firstName" validate:"required"`
	LastName  string `json:"lastName" validate:"required"`
}

// LoginRequest represents a login request
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// UpdateUserRequest represents a request to update user information
type UpdateUserRequest struct {
	FirstName *string `json:"firstName,omitempty"`
	LastName  *string `json:"lastName,omitempty"`
	Phone     *string `json:"phone,omitempty"`
}

// CreateTrailerRequest represents a request to create a new food trailer
type CreateTrailerRequest struct {
	Name        string   `json:"name" validate:"required"`
	Description string   `json:"description" validate:"required"`
	Cuisine     string   `json:"cuisine" validate:"required"`
	Location    Location `json:"location" validate:"required"`
	Hours       Hours    `json:"hours" validate:"required"`
	ImageURL    *string  `json:"imageUrl,omitempty"`
}

// UpdateTrailerRequest represents a request to update a food trailer
type UpdateTrailerRequest struct {
	Name        *string   `json:"name,omitempty"`
	Description *string   `json:"description,omitempty"`
	Cuisine     *string   `json:"cuisine,omitempty"`
	Location    *Location `json:"location,omitempty"`
	Status      *string   `json:"status,omitempty"`
	Hours       *Hours    `json:"hours,omitempty"`
	ImageURL    *string   `json:"imageUrl,omitempty"`
}

// CreateMenuItemRequest represents a request to create a menu item
type CreateMenuItemRequest struct {
	Name        string  `json:"name" validate:"required"`
	Description string  `json:"description" validate:"required"`
	Price       float64 `json:"price" validate:"required,gt=0"`
	Category    string  `json:"category" validate:"required"`
	Available   bool    `json:"available"`
	ImageURL    *string `json:"imageUrl,omitempty"`
}

// UpdateMenuItemRequest represents a request to update a menu item
type UpdateMenuItemRequest struct {
	Name        *string  `json:"name,omitempty"`
	Description *string  `json:"description,omitempty"`
	Price       *float64 `json:"price,omitempty"`
	Category    *string  `json:"category,omitempty"`
	Available   *bool    `json:"available,omitempty"`
	ImageURL    *string  `json:"imageUrl,omitempty"`
}

// CreateOrderRequest represents a request to create an order
type CreateOrderRequest struct {
	TrailerID    int                      `json:"trailerId" validate:"required"`
	Items        []CreateOrderItemRequest `json:"items" validate:"required,dive"`
	CustomerInfo CustomerInfo             `json:"customerInfo" validate:"required"`
}

// CreateOrderItemRequest represents an item in a create order request
type CreateOrderItemRequest struct {
	MenuItemID          int     `json:"menuItemId" validate:"required"`
	Quantity            int     `json:"quantity" validate:"required,gt=0"`
	SpecialInstructions *string `json:"specialInstructions,omitempty"`
}

// UpdateOrderStatusRequest represents a request to update order status
type UpdateOrderStatusRequest struct {
	Status        string `json:"status" validate:"required"`
	EstimatedTime *int   `json:"estimatedTime,omitempty"`
}

// PaginationQuery represents pagination parameters
type PaginationQuery struct {
	Page  int `query:"page" validate:"min=1"`
	Limit int `query:"limit" validate:"min=1,max=100"`
}

// DefaultPaginationQuery returns default pagination values
func DefaultPaginationQuery() PaginationQuery {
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