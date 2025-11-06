package handlers

import (
	"net/http"

	"hrms/internal/config"
	"hrms/internal/models"
	"hrms/internal/service"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

// EmployeeHandler handles employee HTTP requests
type EmployeeHandler struct {
	service service.EmployeeService
	cfg     *config.Config
}

// NewEmployeeHandler creates a new employee handler
func NewEmployeeHandler(service service.EmployeeService, cfg *config.Config) *EmployeeHandler {
	return &EmployeeHandler{
		service: service,
		cfg:     cfg,
	}
}

// Create handles employee creation
// @Summary Create employees
// @Description Create one or more employees
// @Tags employees
// @Accept json
// @Produce json
// @Param request body models.EmployeeRequest true "Employee Request"
// @Success 202 {object} models.EmployeeResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /employees/_create [post]
func (h *EmployeeHandler) Create(c *gin.Context) {
	var req models.EmployeeRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendErrorResponse(c, http.StatusBadRequest, "HRMS_INVALID_REQUEST", "Invalid request body", err)
		return
	}

	resp, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusAccepted, resp)
}

// Update handles employee update
// @Summary Update employees
// @Description Update one or more employees
// @Tags employees
// @Accept json
// @Produce json
// @Param request body models.EmployeeRequest true "Employee Request"
// @Success 202 {object} models.EmployeeResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /employees/_update [post]
func (h *EmployeeHandler) Update(c *gin.Context) {
	var req models.EmployeeRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendErrorResponse(c, http.StatusBadRequest, "HRMS_INVALID_REQUEST", "Invalid request body", err)
		return
	}

	resp, err := h.service.Update(c.Request.Context(), &req)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusAccepted, resp)
}

// Search handles employee search
// @Summary Search employees
// @Description Search employees based on criteria
// @Tags employees
// @Accept json
// @Produce json
// @Param tenantId query string true "Tenant ID"
// @Param codes query []string false "Employee Codes"
// @Param uuids query []string false "Employee UUIDs"
// @Param departments query []string false "Departments"
// @Param designations query []string false "Designations"
// @Param offset query int false "Offset"
// @Param limit query int false "Limit"
// @Param request body models.RequestInfo true "Request Info"
// @Success 200 {object} models.EmployeeResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /employees/_search [post]
func (h *EmployeeHandler) Search(c *gin.Context) {
	var reqInfo struct {
		RequestInfo models.RequestInfo `json:"RequestInfo"`
	}

	if err := c.ShouldBindJSON(&reqInfo); err != nil {
		h.sendErrorResponse(c, http.StatusBadRequest, "HRMS_INVALID_REQUEST", "Invalid request body", err)
		return
	}

	var criteria models.EmployeeSearchCriteria
	if err := c.ShouldBindQuery(&criteria); err != nil {
		h.sendErrorResponse(c, http.StatusBadRequest, "HRMS_INVALID_CRITERIA", "Invalid search criteria", err)
		return
	}

	resp, err := h.service.Search(c.Request.Context(), &reqInfo.RequestInfo, &criteria)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// Count handles employee count
// @Summary Count employees
// @Description Get employee count by status
// @Tags employees
// @Accept json
// @Produce json
// @Param tenantId query string true "Tenant ID"
// @Param request body models.RequestInfo true "Request Info"
// @Success 200 {object} models.EmployeeCountResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /employees/_count [post]
func (h *EmployeeHandler) Count(c *gin.Context) {
	tenantID := c.Query("tenantId")
	if tenantID == "" {
		h.sendErrorResponse(c, http.StatusBadRequest, "HRMS_INVALID_TENANT", "Tenant ID is required", nil)
		return
	}

	count, err := h.service.Count(c.Request.Context(), tenantID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	resp := models.EmployeeCountResponse{
		ResponseInfo: models.ResponseInfo{
			Status: "successful",
		},
		EmployeeCount: *count,
	}

	c.JSON(http.StatusOK, resp)
}

// sendErrorResponse sends error response
func (h *EmployeeHandler) sendErrorResponse(c *gin.Context, statusCode int, code, message string, err error) {
	description := message
	if err != nil {
		description = err.Error()
	}

	log.WithFields(log.Fields{
		"code":    code,
		"message": message,
		"error":   err,
	}).Error("Request failed")

	errResp := models.ErrorResponse{
		ResponseInfo: models.ResponseInfo{
			Status: "failed",
		},
		Errors: []models.Error{
			{
				Code:        code,
				Message:     message,
				Description: description,
			},
		},
	}

	c.JSON(statusCode, errResp)
}

// handleServiceError handles service errors
func (h *EmployeeHandler) handleServiceError(c *gin.Context, err error) {
	log.WithError(err).Error("Service error")
	h.sendErrorResponse(c, http.StatusInternalServerError, "HRMS_INTERNAL_ERROR", "Internal server error", err)
}
