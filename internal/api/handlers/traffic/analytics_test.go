package traffic

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/api/routes/common"
	"github.com/Autumn-27/ScopeSentry/internal/constants"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	analyticsservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/analytics"
	"github.com/gin-gonic/gin"
)

func TestAnalyticsEndpointsReturnSuccess(t *testing.T) {
	service := &fakeAnalyticsService{}
	handler := NewAnalyticsHandler(service)
	tests := []struct {
		path    string
		handler gin.HandlerFunc
		marker  string
	}{
		{"/dashboard/overview", handler.Overview, "todayAlertCount"},
		{"/dashboard/source-profiles", handler.SourceProfiles, "isTopN"},
		{"/dashboard/login-analysis", handler.LoginAnalysis, "totalAttempts"},
		{"/dashboard/workbench-kpi", handler.WorkbenchKPI, "dailyTrend"},
		{"/dashboard/latest-disposition", handler.LatestDisposition, "rows"},
		{"/dashboard/stats-report", handler.Statistics, "metricDefinitions"},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			recorder := performAnalyticsRequest(test.path, `{}`, test.handler)
			if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), test.marker) {
				t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestAnalyticsHandlerMapsInvalidPartialAndUnavailable(t *testing.T) {
	tests := []struct {
		name       string
		service    *fakeAnalyticsService
		wantStatus int
		marker     string
	}{
		{"invalid json", &fakeAnalyticsService{}, http.StatusBadRequest, ""},
		{"invalid window", &fakeAnalyticsService{overviewErr: analyticsservice.ErrInvalidArgument}, http.StatusBadRequest, ""},
		{"partial degradation", &fakeAnalyticsService{overview: &models.TrafficOverview{TrafficAnalyticsMeta: models.TrafficAnalyticsMeta{DegradedItems: []string{"trend"}}}}, http.StatusOK, "degradedItems"},
		{"all unavailable", &fakeAnalyticsService{overviewErr: analyticsservice.ErrServiceUnavailable}, http.StatusServiceUnavailable, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := NewAnalyticsHandler(test.service)
			body := `{}`
			if test.name == "invalid json" {
				body = `{`
			}
			recorder := performAnalyticsRequest("/dashboard/overview", body, handler.Overview)
			if recorder.Code != test.wantStatus || (test.marker != "" && !strings.Contains(recorder.Body.String(), test.marker)) {
				t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestAnalyticsHandlerSanitizesInternalErrors(t *testing.T) {
	sensitive := "SELECT password FROM api_vulnerabilities reader:secret@tcp(127.0.0.1:2881)"
	handler := NewAnalyticsHandler(&fakeAnalyticsService{overviewErr: errors.New(sensitive)})
	recorder := performAnalyticsRequest("/dashboard/overview", `{}`, handler.Overview)
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	lower := strings.ToLower(recorder.Body.String())
	for _, forbidden := range []string{"select", "password", "reader", "tcp("} {
		if strings.Contains(lower, forbidden) {
			t.Fatalf("response leaked %q: %s", forbidden, recorder.Body.String())
		}
	}
}

func TestAnalyticsRoutesRequireAuthenticationAndTrafficRead(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewAnalyticsHandler(&fakeAnalyticsService{})
	router := gin.New()
	handlers := append(common.WithAuthAndPermission(constants.PermissionTrafficRead), handler.Overview)
	router.POST("/api/traffic/dashboard/overview", handlers...)

	unauthorized := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/traffic/dashboard/overview", bytes.NewBufferString(`{}`))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(unauthorized, request)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d body=%s", unauthorized.Code, unauthorized.Body.String())
	}

	forbidden := httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/api/traffic/dashboard/overview", bytes.NewBufferString(`{}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+signedToken(t, constants.RoleUser))
	router.ServeHTTP(forbidden, request)
	if forbidden.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", forbidden.Code, forbidden.Body.String())
	}
}

func performAnalyticsRequest(path, body string, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST(path, handler)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, request)
	return recorder
}

type fakeAnalyticsService struct {
	overview    *models.TrafficOverview
	overviewErr error
}

func (fake *fakeAnalyticsService) Overview(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficOverview, error) {
	if fake.overview != nil || fake.overviewErr != nil {
		return fake.overview, fake.overviewErr
	}
	return &models.TrafficOverview{}, nil
}

func (*fakeAnalyticsService) SourceProfiles(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficSourceProfiles, error) {
	return &models.TrafficSourceProfiles{Rows: []models.TrafficSourceProfile{}, IsTopN: true}, nil
}

func (*fakeAnalyticsService) LoginAnalysis(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficLoginAnalysis, error) {
	return &models.TrafficLoginAnalysis{Attempts: []models.TrafficLoginAttempt{}, Protocols: []models.TrafficProtocolSupport{}}, nil
}

func (*fakeAnalyticsService) WorkbenchKPI(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficWorkbenchKPI, error) {
	return &models.TrafficWorkbenchKPI{DailyTrend: []models.TrafficWorkbenchPoint{}}, nil
}

func (*fakeAnalyticsService) LatestDisposition(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficLatestDisposition, error) {
	return &models.TrafficLatestDisposition{Rows: []models.TrafficDispositionItem{}}, nil
}

func (*fakeAnalyticsService) Statistics(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficStatisticsReport, error) {
	return &models.TrafficStatisticsReport{MetricDefinitions: []models.TrafficMetricDefinition{}}, nil
}
