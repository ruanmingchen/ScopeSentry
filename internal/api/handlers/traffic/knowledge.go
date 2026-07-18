package traffic

import (
	"context"

	"github.com/Autumn-27/ScopeSentry/internal/api/response"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/gin-gonic/gin"
)

type KnowledgeReadService interface {
	ListPackages(context.Context) ([]models.TrafficKnowledgePackage, error)
	ListTempRules(context.Context) ([]models.TrafficTempRule, error)
}

type KnowledgeHandler struct {
	service KnowledgeReadService
}

func NewKnowledgeHandler(service KnowledgeReadService) *KnowledgeHandler {
	return &KnowledgeHandler{service: service}
}

// ListPackages returns ruleupdate package metadata.
// @Summary List traffic knowledge packages
// @Tags Traffic Control
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} response.SuccessResponse{data=[]models.TrafficKnowledgePackage}
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/knowledge/packages [get]
func (handler *KnowledgeHandler) ListPackages(c *gin.Context) {
	items, err := handler.service.ListPackages(c.Request.Context())
	if err != nil {
		writeControlReadError(c, err)
		return
	}
	response.Success(c, items, "api.traffic.success")
}

// ListTempRules returns temporary intelligence rules.
// @Summary List temporary traffic rules
// @Tags Traffic Control
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} response.SuccessResponse{data=[]models.TrafficTempRule}
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/knowledge/temp-rules [get]
func (handler *KnowledgeHandler) ListTempRules(c *gin.Context) {
	items, err := handler.service.ListTempRules(c.Request.Context())
	if err != nil {
		writeControlReadError(c, err)
		return
	}
	response.Success(c, items, "api.traffic.success")
}
