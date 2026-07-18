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
	"github.com/Autumn-27/ScopeSentry/internal/config"
	"github.com/Autumn-27/ScopeSentry/internal/constants"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	whitelistservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/whitelist"
	"github.com/gin-gonic/gin"
)

func TestWhitelistSearchReturnsProductPage(t *testing.T) {
	service := &fakeWhitelistReadService{page: models.TrafficWhitelistPage{
		Rows: []models.TrafficWhitelist{{
			ID: 1, Category: models.WhitelistTargetIntelligence, Direction: models.DirectionAny,
			TargetType: models.WhitelistTargetDomain, Target: "example.com", Editable: true,
		}},
		Total: 1, Page: 1, PageSize: 20,
	}}
	handler := NewWhitelistHandler(service)
	recorder := performWhitelistSearch(`{"page":1,"pageSize":20}`, handler.Search)

	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "TARGET_INTELLIGENCE") ||
		!strings.Contains(recorder.Body.String(), "example.com") {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestWhitelistSearchRejectsInvalidJSON(t *testing.T) {
	handler := NewWhitelistHandler(&fakeWhitelistReadService{})
	recorder := performWhitelistSearch(`{"page":`, handler.Search)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestWhitelistSearchMapsValidationAndAvailabilityErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "invalid", err: whitelistservice.ErrInvalidWhitelist, wantStatus: http.StatusBadRequest},
		{name: "unavailable", err: whitelistservice.ErrWhitelistUnavailable, wantStatus: http.StatusServiceUnavailable},
		{name: "internal", err: errors.New("SELECT secret FROM strategy_white"), wantStatus: http.StatusInternalServerError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := NewWhitelistHandler(&fakeWhitelistReadService{err: test.err})
			recorder := performWhitelistSearch(`{}`, handler.Search)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
			}
			if strings.Contains(strings.ToLower(recorder.Body.String()), "select") || strings.Contains(recorder.Body.String(), "strategy_white") {
				t.Fatalf("response leaked internal detail: %s", recorder.Body.String())
			}
		})
	}
}

func TestWhitelistSearchMiddlewareRequiresTrafficRead(t *testing.T) {
	previousSecret := config.GlobalConfig.JWT.Secret
	config.GlobalConfig.JWT.Secret = "traffic-whitelist-handler-test-secret"
	t.Cleanup(func() { config.GlobalConfig.JWT.Secret = previousSecret })

	handler := NewWhitelistHandler(&fakeWhitelistReadService{page: models.TrafficWhitelistPage{Rows: []models.TrafficWhitelist{}}})
	router := gin.New()
	handlers := append(common.WithAuthAndPermission(constants.PermissionTrafficRead), handler.Search)
	router.POST("/api/traffic/whitelists/search", handlers...)

	unauthorized := httptest.NewRecorder()
	router.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodPost, "/api/traffic/whitelists/search", bytes.NewBufferString(`{}`)))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status=%d body=%s", unauthorized.Code, unauthorized.Body.String())
	}

	forbidden := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/traffic/whitelists/search", bytes.NewBufferString(`{}`))
	request.Header.Set("Authorization", "Bearer "+signedToken(t, constants.RoleUser))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(forbidden, request)
	if forbidden.Code != http.StatusForbidden {
		t.Fatalf("forbidden status=%d body=%s", forbidden.Code, forbidden.Body.String())
	}

	allowed := httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/api/traffic/whitelists/search", bytes.NewBufferString(`{}`))
	request.Header.Set("Authorization", "Bearer "+signedToken(t, constants.RoleAdmin))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(allowed, request)
	if allowed.Code != http.StatusOK {
		t.Fatalf("allowed status=%d body=%s", allowed.Code, allowed.Body.String())
	}
}

func performWhitelistSearch(body string, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/whitelists/search", handler)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/whitelists/search", bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, request)
	return recorder
}

type fakeWhitelistReadService struct {
	page models.TrafficWhitelistPage
	err  error
}

func (service *fakeWhitelistReadService) Search(context.Context, models.WhitelistQuery) (models.TrafficWhitelistPage, error) {
	return service.page, service.err
}
