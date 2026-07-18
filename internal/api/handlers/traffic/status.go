package traffic

import (
	"github.com/Autumn-27/ScopeSentry/internal/api/response"
	"github.com/gin-gonic/gin"
)

// Status reports gybase connectivity and the fixed MVP table compatibility state.
// @Summary Get traffic source status
// @Tags Traffic
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} response.SuccessResponse{data=models.TrafficSourceStatus}
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 500 {object} response.InternalServerErrorResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/status [get]
func (handler *Handler) Status(c *gin.Context) {
	status, err := handler.service.Status(c.Request.Context())
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Success(c, status, "api.traffic.success")
}
