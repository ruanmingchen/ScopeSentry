package traffic

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/Autumn-27/ScopeSentry/internal/api/response"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	flowservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/flows"
	"github.com/gin-gonic/gin"
)

type FlowHandler struct {
	service flowservice.Service
}

func NewFlowHandler(service flowservice.Service) *FlowHandler {
	return &FlowHandler{service: service}
}

// SearchFlows searches read-only network flow records.
// @Summary Search network flows
// @Tags Traffic
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.TrafficFlowSearchRequest true "Search filters"
// @Success 200 {object} response.SuccessResponse{data=response.PageResponse}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 404 {object} response.NotFoundResponse
// @Failure 500 {object} response.InternalServerErrorResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/flows/search [post]
func (handler *FlowHandler) SearchFlows(c *gin.Context) {
	var request models.TrafficFlowSearchRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "api.traffic.bad_request", err)
		return
	}
	page, err := handler.service.SearchFlows(c.Request.Context(), request)
	if err != nil {
		writeFlowServiceError(c, err)
		return
	}
	response.Success(c, response.PageResponse{
		Total:    page.Total,
		List:     page.List,
		Page:     page.Page,
		PageSize: page.PageSize,
	}, "api.traffic.success")
}

// GetFlowDetail returns one flow and a bounded transaction page.
// @Summary Get network flow detail
// @Tags Traffic
// @Produce json
// @Security ApiKeyAuth
// @Param flowId path int true "Flow ID"
// @Param flowTime query string true "Flow time (yyyy-MM-dd HH:mm:ss)"
// @Param txPage query int false "Transaction page" default(1)
// @Param txPageSize query int false "Transaction page size" default(100) maximum(200)
// @Success 200 {object} response.SuccessResponse{data=models.TrafficFlowDetail}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 404 {object} response.NotFoundResponse
// @Failure 500 {object} response.InternalServerErrorResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/flows/{flowId} [get]
func (handler *FlowHandler) GetFlowDetail(c *gin.Context) {
	flowID, err := strconv.ParseUint(c.Param("flowId"), 10, 64)
	if err != nil || flowID == 0 {
		response.BadRequest(c, "api.bad_request.id", errors.New("invalid traffic flow id"))
		return
	}
	flowTime := strings.TrimSpace(c.Query("flowTime"))
	if flowTime == "" {
		response.BadRequest(c, "api.traffic.bad_request", errors.New("flowTime is required"))
		return
	}
	txPage, err := positiveQueryInt(c, "txPage")
	if err != nil {
		response.BadRequest(c, "api.bad_request.page", err)
		return
	}
	txPageSize, err := positiveQueryInt(c, "txPageSize")
	if err != nil {
		response.BadRequest(c, "api.bad_request.size", err)
		return
	}
	detail, err := handler.service.GetFlowDetail(c.Request.Context(), flowID, flowTime, txPage, txPageSize)
	if err != nil {
		writeFlowServiceError(c, err)
		return
	}
	response.Success(c, detail, "api.traffic.success")
}

func positiveQueryInt(c *gin.Context, name string) (int, error) {
	value := strings.TrimSpace(c.Query(name))
	if value == "" {
		return 0, nil
	}
	number, err := strconv.Atoi(value)
	if err != nil || number < 1 {
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}
	return number, nil
}

func writeFlowServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, flowservice.ErrInvalidArgument):
		response.BadRequest(c, "api.traffic.bad_request", err)
	case errors.Is(err, flowservice.ErrFlowNotFound):
		response.NotFound(c, "api.traffic.flow_not_found", nil)
	case errors.Is(err, flowservice.ErrServiceUnavailable):
		response.ServiceUnavailable(c, "api.traffic.unavailable")
	default:
		response.InternalServerError(c, "api.traffic.internal_error", errors.New("traffic flow request failed"))
	}
}
