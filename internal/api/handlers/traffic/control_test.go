package traffic

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/api/routes/common"
	"github.com/Autumn-27/ScopeSentry/internal/config"
	"github.com/Autumn-27/ScopeSentry/internal/constants"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	controlservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/control"
	"github.com/gin-gonic/gin"
)

func TestControlReadHandlersReturnProtocolsEnginesAndRules(t *testing.T) {
	handler := NewControlHandler(&fakeEngineReadService{}, &fakeRuleReadService{})

	tests := []struct {
		method  string
		path    string
		body    string
		handler gin.HandlerFunc
		want    string
	}{
		{http.MethodGet, "/protocols", "", handler.ListProtocols, "http"},
		{http.MethodGet, "/engines", "", handler.ListEngines, "rule-engine"},
		{http.MethodPost, "/rules/search", `{}`, handler.SearchRules, "2100010"},
		{http.MethodGet, "/rules/2100010", "", handler.GetRule, "2100010"},
	}
	for _, test := range tests {
		recorder := performControlReadRequest(test.method, test.path, test.body, test.handler)
		if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), test.want) {
			t.Fatalf("%s %s: status=%d body=%s", test.method, test.path, recorder.Code, recorder.Body.String())
		}
	}
}

func TestControlReadHandlerRejectsInvalidRuleSID(t *testing.T) {
	handler := NewControlHandler(&fakeEngineReadService{}, &fakeRuleReadService{})
	recorder := performControlReadRequest(http.MethodGet, "/rules/not-a-number", "", handler.GetRule)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestControlReadHandlerMapsUnavailableWithoutLeakingDetails(t *testing.T) {
	handler := NewControlHandler(&fakeEngineReadService{err: controlservice.ErrControlUnavailable}, &fakeRuleReadService{})
	recorder := performControlReadRequest(http.MethodGet, "/protocols", "", handler.ListProtocols)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if strings.Contains(strings.ToLower(recorder.Body.String()), "select") {
		t.Fatalf("response leaked repository detail: %s", recorder.Body.String())
	}
}

func TestKnowledgeReadHandlersReturnPackagesAndTempRules(t *testing.T) {
	handler := NewKnowledgeHandler(&fakeKnowledgeReadService{})
	packages := performControlReadRequest(http.MethodGet, "/knowledge/packages", "", handler.ListPackages)
	if packages.Code != http.StatusOK || !strings.Contains(packages.Body.String(), "rules.rules") {
		t.Fatalf("packages status=%d body=%s", packages.Code, packages.Body.String())
	}
	tempRules := performControlReadRequest(http.MethodGet, "/knowledge/temp-rules", "", handler.ListTempRules)
	if tempRules.Code != http.StatusOK || !strings.Contains(tempRules.Body.String(), "a.example") {
		t.Fatalf("temp rules status=%d body=%s", tempRules.Code, tempRules.Body.String())
	}
}

func TestControlReadMiddlewareRequiresTrafficRead(t *testing.T) {
	previousSecret := config.GlobalConfig.JWT.Secret
	config.GlobalConfig.JWT.Secret = "traffic-control-handler-test-secret"
	t.Cleanup(func() { config.GlobalConfig.JWT.Secret = previousSecret })
	handler := NewControlHandler(&fakeEngineReadService{}, &fakeRuleReadService{})
	router := gin.New()
	handlers := append(common.WithAuthAndPermission(constants.PermissionTrafficRead), handler.ListProtocols)
	router.GET("/api/traffic/engine/protocols", handlers...)

	unauthorized := httptest.NewRecorder()
	router.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/api/traffic/engine/protocols", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status=%d body=%s", unauthorized.Code, unauthorized.Body.String())
	}

	forbidden := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/traffic/engine/protocols", nil)
	request.Header.Set("Authorization", "Bearer "+signedToken(t, constants.RoleUser))
	router.ServeHTTP(forbidden, request)
	if forbidden.Code != http.StatusForbidden {
		t.Fatalf("forbidden status=%d body=%s", forbidden.Code, forbidden.Body.String())
	}

	allowed := httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodGet, "/api/traffic/engine/protocols", nil)
	request.Header.Set("Authorization", "Bearer "+signedToken(t, constants.RoleAdmin))
	router.ServeHTTP(allowed, request)
	if allowed.Code != http.StatusOK {
		t.Fatalf("allowed status=%d body=%s", allowed.Code, allowed.Body.String())
	}
}

func performControlReadRequest(method, target, body string, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	switch {
	case method == http.MethodGet && strings.HasPrefix(target, "/rules/"):
		router.GET("/rules/:sid", handler)
	case method == http.MethodGet:
		router.GET(target, handler)
	case method == http.MethodPost:
		router.POST(target, handler)
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, request)
	return recorder
}

type fakeEngineReadService struct{ err error }

func (service *fakeEngineReadService) ListProtocols(context.Context) ([]models.TrafficProtocol, error) {
	return []models.TrafficProtocol{{ID: 1, Name: "http", Enabled: true}}, service.err
}
func (service *fakeEngineReadService) ListEngines(context.Context) ([]models.TrafficEngine, error) {
	return []models.TrafficEngine{{ID: "rule-engine", Label: "规则检测引擎"}}, service.err
}

type fakeRuleReadService struct{ err error }

func (service *fakeRuleReadService) SearchRules(context.Context, models.TrafficRuleSearchRequest) (*models.TrafficRulePage, error) {
	return &models.TrafficRulePage{Rows: []models.TrafficRule{{SID: 2100010}}, Total: 1, Page: 1, PageSize: 20}, service.err
}
func (service *fakeRuleReadService) GetRule(context.Context, uint64) (*models.TrafficRule, error) {
	return &models.TrafficRule{SID: 2100010}, service.err
}

type fakeKnowledgeReadService struct{ err error }

func (service *fakeKnowledgeReadService) ListPackages(context.Context) ([]models.TrafficKnowledgePackage, error) {
	return []models.TrafficKnowledgePackage{{ID: 1, Filename: "rules.rules"}}, service.err
}
func (service *fakeKnowledgeReadService) ListTempRules(context.Context) ([]models.TrafficTempRule, error) {
	return []models.TrafficTempRule{{ID: 1, Info: "a.example"}}, service.err
}
