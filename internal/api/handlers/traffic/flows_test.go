package traffic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/api/routes/common"
	"github.com/Autumn-27/ScopeSentry/internal/config"
	"github.com/Autumn-27/ScopeSentry/internal/constants"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	flowservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/flows"
	"github.com/gin-gonic/gin"
)

func TestFlowSearchReturnsPageResponse(t *testing.T) {
	handler := NewFlowHandler(&fakeFlowService{search: func(context.Context, models.TrafficFlowSearchRequest) (*models.TrafficFlowPage, error) {
		return &models.TrafficFlowPage{Total: 1, Page: 1, PageSize: 50, List: []models.TrafficFlowListItem{{ID: 10, FlowID: 44}}}, nil
	}})
	recorder := performFlowRequest(http.MethodPost, "/flows/search", `{"page":1}`, handler.SearchFlows)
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

func TestFlowSearchRejectsInvalidJSON(t *testing.T) {
	called := false
	handler := NewFlowHandler(&fakeFlowService{search: func(context.Context, models.TrafficFlowSearchRequest) (*models.TrafficFlowPage, error) {
		called = true
		return nil, nil
	}})
	recorder := performFlowRequest(http.MethodPost, "/flows/search", `{`, handler.SearchFlows)
	if recorder.Code != http.StatusBadRequest || called {
		t.Fatalf("unexpected invalid JSON result: status=%d called=%v", recorder.Code, called)
	}
}

func TestFlowDetailValidatesPathAndQuery(t *testing.T) {
	handler := NewFlowHandler(&fakeFlowService{})
	for name, target := range map[string]string{
		"invalid flow id":      "/flows/not-a-number?flowTime=2026-07-18%2011:00:00",
		"missing flow time":    "/flows/44",
		"invalid tx page":      "/flows/44?flowTime=2026-07-18%2011:00:00&txPage=abc",
		"zero tx page":         "/flows/44?flowTime=2026-07-18%2011:00:00&txPage=0",
		"invalid tx page size": "/flows/44?flowTime=2026-07-18%2011:00:00&txPageSize=-1",
	} {
		t.Run(name, func(t *testing.T) {
			recorder := performFlowRequest(http.MethodGet, target, "", handler.GetFlowDetail)
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("unexpected status: %d body=%s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestFlowDetailReturnsTransactionPage(t *testing.T) {
	handler := NewFlowHandler(&fakeFlowService{detail: func(_ context.Context, flowID uint64, flowTime string, txPage, txPageSize int) (*models.TrafficFlowDetail, error) {
		if flowID != 44 || flowTime != "2026-07-18 11:00:00" || txPage != 2 || txPageSize != 20 {
			t.Fatalf("unexpected detail arguments: flow=%d time=%q page=%d size=%d", flowID, flowTime, txPage, txPageSize)
		}
		return &models.TrafficFlowDetail{
			Flow:         models.TrafficFlowListItem{ID: 10, FlowID: 44},
			Transactions: models.TrafficTransactionPage{Total: 21, Page: 2, PageSize: 20, HasMore: true, List: []models.TrafficTransactionItem{{ID: 72}}},
		}, nil
	}})
	recorder := performFlowRequest(http.MethodGet, "/flows/44?flowTime=2026-07-18%2011:00:00&txPage=2&txPageSize=20", "", handler.GetFlowDetail)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"txHasMore":true`) {
		t.Fatalf("unexpected detail response: status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestFlowDetailMapsNotFoundAndUnavailable(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "not found", err: flowservice.ErrFlowNotFound, wantStatus: http.StatusNotFound},
		{name: "unavailable", err: fmt.Errorf("%w: database offline", flowservice.ErrServiceUnavailable), wantStatus: http.StatusServiceUnavailable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := NewFlowHandler(&fakeFlowService{detail: func(context.Context, uint64, string, int, int) (*models.TrafficFlowDetail, error) {
				return nil, test.err
			}})
			recorder := performFlowRequest(http.MethodGet, "/flows/44?flowTime=2026-07-18%2011:00:00", "", handler.GetFlowDetail)
			if recorder.Code != test.wantStatus {
				t.Fatalf("unexpected status: %d body=%s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestFlowRoutesRequireAuthenticationAndTrafficRead(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewFlowHandler(&fakeFlowService{search: func(context.Context, models.TrafficFlowSearchRequest) (*models.TrafficFlowPage, error) {
		return &models.TrafficFlowPage{}, nil
	}})
	router := gin.New()
	handlers := append(common.WithAuthAndPermission(constants.PermissionTrafficRead), handler.SearchFlows)
	router.POST("/api/traffic/flows/search", handlers...)

	unauthorized := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/traffic/flows/search", bytes.NewBufferString(`{}`))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(unauthorized, request)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d body=%s", unauthorized.Code, unauthorized.Body.String())
	}

	previousSecret := config.GlobalConfig.JWT.Secret
	config.GlobalConfig.JWT.Secret = "traffic-flow-handler-test-secret"
	t.Cleanup(func() { config.GlobalConfig.JWT.Secret = previousSecret })
	forbidden := httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/api/traffic/flows/search", bytes.NewBufferString(`{}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+signedToken(t, constants.RoleUser))
	router.ServeHTTP(forbidden, request)
	if forbidden.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", forbidden.Code, forbidden.Body.String())
	}
}

func performFlowRequest(method, target, body string, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	if method == http.MethodPost {
		router.POST("/flows/search", handler)
	} else {
		router.GET("/flows/:flowId", handler)
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, request)
	return recorder
}

type fakeFlowService struct {
	search func(context.Context, models.TrafficFlowSearchRequest) (*models.TrafficFlowPage, error)
	detail func(context.Context, uint64, string, int, int) (*models.TrafficFlowDetail, error)
}

func (fake *fakeFlowService) SearchFlows(ctx context.Context, request models.TrafficFlowSearchRequest) (*models.TrafficFlowPage, error) {
	if fake.search == nil {
		return &models.TrafficFlowPage{}, nil
	}
	return fake.search(ctx, request)
}

func (fake *fakeFlowService) GetFlowDetail(ctx context.Context, flowID uint64, flowTime string, txPage, txPageSize int) (*models.TrafficFlowDetail, error) {
	if fake.detail == nil {
		return &models.TrafficFlowDetail{}, nil
	}
	return fake.detail(ctx, flowID, flowTime, txPage, txPageSize)
}
