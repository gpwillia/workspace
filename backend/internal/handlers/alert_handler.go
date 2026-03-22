package handlers

import (
	"strconv"

	"az-food-trailer-temp/backend/internal/services"

	"github.com/gofiber/fiber/v2"
)

// AlertHandler handles alert-related HTTP requests
type AlertHandler struct {
	alertService      *services.AlertService
	inspectionService *services.InspectionService
}

// NewAlertHandler creates a new alert handler
func NewAlertHandler(alertService *services.AlertService, inspectionService *services.InspectionService) *AlertHandler {
	return &AlertHandler{
		alertService:      alertService,
		inspectionService: inspectionService,
	}
}

// GetActiveAlerts retrieves all active (unresolved) alerts
// @Summary Get active alerts
// @Description Get all unresolved alerts across all inspections for the logged-in inspector
// @Tags alerts
// @Produce json
// @Param limit query int false "Limit number of results" default(20)
// @Param offset query int false "Offset for pagination" default(0)
// @Success 200 {object} AlertsResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /alerts [get]
func (h *AlertHandler) GetActiveAlerts(c *fiber.Ctx) error {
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

	alerts, err := h.alertService.GetActiveAlerts(limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to get active alerts",
			"message": err.Error(),
		})
	}

	// Filter alerts to only show those from the security guard's own inspections
	InspectorID := c.Locals("userID").(int)
	filteredAlerts := []interface{}{}

	for _, alert := range alerts {
		// Get inspection to verify ownership
		inspection, err := h.inspectionService.GetInspection(alert.InspectionID, false)
		if err == nil && inspection.InspectorID == InspectorID {
			filteredAlerts = append(filteredAlerts, alert)
		}
	}

	return c.JSON(fiber.Map{
		"data":   filteredAlerts,
		"limit":  limit,
		"offset": offset,
		"count":  len(filteredAlerts),
	})
}

// GetAlert retrieves a specific alert by ID
// @Summary Get an alert
// @Description Get alert details by ID
// @Tags alerts
// @Produce json
// @Param id path int true "Alert ID"
// @Success 200 {object} models.Alert
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /alerts/{id} [get]
func (h *AlertHandler) GetAlert(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse alert ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid alert ID",
			"message": "Alert ID must be a number",
		})
	}

	alert, err := h.alertService.GetAlert(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Alert not found",
			"message": err.Error(),
		})
	}

	// Verify inspector owns the inspection that contains this alert
	inspection, err := h.inspectionService.GetInspection(alert.InspectionID, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Associated inspection not found",
			"message": err.Error(),
		})
	}

	if inspection.InspectorID != InspectorID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Forbidden",
			"message": "You can only access alerts from your own inspections",
		})
	}

	return c.JSON(alert)
}

// ResolveAlert marks an alert as resolved
// @Summary Resolve an alert
// @Description Mark an alert as resolved
// @Tags alerts
// @Produce json
// @Param id path int true "Alert ID"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /alerts/{id}/resolve [put]
func (h *AlertHandler) ResolveAlert(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse alert ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid alert ID",
			"message": "Alert ID must be a number",
		})
	}

	// Get alert to verify ownership
	alert, err := h.alertService.GetAlert(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Alert not found",
			"message": err.Error(),
		})
	}

	// Verify inspector owns the inspection that contains this alert
	inspection, err := h.inspectionService.GetInspection(alert.InspectionID, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Associated inspection not found",
			"message": err.Error(),
		})
	}

	if inspection.InspectorID != InspectorID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Forbidden",
			"message": "You can only resolve alerts from your own inspections",
		})
	}

	err = h.alertService.ResolveAlert(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to resolve alert",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Alert resolved successfully",
		"status":  "resolved",
	})
}

// AcknowledgeAlert marks an alert as acknowledged
// @Summary Acknowledge an alert
// @Description Mark an alert as acknowledged by the inspector
// @Tags alerts
// @Produce json
// @Param id path int true "Alert ID"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /alerts/{id}/acknowledge [put]
func (h *AlertHandler) AcknowledgeAlert(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse alert ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid alert ID",
			"message": "Alert ID must be a number",
		})
	}

	// Get alert to verify ownership
	alert, err := h.alertService.GetAlert(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Alert not found",
			"message": err.Error(),
		})
	}

	// Verify inspector owns the inspection that contains this alert
	inspection, err := h.inspectionService.GetInspection(alert.InspectionID, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Associated inspection not found",
			"message": err.Error(),
		})
	}

	if inspection.InspectorID != InspectorID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Forbidden",
			"message": "You can only acknowledge alerts from your own inspections",
		})
	}

	err = h.alertService.AcknowledgeAlert(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to acknowledge alert",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Alert acknowledged successfully",
		"status":  "acknowledged",
	})
}

// GetAlertSummary gets alert summary statistics for an inspection
// @Summary Get alert summary
// @Description Get summary statistics for alerts in a specific inspection
// @Tags alerts
// @Produce json
// @Param inspection_id query int true "Inspection ID"
// @Success 200 {object} services.AlertSummary
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /alerts/summary [get]
func (h *AlertHandler) GetAlertSummary(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse inspection ID from query parameter
	inspectionID := c.QueryInt("inspection_id", 0)
	if inspectionID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Missing inspection_id",
			"message": "inspection_id query parameter is required",
		})
	}

	// Verify inspector owns this inspection
	inspection, err := h.inspectionService.GetInspection(inspectionID, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Inspection not found",
			"message": err.Error(),
		})
	}

	if inspection.InspectorID != InspectorID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Forbidden",
			"message": "You can only access alert summaries from your own inspections",
		})
	}

	summary, err := h.alertService.GetAlertSummary(inspectionID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to get alert summary",
			"message": err.Error(),
		})
	}

	return c.JSON(summary)
}

// AlertsResponse represents the response for alerts list
type AlertsResponse struct {
	Data   interface{} `json:"data"`
	Limit  int         `json:"limit"`
	Offset int         `json:"offset"`
	Count  int         `json:"count"`
}
