package handlers

import (
	"strconv"

	"az-food-trailer-temp/backend/internal/services"

	"github.com/gofiber/fiber/v2"
)

// TrailerHandler handles trailer-related HTTP requests
type TrailerHandler struct {
	trailerService    *services.TrailerService
	inspectionService *services.InspectionService
	alertService      *services.AlertService
}

// NewTrailerHandler creates a new trailer handler
func NewTrailerHandler(trailerService *services.TrailerService, inspectionService *services.InspectionService, alertService *services.AlertService) *TrailerHandler {
	return &TrailerHandler{
		trailerService:    trailerService,
		inspectionService: inspectionService,
		alertService:      alertService,
	}
}

// CreateTrailer creates a new trailer in an inspection
// @Summary Create a new trailer
// @Description Create a new trailer record in an inspection with temperature readings
// @Tags trailers
// @Accept json
// @Produce json
// @Param inspection_id path int true "Inspection ID"
// @Param trailer body services.CreateTrailerRequest true "Trailer data"
// @Success 201 {object} models.Trailer
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /inspections/{inspection_id}/trailers [post]
func (h *TrailerHandler) CreateTrailer(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse inspection ID
	inspectionID, err := strconv.Atoi(c.Params("inspection_id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid inspection ID",
			"message": "Inspection ID must be a number",
		})
	}

	// Verify security guard owns this inspection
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
			"message": "You can only add trailers to your own inspections",
		})
	}

	// Check if inspection is still in draft mode
	if inspection.Status != "draft" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid inspection status",
			"message": "Cannot add trailers to submitted inspections",
		})
	}

	var req services.CreateTrailerRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
	}

	trailer, err := h.trailerService.CreateTrailer(inspectionID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to create trailer",
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(trailer)
}

// GetTrailer retrieves a trailer by ID
// @Summary Get a trailer
// @Description Get trailer details with optional temperature readings
// @Tags trailers
// @Produce json
// @Param id path int true "Trailer ID"
// @Param include_temperatures query bool false "Include temperature readings"
// @Success 200 {object} models.Trailer
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /trailers/{id} [get]
func (h *TrailerHandler) GetTrailer(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse trailer ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid trailer ID",
			"message": "Trailer ID must be a number",
		})
	}

	// Parse query parameters
	includeTemperatures := c.QueryBool("include_temperatures", true)

	trailer, err := h.trailerService.GetTrailer(id, includeTemperatures)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Trailer not found",
			"message": err.Error(),
		})
	}

	// Verify security guard owns the inspection that contains this trailer
	inspection, err := h.inspectionService.GetInspection(trailer.InspectionID, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Associated inspection not found",
			"message": err.Error(),
		})
	}

	if inspection.InspectorID != InspectorID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Forbidden",
			"message": "You can only access trailers from your own inspections",
		})
	}

	return c.JSON(trailer)
}

// UpdateTrailer updates an existing trailer
// @Summary Update a trailer
// @Description Update trailer details and temperature readings
// @Tags trailers
// @Accept json
// @Produce json
// @Param id path int true "Trailer ID"
// @Param trailer body services.CreateTrailerRequest true "Updated trailer data"
// @Success 200 {object} models.Trailer
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /trailers/{id} [put]
func (h *TrailerHandler) UpdateTrailer(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse trailer ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid trailer ID",
			"message": "Trailer ID must be a number",
		})
	}

	// Get existing trailer to verify ownership
	existingTrailer, err := h.trailerService.GetTrailer(id, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Trailer not found",
			"message": err.Error(),
		})
	}

	// Verify security guard owns the inspection that contains this trailer
	inspection, err := h.inspectionService.GetInspection(existingTrailer.InspectionID, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Associated inspection not found",
			"message": err.Error(),
		})
	}

	if inspection.InspectorID != InspectorID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Forbidden",
			"message": "You can only update trailers from your own inspections",
		})
	}

	// Check if inspection is still in draft mode
	if inspection.Status != "draft" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid inspection status",
			"message": "Cannot update trailers in submitted inspections",
		})
	}

	var req services.CreateTrailerRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
	}

	trailer, err := h.trailerService.UpdateTrailer(id, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to update trailer",
			"message": err.Error(),
		})
	}

	return c.JSON(trailer)
}

