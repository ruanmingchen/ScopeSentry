package traffic

import (
	"context"
	"time"

	traffichandler "github.com/Autumn-27/ScopeSentry/internal/api/handlers/traffic"
	"github.com/Autumn-27/ScopeSentry/internal/api/routes/common"
	"github.com/Autumn-27/ScopeSentry/internal/config"
	"github.com/Autumn-27/ScopeSentry/internal/constants"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/Autumn-27/ScopeSentry/internal/platform/db/gybase"
	alertsrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/alerts"
	flowsrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/flows"
	alertservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/alerts"
	flowservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/flows"
	"github.com/gin-gonic/gin"
)

func RegisterTrafficRoutes(api *gin.RouterGroup) {
	database, err := gybase.DB()
	var alertRepository alertsrepo.Repository
	var flowRepository flowsrepo.Repository
	if err != nil {
		alertRepository = unavailableRepository{}
		flowRepository = unavailableFlowRepository{}
	} else {
		alertRepository = alertsrepo.New(database)
		flowRepository = flowsrepo.New(database)
	}
	location, locationErr := time.LoadLocation(config.GetTimezone())
	if locationErr != nil {
		location = time.Local
	}
	service := alertservice.NewService(alertRepository, alertservice.ServiceOptions{
		Location:      location,
		SourceChecker: sourceChecker{},
	})
	handler := traffichandler.NewHandler(service)
	flowHandler := traffichandler.NewFlowHandler(flowservice.NewService(flowRepository, flowservice.ServiceOptions{Location: location}))
	common.RegisterRouteGroup(api, models.RouteGroup{
		Path:        "/traffic",
		Middlewares: common.WithAuthAndPermission(constants.PermissionTrafficRead),
		Routes: []models.Route{
			{Method: httpMethodPost, Path: "/alerts/search", Handler: handler.SearchAlerts},
			{Method: httpMethodGet, Path: "/alerts/:id", Handler: handler.GetAlertDetail},
			{Method: httpMethodPost, Path: "/flows/search", Handler: flowHandler.SearchFlows},
			{Method: httpMethodGet, Path: "/flows/:flowId", Handler: flowHandler.GetFlowDetail},
			{Method: httpMethodGet, Path: "/status", Handler: handler.Status},
		},
	})
}

const (
	httpMethodGet  = "GET"
	httpMethodPost = "POST"
)

type sourceChecker struct{}

func (sourceChecker) Available(ctx context.Context) error {
	return gybase.Available(ctx)
}

func (sourceChecker) CheckRequiredTables(ctx context.Context) error {
	return gybase.CheckRequiredTables(ctx)
}

type unavailableRepository struct{}

func (unavailableRepository) SearchAlerts(context.Context, models.TrafficAlertQuery) ([]alertsrepo.AlertRecord, int64, error) {
	return nil, 0, gybase.ErrUnavailable
}

func (unavailableRepository) FindAlert(context.Context, uint64, alertsrepo.TimeWindow) (*alertsrepo.AlertRecord, error) {
	return nil, gybase.ErrUnavailable
}

func (unavailableRepository) FindFlow(context.Context, uint64, alertsrepo.TimeWindow) (*alertsrepo.FlowRecord, error) {
	return nil, gybase.ErrUnavailable
}

func (unavailableRepository) FindTransaction(context.Context, uint64, uint64, alertsrepo.TimeWindow) (*alertsrepo.TransactionRecord, error) {
	return nil, gybase.ErrUnavailable
}

func (unavailableRepository) FindDNSCandidates(context.Context, uint64, alertsrepo.TimeWindow, int) ([]alertsrepo.TransactionRecord, error) {
	return nil, gybase.ErrUnavailable
}

type unavailableFlowRepository struct{}

func (unavailableFlowRepository) SearchFlows(context.Context, models.TrafficFlowQuery) ([]flowsrepo.FlowRecord, int64, error) {
	return nil, 0, gybase.ErrUnavailable
}

func (unavailableFlowRepository) FindFlow(context.Context, uint64, flowsrepo.TimeWindow) (*flowsrepo.FlowRecord, error) {
	return nil, gybase.ErrUnavailable
}

func (unavailableFlowRepository) CountTransactions(context.Context, uint64, flowsrepo.TimeWindow) (int64, error) {
	return 0, gybase.ErrUnavailable
}

func (unavailableFlowRepository) ListTransactions(context.Context, uint64, flowsrepo.TimeWindow, int, int) ([]flowsrepo.TransactionRecord, error) {
	return nil, gybase.ErrUnavailable
}
