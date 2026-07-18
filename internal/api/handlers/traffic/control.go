package traffic

import (
	"context"
	"errors"
	"strconv"

	"github.com/Autumn-27/ScopeSentry/internal/api/response"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	controlservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/control"
	"github.com/gin-gonic/gin"
)

type EngineReadService interface {
	ListProtocols(context.Context) ([]models.TrafficProtocol, error)
	ListEngines(context.Context) ([]models.TrafficEngine, error)
}

type RuleReadService interface {
	SearchRules(context.Context, models.TrafficRuleSearchRequest) (*models.TrafficRulePage, error)
	GetRule(context.Context, uint64) (*models.TrafficRule, error)
}

type ControlHandler struct {
	engines EngineReadService
	rules   RuleReadService
}

func NewControlHandler(engines EngineReadService, rules RuleReadService) *ControlHandler {
	return &ControlHandler{engines: engines, rules: rules}
}

// ListProtocols returns configured traffic collection protocols.
// @Summary List traffic protocols
// @Tags Traffic Control
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} response.SuccessResponse{data=[]models.TrafficProtocol}
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/engine/protocols [get]
func (handler *ControlHandler) ListProtocols(c *gin.Context) {
	items, err := handler.engines.ListProtocols(c.Request.Context())
	if err != nil {
		writeControlReadError(c, err)
		return
	}
	response.Success(c, items, "api.traffic.success")
}

// ListEngines returns configured detection engine nodes.
// @Summary List traffic engines
// @Tags Traffic Control
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} response.SuccessResponse{data=[]models.TrafficEngine}
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/engine/nodes [get]
func (handler *ControlHandler) ListEngines(c *gin.Context) {
	items, err := handler.engines.ListEngines(c.Request.Context())
	if err != nil {
		writeControlReadError(c, err)
		return
	}
	response.Success(c, items, "api.traffic.success")
}

// SearchRules searches Suricata rules without changing rule state.
// @Summary Search traffic rules
// @Tags Traffic Control
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.TrafficRuleSearchRequest true "Rule filters"
// @Success 200 {object} response.SuccessResponse{data=models.TrafficRulePage}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/rules/search [post]
func (handler *ControlHandler) SearchRules(c *gin.Context) {
	var request models.TrafficRuleSearchRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "api.traffic.bad_request", err)
		return
	}
	page, err := handler.rules.SearchRules(c.Request.Context(), request)
	if err != nil {
		writeControlReadError(c, err)
		return
	}
	response.Success(c, page, "api.traffic.success")
}

// GetRule returns one Suricata rule.
// @Summary Get traffic rule
// @Tags Traffic Control
// @Produce json
// @Security ApiKeyAuth
// @Param sid path int true "Suricata SID"
// @Success 200 {object} response.SuccessResponse{data=models.TrafficRule}
// @Failure 400 {object} response.BadRequestResponse
// @Failure 401 {object} response.UnauthorizedResponse
// @Failure 404 {object} response.NotFoundResponse
// @Failure 503 {object} response.ServiceUnavailableResponse
// @Router /traffic/rules/{sid} [get]
func (handler *ControlHandler) GetRule(c *gin.Context) {
	sid, err := strconv.ParseUint(c.Param("sid"), 10, 64)
	if err != nil || sid == 0 {
		response.BadRequest(c, "api.traffic.bad_request", errors.New("invalid traffic rule SID"))
		return
	}
	rule, err := handler.rules.GetRule(c.Request.Context(), sid)
	if err != nil {
		writeControlReadError(c, err)
		return
	}
	response.Success(c, rule, "api.traffic.success")
}

func writeControlReadError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, controlservice.ErrInvalidControlRequest):
		response.BadRequest(c, "api.traffic.bad_request", err)
	case errors.Is(err, controlservice.ErrRuleNotFound), errors.Is(err, controlservice.ErrKnowledgeNotFound):
		response.NotFound(c, "api.traffic.not_found", nil)
	case errors.Is(err, controlservice.ErrControlUnavailable),
		errors.Is(err, controlservice.ErrKnowledgeUnavailable):
		response.ServiceUnavailable(c, "api.traffic.unavailable")
	default:
		response.InternalServerError(c, "api.traffic.internal_error", errors.New("traffic control read failed"))
	}
}