// DeleteTrailer deletes a trailer
// @Summary Delete a trailer
// @Description Delete a trailer and all its related data (temperature readings, alerts)
// @Tags trailers
// @Produce json
// @Param id path int true "Trailer ID"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /trailers/{id} [delete]
func (h *TrailerHandler) DeleteTrailer(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse trailer ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid trailer ID",
			"message": "Trailer ID must be a number",
		})
	}

	// Get existing trailer to verify ownership
	existingTrailer, err := h.trailerService.GetTrailer(id, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Trailer not found",
			"message": err.Error(),
		})
	}

	// Verify security guard owns the inspection that contains this trailer
	inspection, err := h.inspectionService.GetInspection(existingTrailer.InspectionID, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Associated inspection not found",
			"message": err.Error(),
		})
	}

	if inspection.InspectorID != InspectorID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Forbidden",
			"message": "You can only delete trailers from your own inspections",
		})
	}

	// Check if inspection is still in draft mode
	if inspection.Status != "draft" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid inspection status",
			"message": "Cannot delete trailers from submitted inspections",
		})
	}

	err = h.trailerService.DeleteTrailer(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to delete trailer",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Trailer deleted successfully",
	})
}

// GetTrailerStats gets statistics for a trailer
// @Summary Get trailer statistics
// @Description Get statistics and summary information for a trailer
// @Tags trailers
// @Produce json
// @Param id path int true "Trailer ID"
// @Success 200 {object} services.TrailerStats
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /trailers/{id}/stats [get]
func (h *TrailerHandler) GetTrailerStats(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse trailer ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid trailer ID",
			"message": "Trailer ID must be a number",
		})
	}

	// Get existing trailer to verify ownership
	existingTrailer, err := h.trailerService.GetTrailer(id, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Trailer not found",
			"message": err.Error(),
		})
	}

	// Verify security guard owns the inspection that contains this trailer
	inspection, err := h.inspectionService.GetInspection(existingTrailer.InspectionID, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Associated inspection not found",
			"message": err.Error(),
		})
	}

	if inspection.InspectorID != InspectorID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Forbidden",
			"message": "You can only access stats for trailers from your own inspections",
		})
	}

	stats, err := h.trailerService.GetTrailerStats(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to get trailer stats",
			"message": err.Error(),
		})
	}

	return c.JSON(stats)
}

// GetTrailerAlerts gets all alerts for a trailer
// @Summary Get trailer alerts
// @Description Get all alerts generated for a specific trailer
// @Tags trailers
// @Produce json
// @Param id path int true "Trailer ID"
// @Success 200 {array} models.Alert
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /trailers/{id}/alerts [get]
func (h *TrailerHandler) GetTrailerAlerts(c *fiber.Ctx) error {
	// Get security guard ID from JWT token
	InspectorID := c.Locals("userID").(int)

	// Parse trailer ID
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid trailer ID",
			"message": "Trailer ID must be a number",
		})
	}

	// Get existing trailer to verify ownership
	existingTrailer, err := h.trailerService.GetTrailer(id, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Trailer not found",
			"message": err.Error(),
		})
	}

	// Verify security guard owns the inspection that contains this trailer
	inspection, err := h.inspectionService.GetInspection(existingTrailer.InspectionID, false)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Associated inspection not found",
			"message": err.Error(),
		})
	}

	if inspection.InspectorID != InspectorID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Forbidden",
			"message": "You can only access alerts for trailers from your own inspections",
		})
	}

	alerts, err := h.alertService.GetAlertsByTrailer(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to get trailer alerts",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"data":      alerts,
		"trailerId": id,
		"count":     len(alerts),
	})
}
