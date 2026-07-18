package traffic

import (
	"context"
	"errors"

	"github.com/Autumn-27/ScopeSentry/internal/api/response"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	analyticsservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/analytics"
	"github.com/gin-gonic/gin"
)

type AnalyticsHandler struct {
	service analyticsservice.DashboardService
}

func NewAnalyticsHandler(service analyticsservice.DashboardService) *AnalyticsHandler {
	return &AnalyticsHandler{service: service}
}

// Overview returns traffic KPIs, trend, top sources and latest alerts on one window.
// @Summary Get traffic dashboard overview
// @Tags Traffic
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.TrafficAnalyticsRequest true "Analytics window"
// @Success 200 {object} response.SuccessResponse{data=models.TrafficOverview}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 500 {object} response.InternalServerErrorResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/dashboard/overview [post]
func (handler *AnalyticsHandler) Overview(c *gin.Context) {
	handler.execute(c, func(ctx context.Context, request models.TrafficAnalyticsRequest) (any, error) {
		return handler.service.Overview(ctx, request)
	})
}

// SourceProfiles returns explicit-total TopN traffic source profiles.
// @Summary Get traffic source profiles
// @Tags Traffic
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.TrafficAnalyticsRequest true "Analytics window"
// @Success 200 {object} response.SuccessResponse{data=models.TrafficSourceProfiles}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 500 {object} response.InternalServerErrorResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/dashboard/source-profiles [post]
func (handler *AnalyticsHandler) SourceProfiles(c *gin.Context) {
	handler.execute(c, func(ctx context.Context, request models.TrafficAnalyticsRequest) (any, error) {
		return handler.service.SourceProfiles(ctx, request)
	})
}

// LoginAnalysis returns supported HTTP login analysis and unsupported protocol metadata.
// @Summary Get traffic login analysis
// @Tags Traffic
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.TrafficAnalyticsRequest true "Analytics window"
// @Success 200 {object} response.SuccessResponse{data=models.TrafficLoginAnalysis}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 500 {object} response.InternalServerErrorResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/dashboard/login-analysis [post]
func (handler *AnalyticsHandler) LoginAnalysis(c *gin.Context) {
	handler.execute(c, func(ctx context.Context, request models.TrafficAnalyticsRequest) (any, error) {
		return handler.service.LoginAnalysis(ctx, request)
	})
}

// WorkbenchKPI returns verifiable workbench_data daily KPI values.
// @Summary Get traffic workbench KPI
// @Tags Traffic
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.TrafficAnalyticsRequest true "Analytics window"
// @Success 200 {object} response.SuccessResponse{data=models.TrafficWorkbenchKPI}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 500 {object} response.InternalServerErrorResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/dashboard/workbench-kpi [post]
func (handler *AnalyticsHandler) WorkbenchKPI(c *gin.Context) {
	handler.execute(c, func(ctx context.Context, request models.TrafficAnalyticsRequest) (any, error) {
		return handler.service.WorkbenchKPI(ctx, request)
	})
}

// LatestDisposition returns recent read-only block_host disposition records.
// @Summary Get latest traffic dispositions
// @Tags Traffic
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.TrafficAnalyticsRequest true "Analytics window"
// @Success 200 {object} response.SuccessResponse{data=models.TrafficLatestDisposition}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 500 {object} response.InternalServerErrorResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/dashboard/latest-disposition [post]
func (handler *AnalyticsHandler) LatestDisposition(c *gin.Context) {
	handler.execute(c, func(ctx context.Context, request models.TrafficAnalyticsRequest) (any, error) {
		return handler.service.LatestDisposition(ctx, request)
	})
}

// Statistics returns the traffic statistics report with metric definitions.
// @Summary Get traffic statistics report
// @Tags Traffic
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.TrafficAnalyticsRequest true "Analytics window"
// @Success 200 {object} response.SuccessResponse{data=models.TrafficStatisticsReport}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 500 {object} response.InternalServerErrorResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/dashboard/stats-report [post]
func (handler *AnalyticsHandler) Statistics(c *gin.Context) {
	handler.execute(c, func(ctx context.Context, request models.TrafficAnalyticsRequest) (any, error) {
		return handler.service.Statistics(ctx, request)
	})
}

type analyticsOperation func(context.Context, models.TrafficAnalyticsRequest) (any, error)

func (handler *AnalyticsHandler) execute(c *gin.Context, operation analyticsOperation) {
	var request models.TrafficAnalyticsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "api.traffic.analytics.bad_request", err)
		return
	}
	result, err := operation(c.Request.Context(), request)
	if err != nil {
		writeAnalyticsServiceError(c, err)
		return
	}
	response.Success(c, result, "api.traffic.analytics.success")
}

func writeAnalyticsServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, analyticsservice.ErrInvalidArgument):
		response.BadRequest(c, "api.traffic.analytics.bad_request", err)
	case errors.Is(err, analyticsservice.ErrServiceUnavailable):
		response.ServiceUnavailable(c, "api.traffic.analytics.unavailable")
	default:
		response.InternalServerError(c, "api.traffic.analytics.internal_error", errors.New("traffic analytics request failed"))
	}
}
