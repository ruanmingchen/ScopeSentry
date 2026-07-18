package traffic

import (
	"context"
	"errors"

	apiresponse "github.com/Autumn-27/ScopeSentry/internal/api/response"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	responseservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/response"
	"github.com/gin-gonic/gin"
)

type ResponseReadService interface {
	Search(context.Context, models.BlockQuery) (models.TrafficBlockPage, error)
}

// ResponseHandler intentionally exposes only block_host reads. Block and
// unblock handlers must not be added until the shared LicenseGuard exists.
type ResponseHandler struct {
	service ResponseReadService
}

func NewResponseHandler(service ResponseReadService) *ResponseHandler {
	return &ResponseHandler{service: service}
}

// Search returns all block_host records.
// @Summary Search traffic block records
// @Tags Traffic Response
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.BlockQuery true "Block filters"
// @Success 200 {object} response.SuccessResponse{data=models.TrafficBlockPage}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 403 {object} response.Response
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/blocks/search [post]
func (handler *ResponseHandler) Search(c *gin.Context) {
	handler.search(c, nil)
}

// SearchActive returns active block_host records.
// @Summary Search active traffic block records
// @Tags Traffic Response
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.BlockQuery true "Block filters"
// @Success 200 {object} response.SuccessResponse{data=models.TrafficBlockPage}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 403 {object} response.Response
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/blocks/active/search [post]
func (handler *ResponseHandler) SearchActive(c *gin.Context) {
	active := true
	handler.search(c, &active)
}

// SearchHistory returns unblocked block_host records.
// @Summary Search traffic block history
// @Tags Traffic Response
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.BlockQuery true "Block filters"
// @Success 200 {object} response.SuccessResponse{data=models.TrafficBlockPage}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 403 {object} response.Response
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/blocks/history/search [post]
func (handler *ResponseHandler) SearchHistory(c *gin.Context) {
	active := false
	handler.search(c, &active)
}

func (handler *ResponseHandler) search(c *gin.Context, active *bool) {
	var query models.BlockQuery
	if err := c.ShouldBindJSON(&query); err != nil {
		apiresponse.BadRequest(c, "api.traffic.response.bad_request", err)
		return
	}
	query.Active = active
	page, err := handler.service.Search(c.Request.Context(), query)
	if err != nil {
		writeResponseReadError(c, err)
		return
	}
	apiresponse.Success(c, page, "api.traffic.response.success")
}

func writeResponseReadError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, responseservice.ErrInvalidResponseQuery):
		apiresponse.BadRequest(c, "api.traffic.response.bad_request", err)
	case errors.Is(err, responseservice.ErrResponseReadUnavailable):
		apiresponse.ServiceUnavailable(c, "api.traffic.response.unavailable")
	default:
		apiresponse.InternalServerError(c, "api.traffic.response.internal_error", errors.New("traffic response read failed"))
	}
}
