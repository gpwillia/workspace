package handlers

import (
	"strconv"

	"az-food-trailer-temp/backend/internal/services"

	"github.com/gofiber/fiber/v2"
)

// InspectionHandler handles inspection-related HTTP requests
type InspectionHandler struct {
	inspectionService *services.InspectionService
	trailerService    *services.TrailerService
	alertService      *services.AlertService
}

// NewInspectionHandler creates a new inspection handler
func NewInspectionHandler(inspectionService *services.InspectionService, trailerService *services.TrailerService, alertService *services.AlertService) *InspectionHandler {
	return &InspectionHandler{
		inspectionService: inspectionService,
		trailerService:    trailerService,
		alertService:      alertService,
	}
}

// CreateInspection creates a new inspection
// @Summary Create a new inspection
// @Description Create a new inspection session for a logged-in inspector
// @Tags inspections
// @Accept json
// @Produce json
// @Param inspection body services.CreateInspectionRequest true "Inspection data"
// @Success 201 {object} models.Inspection
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /inspections [post]
func (h *InspectionHandler) CreateInspection(c *fiber.Ctx) error {
	// Get inspector ID from JWT token (middleware should set this)
	inspectorID := c.Locals("userID").(int)

	var req services.CreateInspectionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
	}

	inspection, err := h.inspectionService.CreateInspection(&req, inspectorID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to create inspection",
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(inspection)
}

// GetInspection retrieves an inspection by ID
// @Summary Get an inspection
// @Description Get inspection details with optional trailer and alert data
// @Tags inspections
// @Produce json
// @Param id path int true "Inspection ID"
// @Param include_trailers query bool false "Include trailer data"
// @Success 200 {object} models.Inspection
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /inspections/{id} [get]
func (h *InspectionHandler) GetInspection(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse inspection ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid inspection ID",
			"message": "Inspection ID must be a number",
		})
	}

	// Parse query parameters
	includeTrailers := c.QueryBool("include_trailers", false)

	inspection, err := h.inspectionService.GetInspection(id, includeTrailers)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Inspection not found",
			"message": err.Error(),
		})
	}

	// Verify security guard owns this inspection
	if inspection.InspectorID != InspectorID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Forbidden",
			"message": "You can only access your own inspections",
		})
	}

	return c.JSON(inspection)
}

// GetInspections retrieves inspections for the logged-in inspector
// @Summary Get inspections
// @Description Get list of inspections for the logged-in inspector
// @Tags inspections
// @Produce json
// @Param limit query int false "Limit number of results" default(20)
// @Param offset query int false "Offset for pagination" default(0)
// @Success 200 {array} models.Inspection
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /inspections [get]
func (h *InspectionHandler) GetInspections(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse query parameters
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)

	// Validate limits
	if limit > 100 {
		limit = 100
	}
	if limit < 1 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	inspections, err := h.inspectionService.GetInspectionsByInspector(InspectorID, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to get inspections",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"data":   inspections,
		"limit":  limit,
		"offset": offset,
		"count":  len(inspections),
	})
}

// UpdateInspection updates an inspection
// @Summary Update an inspection
// @Description Update inspection details (only works for draft inspections)
// @Tags inspections
// @Accept json
// @Produce json
// @Param id path int true "Inspection ID"
// @Param inspection body services.CreateInspectionRequest true "Updated inspection data"
// @Success 200 {object} models.Inspection
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /inspections/{id} [put]
func (h *InspectionHandler) UpdateInspection(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse inspection ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid inspection ID",
			"message": "Inspection ID must be a number",
		})
	}

	var req services.CreateInspectionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
	}

	inspection, err := h.inspectionService.UpdateInspection(id, &req, InspectorID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to update inspection",
			"message": err.Error(),
		})
	}

	return c.JSON(inspection)
}

// SubmitInspection submits an inspection for review
// @Summary Submit an inspection
// @Description Submit a draft inspection for review
// @Tags inspections
// @Produce json
// @Param id path int true "Inspection ID"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /inspections/{id}/submit [put]
func (h *InspectionHandler) SubmitInspection(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse inspection ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid inspection ID",
			"message": "Inspection ID must be a number",
		})
	}

	err = h.inspectionService.SubmitInspection(id, InspectorID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to submit inspection",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Inspection submitted successfully",
		"status":  "submitted",
	})
}

// DeleteInspection deletes a draft inspection
// @Summary Delete an inspection
// @Description Delete a draft inspection (only works for draft inspections)
// @Tags inspections
// @Produce json
// @Param id path int true "Inspection ID"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /inspections/{id} [delete]
func (h *InspectionHandler) DeleteInspection(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse inspection ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid inspection ID",
			"message": "Inspection ID must be a number",
		})
	}

	err = h.inspectionService.DeleteInspection(id, InspectorID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to delete inspection",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Inspection deleted successfully",
	})
}

// GetInspectionSummary gets inspection summary with statistics
// @Summary Get inspection summary
// @Description Get inspection summary with trailer and alert statistics
// @Tags inspections
// @Produce json
// @Param id path int true "Inspection ID"
// @Success 200 {object} services.InspectionSummary
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /inspections/{id}/summary [get]
func (h *InspectionHandler) GetInspectionSummary(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse inspection ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid inspection ID",
			"message": "Inspection ID must be a number",
		})
	}

	summary, err := h.inspectionService.GetInspectionSummary(id, InspectorID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to get inspection summary",
			"message": err.Error(),
		})
	}

	return c.JSON(summary)
}

// GetInspectionTrailers gets all trailers for an inspection
// @Summary Get inspection trailers
// @Description Get all trailers for a specific inspection
// @Tags inspections
// @Produce json
// @Param id path int true "Inspection ID"
// @Success 200 {array} models.Trailer
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /inspections/{id}/trailers [get]
func (h *InspectionHandler) GetInspectionTrailers(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse inspection ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid inspection ID",
			"message": "Inspection ID must be a number",
		})
	}

	// Verify security guard owns this inspection
	inspection, err := h.inspectionService.GetInspection(id, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Inspection not found",
			"message": err.Error(),
		})
	}

	if inspection.InspectorID != InspectorID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Forbidden",
			"message": "You can only access trailers from your own inspections",
		})
	}

	trailers, err := h.trailerService.GetTrailersByInspection(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to get trailers",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"data":         trailers,
		"inspectionId": id,
		"count":        len(trailers),
	})
}

// GetInspectionAlerts gets all alerts for an inspection
// @Summary Get inspection alerts
// @Description Get all alerts for a specific inspection
// @Tags inspections
// @Produce json
// @Param id path int true "Inspection ID"
// @Param unresolved_only query bool false "Only show unresolved alerts"
// @Success 200 {array} models.Alert
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /inspections/{id}/alerts [get]
func (h *InspectionHandler) GetInspectionAlerts(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse inspection ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid inspection ID",
			"message": "Inspection ID must be a number",
		})
	}

	// Parse query parameters
	onlyUnresolved := c.QueryBool("unresolved_only", false)

	// Verify security guard owns this inspection
	inspection, err := h.inspectionService.GetInspection(id, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Inspection not found",
			"message": err.Error(),
		})
	}

	if inspection.InspectorID != InspectorID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Forbidden",
			"message": "You can only access alerts from your own inspections",
		})
	}

	alerts, err := h.alertService.GetAlertsByInspection(id, onlyUnresolved)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to get alerts",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"data":           alerts,
		"inspectionId":   id,
		"count":          len(alerts),
		"unresolvedOnly": onlyUnresolved,
	})
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Message string `json:"message"`
}
