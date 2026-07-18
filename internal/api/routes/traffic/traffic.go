package traffic

import (
	"context"
	"time"

	traffichandler "github.com/Autumn-27/ScopeSentry/internal/api/handlers/traffic"
	"github.com/Autumn-27/ScopeSentry/internal/api/routes/common"
	"github.com/Autumn-27/ScopeSentry/internal/config"
	"github.com/Autumn-27/ScopeSentry/internal/constants"
	"github.com/Autumn-27/ScopeSentry/internal/database/mongodb"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/Autumn-27/ScopeSentry/internal/platform/db/gybase"
	iprepo "github.com/Autumn-27/ScopeSentry/internal/repositories/assets/ip"
	alertsrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/alerts"
	analyticsrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/analytics"
	controlrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/control"
	flowsrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/flows"
	responserepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/response"
	whitelistrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/whitelist"
	alertservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/alerts"
	analyticsservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/analytics"
	controlservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/control"
	flowservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/flows"
	responseservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/response"
	whitelistservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/whitelist"
	"github.com/gin-gonic/gin"
)

func RegisterTrafficRoutes(api *gin.RouterGroup) {
	database, err := gybase.DB()
	var alertRepository alertsrepo.Repository
	var flowRepository flowsrepo.Repository
	var analyticsRepository analyticsrepo.Repository
	if err != nil {
		alertRepository = unavailableRepository{}
		flowRepository = unavailableFlowRepository{}
		analyticsRepository = unavailableAnalyticsRepository{}
	} else {
		alertRepository = alertsrepo.New(database)
		flowRepository = flowsrepo.New(database)
		analyticsRepository = analyticsrepo.New(database)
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
	var assetLookup analyticsservice.AssetLookup = unavailableAssetLookup{}
	if mongodb.DB != nil {
		assetLookup = analyticsservice.NewAssetLookup(iprepo.NewRepository())
	}
	analyticsHandler := traffichandler.NewAnalyticsHandler(analyticsservice.NewDashboardService(
		analyticsRepository,
		analyticsservice.DashboardOptions{Location: location, AssetLookup: assetLookup},
	))
	var controlHandler *traffichandler.ControlHandler
	var knowledgeHandler *traffichandler.KnowledgeHandler
	var whitelistHandler *traffichandler.WhitelistHandler
	var responseHandler *traffichandler.ResponseHandler
	if err != nil {
		controlHandler = traffichandler.NewControlHandler(unavailableControlReadService{}, unavailableRuleReadService{})
		knowledgeHandler = traffichandler.NewKnowledgeHandler(unavailableKnowledgeReadService{})
		whitelistHandler = traffichandler.NewWhitelistHandler(unavailableWhitelistReadService{})
		responseHandler = traffichandler.NewResponseHandler(unavailableResponseReadService{})
	} else {
		controlRepository := controlrepo.New(database)
		controlHandler = traffichandler.NewControlHandler(
			controlservice.NewEngineService(controlRepository, nil, nil),
			controlservice.NewRuleService(controlRepository, nil, nil),
		)
		knowledgeHandler = traffichandler.NewKnowledgeHandler(
			controlservice.NewKnowledgeService(controlRepository, nil, nil, nil),
		)
		whitelistHandler = traffichandler.NewWhitelistHandler(
			whitelistservice.NewService(whitelistrepo.New(database), nil),
		)
		responseHandler = traffichandler.NewResponseHandler(
			responseservice.NewService(responserepo.New(database), nil, nil, nil),
		)
	}
	common.RegisterRouteGroup(api, models.RouteGroup{
		Path:        "/traffic",
		Middlewares: common.WithAuthAndPermission(constants.PermissionTrafficRead),
		Routes: []models.Route{
			{Method: httpMethodPost, Path: "/alerts/search", Handler: handler.SearchAlerts},
			{Method: httpMethodGet, Path: "/alerts/:id", Handler: handler.GetAlertDetail},
			{Method: httpMethodPost, Path: "/flows/search", Handler: flowHandler.SearchFlows},
			{Method: httpMethodGet, Path: "/flows/:flowId", Handler: flowHandler.GetFlowDetail},
			{Method: httpMethodPost, Path: "/dashboard/overview", Handler: analyticsHandler.Overview},
			{Method: httpMethodPost, Path: "/dashboard/source-profiles", Handler: analyticsHandler.SourceProfiles},
			{Method: httpMethodPost, Path: "/dashboard/login-analysis", Handler: analyticsHandler.LoginAnalysis},
			{Method: httpMethodPost, Path: "/dashboard/workbench-kpi", Handler: analyticsHandler.WorkbenchKPI},
			{Method: httpMethodPost, Path: "/dashboard/latest-disposition", Handler: analyticsHandler.LatestDisposition},
			{Method: httpMethodPost, Path: "/dashboard/stats-report", Handler: analyticsHandler.Statistics},
			{Method: httpMethodGet, Path: "/engine/protocols", Handler: controlHandler.ListProtocols},
			{Method: httpMethodGet, Path: "/engine/nodes", Handler: controlHandler.ListEngines},
			{Method: httpMethodPost, Path: "/rules/search", Handler: controlHandler.SearchRules},
			{Method: httpMethodGet, Path: "/rules/:sid", Handler: controlHandler.GetRule},
			{Method: httpMethodGet, Path: "/knowledge/packages", Handler: knowledgeHandler.ListPackages},
			{Method: httpMethodGet, Path: "/knowledge/temp-rules", Handler: knowledgeHandler.ListTempRules},
			{Method: httpMethodPost, Path: "/whitelists/search", Handler: whitelistHandler.Search},
			{Method: httpMethodPost, Path: "/blocks/search", Handler: responseHandler.Search},
			{Method: httpMethodPost, Path: "/blocks/active/search", Handler: responseHandler.SearchActive},
			{Method: httpMethodPost, Path: "/blocks/history/search", Handler: responseHandler.SearchHistory},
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

type unavailableAnalyticsRepository struct{}

func (unavailableAnalyticsRepository) CountAlerts(context.Context, analyticsrepo.TimeWindow) (int64, error) {
	return 0, gybase.ErrUnavailable
}

func (unavailableAnalyticsRepository) CountDistinctSources(context.Context, analyticsrepo.TimeWindow) (int64, error) {
	return 0, gybase.ErrUnavailable
}

func (unavailableAnalyticsRepository) CountDistinctRules(context.Context, analyticsrepo.TimeWindow) (int64, error) {
	return 0, gybase.ErrUnavailable
}

func (unavailableAnalyticsRepository) AlertTrend(context.Context, analyticsrepo.TimeWindow, time.Duration) ([]analyticsrepo.TrendRecord, error) {
	return nil, gybase.ErrUnavailable
}

func (unavailableAnalyticsRepository) TopSources(context.Context, analyticsrepo.TimeWindow, int) ([]analyticsrepo.SourceRecord, error) {
	return nil, gybase.ErrUnavailable
}

func (unavailableAnalyticsRepository) TopRules(context.Context, analyticsrepo.TimeWindow, int) ([]analyticsrepo.RuleRecord, error) {
	return nil, gybase.ErrUnavailable
}

func (unavailableAnalyticsRepository) SeverityDistribution(context.Context, analyticsrepo.TimeWindow) ([]analyticsrepo.BucketRecord, error) {
	return nil, gybase.ErrUnavailable
}

func (unavailableAnalyticsRepository) ThreatDistribution(context.Context, analyticsrepo.TimeWindow) ([]analyticsrepo.BucketRecord, error) {
	return nil, gybase.ErrUnavailable
}

func (unavailableAnalyticsRepository) DailyStatistics(context.Context, analyticsrepo.TimeWindow) ([]analyticsrepo.DailyRecord, error) {
	return nil, gybase.ErrUnavailable
}

func (unavailableAnalyticsRepository) LatestAlerts(context.Context, analyticsrepo.TimeWindow, int) ([]analyticsrepo.AlertRecord, error) {
	return nil, gybase.ErrUnavailable
}

func (unavailableAnalyticsRepository) LatestBlockRecords(context.Context, analyticsrepo.TimeWindow, int) ([]analyticsrepo.BlockRecord, error) {
	return nil, gybase.ErrUnavailable
}

func (unavailableAnalyticsRepository) WorkbenchKPI(context.Context, analyticsrepo.TimeWindow) (*analyticsrepo.WorkbenchRecord, error) {
	return nil, gybase.ErrUnavailable
}

func (unavailableAnalyticsRepository) TransactionsForLoginAnalysis(context.Context, analyticsrepo.TimeWindow, int) ([]analyticsrepo.TransactionRecord, error) {
	return nil, gybase.ErrUnavailable
}

type unavailableAssetLookup struct{}

func (unavailableAssetLookup) FindIPAssets(context.Context, []string) (map[string]models.IPAsset, error) {
	return nil, gybase.ErrUnavailable
}

type unavailableControlReadService struct{}

func (unavailableControlReadService) ListProtocols(context.Context) ([]models.TrafficProtocol, error) {
	return nil, controlservice.ErrControlUnavailable
}

func (unavailableControlReadService) ListEngines(context.Context) ([]models.TrafficEngine, error) {
	return nil, controlservice.ErrControlUnavailable
}

type unavailableRuleReadService struct{}

func (unavailableRuleReadService) SearchRules(context.Context, models.TrafficRuleSearchRequest) (*models.TrafficRulePage, error) {
	return nil, controlservice.ErrControlUnavailable
}

func (unavailableRuleReadService) GetRule(context.Context, uint64) (*models.TrafficRule, error) {
	return nil, controlservice.ErrControlUnavailable
}

type unavailableKnowledgeReadService struct{}

func (unavailableKnowledgeReadService) ListPackages(context.Context) ([]models.TrafficKnowledgePackage, error) {
	return nil, controlservice.ErrKnowledgeUnavailable
}

func (unavailableKnowledgeReadService) ListTempRules(context.Context) ([]models.TrafficTempRule, error) {
	return nil, controlservice.ErrKnowledgeUnavailable
}

type unavailableWhitelistReadService struct{}

func (unavailableWhitelistReadService) Search(context.Context, models.WhitelistQuery) (models.TrafficWhitelistPage, error) {
	return models.TrafficWhitelistPage{}, whitelistservice.ErrWhitelistUnavailable
}

type unavailableResponseReadService struct{}

func (unavailableResponseReadService) Search(context.Context, models.BlockQuery) (models.TrafficBlockPage, error) {
	return models.TrafficBlockPage{}, responseservice.ErrResponseReadUnavailable
}
