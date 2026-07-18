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
	alertservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/alerts"
	"github.com/gin-gonic/gin"
)

func RegisterTrafficRoutes(api *gin.RouterGroup) {
	database, err := gybase.DB()
	var repository alertsrepo.Repository
	if err != nil {
		repository = unavailableRepository{}
	} else {
		repository = alertsrepo.New(database)
	}
	location, locationErr := time.LoadLocation(config.GetTimezone())
	if locationErr != nil {
		location = time.Local
	}
	service := alertservice.NewService(repository, alertservice.ServiceOptions{
		Location:      location,
		SourceChecker: sourceChecker{},
	})
	handler := traffichandler.NewHandler(service)
	common.RegisterRouteGroup(api, models.RouteGroup{
		Path:        "/traffic",
		Middlewares: common.WithAuthAndPermission(constants.PermissionTrafficRead),
		Routes: []models.Route{
			{Method: httpMethodPost, Path: "/alerts/search", Handler: handler.SearchAlerts},
			{Method: httpMethodGet, Path: "/alerts/:id", Handler: handler.GetAlertDetail},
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
