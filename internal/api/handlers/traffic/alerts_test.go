package traffic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/api/routes/common"
	"github.com/Autumn-27/ScopeSentry/internal/config"
	"github.com/Autumn-27/ScopeSentry/internal/constants"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	alertservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/alerts"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestSearchAlertsReturnsPageResponse(t *testing.T) {
	handler := NewHandler(&fakeService{search: func(context.Context, models.TrafficAlertSearchRequest) (*models.TrafficAlertPage, error) {
		return &models.TrafficAlertPage{Total: 1, Page: 1, PageSize: 50, List: []models.TrafficAlertListItem{{ID: 10}}}, nil
	}})
	recorder := performRequest(http.MethodPost, "/alerts/search", `{"page":1}`, handler.SearchAlerts)
	if recorder.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", recorder.Code, recorder.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	data, ok := body["data"].(map[string]any)
	if !ok || data["total"].(float64) != 1 || data["pageSize"].(float64) != 50 {
		t.Fatalf("unexpected page response: %v", body)
	}
}

func TestSearchAlertsRejectsInvalidJSON(t *testing.T) {
	called := false
	handler := NewHandler(&fakeService{search: func(context.Context, models.TrafficAlertSearchRequest) (*models.TrafficAlertPage, error) {
		called = true
		return nil, nil
	}})
	recorder := performRequest(http.MethodPost, "/alerts/search", `{`, handler.SearchAlerts)
	if recorder.Code != http.StatusBadRequest || called {
		t.Fatalf("unexpected invalid JSON result: status=%d called=%v", recorder.Code, called)
	}
}

func TestGetAlertDetailRejectsInvalidIDAndMissingOccurredAt(t *testing.T) {
	handler := NewHandler(&fakeService{})
	for name, target := range map[string]string{
		"invalid id":          "/alerts/not-a-number?occurredAt=2026-07-18%2011:00:00",
		"missing occurred at": "/alerts/10",
	} {
		t.Run(name, func(t *testing.T) {
			recorder := performRequest(http.MethodGet, target, "", handler.GetAlertDetail)
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("unexpected status: %d body=%s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestGetAlertDetailMapsNotFound(t *testing.T) {
	handler := NewHandler(&fakeService{detail: func(context.Context, uint64, string) (*models.TrafficAlertDetail, error) {
		return nil, alertservice.ErrAlertNotFound
	}})
	recorder := performRequest(http.MethodGet, "/alerts/10?occurredAt=2026-07-18%2011:00:00", "", handler.GetAlertDetail)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("unexpected status: %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestHandlerSanitizesUnavailableAndInternalErrors(t *testing.T) {
	sensitive := "SELECT secret FROM api_vulnerabilities reader:password@tcp(127.0.0.1:2881)"
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "unavailable", err: fmt.Errorf("%w: %s", alertservice.ErrServiceUnavailable, sensitive), wantStatus: http.StatusServiceUnavailable},
		{name: "internal", err: errors.New(sensitive), wantStatus: http.StatusInternalServerError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := NewHandler(&fakeService{search: func(context.Context, models.TrafficAlertSearchRequest) (*models.TrafficAlertPage, error) {
				return nil, test.err
			}})
			recorder := performRequest(http.MethodPost, "/alerts/search", `{}`, handler.SearchAlerts)
			if recorder.Code != test.wantStatus {
				t.Fatalf("unexpected status: %d body=%s", recorder.Code, recorder.Body.String())
			}
			lowerBody := strings.ToLower(recorder.Body.String())
			for _, forbidden := range []string{"select", "tcp(", "reader", "password"} {
				if strings.Contains(lowerBody, forbidden) {
					t.Fatalf("response leaked %q: %s", forbidden, recorder.Body.String())
				}
			}
		})
	}
}

func TestStatusReturnsSchemaMismatchState(t *testing.T) {
	handler := NewHandler(&fakeService{status: func(context.Context) (*models.TrafficSourceStatus, error) {
		return &models.TrafficSourceStatus{Available: false, ReasonCode: "SCHEMA_INCOMPATIBLE"}, nil
	}})
	recorder := performRequest(http.MethodGet, "/status", "", handler.Status)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "SCHEMA_INCOMPATIBLE") {
		t.Fatalf("unexpected status response: %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestTrafficReadMiddlewareRequiresAuthenticationAndPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(&fakeService{search: func(context.Context, models.TrafficAlertSearchRequest) (*models.TrafficAlertPage, error) {
		return &models.TrafficAlertPage{}, nil
	}})
	router := gin.New()
	handlers := append(common.WithAuthAndPermission(constants.PermissionTrafficRead), handler.SearchAlerts)
	router.POST("/api/traffic/alerts/search", handlers...)

	unauthorized := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/traffic/alerts/search", bytes.NewBufferString(`{}`))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(unauthorized, request)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d body=%s", unauthorized.Code, unauthorized.Body.String())
	}

	previousSecret := config.GlobalConfig.JWT.Secret
	config.GlobalConfig.JWT.Secret = "traffic-handler-test-secret"
	t.Cleanup(func() { config.GlobalConfig.JWT.Secret = previousSecret })
	token := signedToken(t, constants.RoleUser)
	forbidden := httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/api/traffic/alerts/search", bytes.NewBufferString(`{}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(forbidden, request)
	if forbidden.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", forbidden.Code, forbidden.Body.String())
	}
}

func performRequest(method, target, body string, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	switch method {
	case http.MethodPost:
		router.POST("/alerts/search", handler)
	case http.MethodGet:
		if strings.HasPrefix(target, "/alerts/") {
			router.GET("/alerts/:id", handler)
		} else {
			router.GET("/status", handler)
		}
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, request)
	return recorder
}

func signedToken(t *testing.T, role string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userID":   "test-user",
		"username": "test",
		"role":     role,
		"exp":      time.Now().Add(time.Hour).Unix(),
	})
	signed, err := token.SignedString([]byte(config.GlobalConfig.JWT.Secret))
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

type fakeService struct {
	search func(context.Context, models.TrafficAlertSearchRequest) (*models.TrafficAlertPage, error)
	detail func(context.Context, uint64, string) (*models.TrafficAlertDetail, error)
	status func(context.Context) (*models.TrafficSourceStatus, error)
}

func (fake *fakeService) SearchAlerts(ctx context.Context, request models.TrafficAlertSearchRequest) (*models.TrafficAlertPage, error) {
	if fake.search == nil {
		return &models.TrafficAlertPage{}, nil
	}
	return fake.search(ctx, request)
}

func (fake *fakeService) GetAlertDetail(ctx context.Context, id uint64, occurredAt string) (*models.TrafficAlertDetail, error) {
	if fake.detail == nil {
		return &models.TrafficAlertDetail{}, nil
	}
	return fake.detail(ctx, id, occurredAt)
}

func (fake *fakeService) Status(ctx context.Context) (*models.TrafficSourceStatus, error) {
	if fake.status == nil {
		return &models.TrafficSourceStatus{Available: true}, nil
	}
	return fake.status(ctx)
}
