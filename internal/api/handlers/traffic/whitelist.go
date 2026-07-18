package traffic

import (
	"context"
	"errors"

	"github.com/Autumn-27/ScopeSentry/internal/api/response"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	whitelistservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/whitelist"
	"github.com/gin-gonic/gin"
)

type WhitelistReadService interface {
	Search(context.Context, models.WhitelistQuery) (models.TrafficWhitelistPage, error)
}

// WhitelistHandler intentionally exposes only the read surface. Mutation
// handlers must not be added until the shared LicenseGuard is available.
type WhitelistHandler struct {
	service WhitelistReadService
}

func NewWhitelistHandler(service WhitelistReadService) *WhitelistHandler {
	return &WhitelistHandler{service: service}
}

// Search returns a bounded product view of existing strategy_white records.
// @Summary Search traffic whitelists
// @Tags Traffic Whitelist
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.WhitelistQuery true "Whitelist filters"
// @Success 200 {object} response.SuccessResponse{data=models.TrafficWhitelistPage}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 403 {object} response.Response
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/whitelists/search [post]
func (handler *WhitelistHandler) Search(c *gin.Context) {
	var query models.WhitelistQuery
	if err := c.ShouldBindJSON(&query); err != nil {
		response.BadRequest(c, "api.traffic.whitelist.bad_request", err)
		return
	}
	page, err := handler.service.Search(c.Request.Context(), query)
	if err != nil {
		writeWhitelistReadError(c, err)
		return
	}
	response.Success(c, page, "api.traffic.whitelist.success")
}

func writeWhitelistReadError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, whitelistservice.ErrInvalidWhitelist):
		response.BadRequest(c, "api.traffic.whitelist.bad_request", err)
	case errors.Is(err, whitelistservice.ErrWhitelistUnavailable):
		response.ServiceUnavailable(c, "api.traffic.whitelist.unavailable")
	default:
		response.InternalServerError(c, "api.traffic.whitelist.internal_error", errors.New("traffic whitelist read failed"))
	}
}
