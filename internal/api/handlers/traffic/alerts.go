package traffic

import (
	"errors"
	"strconv"
	"strings"

	"github.com/Autumn-27/ScopeSentry/internal/api/response"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	alertservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/alerts"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service alertservice.Service
}

func NewHandler(service alertservice.Service) *Handler {
	return &Handler{service: service}
}

// SearchAlerts searches read-only traffic alerts.
// @Summary Search traffic alerts
// @Tags Traffic
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.TrafficAlertSearchRequest true "Search filters"
// @Success 200 {object} response.SuccessResponse{data=response.PageResponse}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 404 {object} response.NotFoundResponse
// @Failure 500 {object} response.InternalServerErrorResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/alerts/search [post]
func (handler *Handler) SearchAlerts(c *gin.Context) {
	var request models.TrafficAlertSearchRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "api.traffic.bad_request", err)
		return
	}
	page, err := handler.service.SearchAlerts(c.Request.Context(), request)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Success(c, response.PageResponse{
		Total:    page.Total,
		List:     page.List,
		Page:     page.Page,
		PageSize: page.PageSize,
	}, "api.traffic.success")
}

// GetAlertDetail returns one alert and its bounded traffic evidence.
// @Summary Get traffic alert detail
// @Tags Traffic
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "Alert ID"
// @Param occurredAt query string true "Alert time (yyyy-MM-dd HH:mm:ss)"
// @Success 200 {object} response.SuccessResponse{data=models.TrafficAlertDetail}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 404 {object} response.NotFoundResponse
// @Failure 500 {object} response.InternalServerErrorResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/alerts/{id} [get]
func (handler *Handler) GetAlertDetail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "api.bad_request.id", errors.New("invalid traffic alert id"))
		return
	}
	occurredAt := strings.TrimSpace(c.Query("occurredAt"))
	if occurredAt == "" {
		response.BadRequest(c, "api.traffic.bad_request", errors.New("occurredAt is required"))
		return
	}
	detail, err := handler.service.GetAlertDetail(c.Request.Context(), id, occurredAt)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Success(c, detail, "api.traffic.success")
}

func writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, alertservice.ErrInvalidArgument):
		response.BadRequest(c, "api.traffic.bad_request", err)
	case errors.Is(err, alertservice.ErrAlertNotFound):
		response.NotFound(c, "api.traffic.not_found", nil)
	case errors.Is(err, alertservice.ErrServiceUnavailable):
		response.ServiceUnavailable(c, "api.traffic.unavailable")
	default:
		// Do not pass repository, SQL, DSN, or payload details to the shared response logger.
		response.InternalServerError(c, "api.traffic.internal_error", errors.New("traffic request failed"))
	}
}
