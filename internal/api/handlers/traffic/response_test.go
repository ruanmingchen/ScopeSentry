package traffic

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	responseservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/response"
	"github.com/gin-gonic/gin"
)

func TestResponseSearchAllActiveAndHistory(t *testing.T) {
	for _, test := range []struct {
		name       string
		handler    func(*ResponseHandler) gin.HandlerFunc
		wantActive *bool
	}{
		{name: "all", handler: func(handler *ResponseHandler) gin.HandlerFunc { return handler.Search }},
		{name: "active", handler: func(handler *ResponseHandler) gin.HandlerFunc { return handler.SearchActive }, wantActive: responseBoolPointer(true)},
		{name: "history", handler: func(handler *ResponseHandler) gin.HandlerFunc { return handler.SearchHistory }, wantActive: responseBoolPointer(false)},
	} {
		t.Run(test.name, func(t *testing.T) {
			service := &fakeResponseReadService{page: models.TrafficBlockPage{
				Rows:  []models.BlockRecord{{ID: 7, IP: "192.0.2.1", Active: test.wantActive == nil || *test.wantActive}},
				Total: 1, Page: 1, PageSize: 20,
			}}
			handler := NewResponseHandler(service)
			recorder := performResponseSearch(`{"page":1,"pageSize":20}`, test.handler(handler))
			if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "192.0.2.1") {
				t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
			}
			if !sameOptionalBool(service.lastQuery.Active, test.wantActive) {
				t.Fatalf("active = %#v, want %#v", service.lastQuery.Active, test.wantActive)
			}
		})
	}
}

func TestResponseSearchRejectsInvalidJSON(t *testing.T) {
	handler := NewResponseHandler(&fakeResponseReadService{})
	recorder := performResponseSearch(`{"page":`, handler.Search)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestResponseSearchMapsValidationAndAvailabilityErrors(t *testing.T) {
	for _, test := range []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "invalid", err: responseservice.ErrInvalidResponseQuery, wantStatus: http.StatusBadRequest},
		{name: "unavailable", err: responseservice.ErrResponseReadUnavailable, wantStatus: http.StatusServiceUnavailable},
		{name: "internal", err: errors.New("SELECT secret FROM block_host"), wantStatus: http.StatusInternalServerError},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler := NewResponseHandler(&fakeResponseReadService{err: test.err})
			recorder := performResponseSearch(`{}`, handler.Search)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
			}
			body := strings.ToLower(recorder.Body.String())
			if strings.Contains(body, "select") || strings.Contains(body, "block_host") {
				t.Fatalf("response leaked internal detail: %s", recorder.Body.String())
			}
		})
	}
}

func performResponseSearch(body string, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/blocks/search", handler)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/blocks/search", bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, request)
	return recorder
}

type fakeResponseReadService struct {
	page      models.TrafficBlockPage
	err       error
	lastQuery models.BlockQuery
}

func (service *fakeResponseReadService) Search(_ context.Context, query models.BlockQuery) (models.TrafficBlockPage, error) {
	service.lastQuery = query
	return service.page, service.err
}

func responseBoolPointer(value bool) *bool { return &value }

func sameOptionalBool(left, right *bool) bool {
	return left == nil && right == nil || left != nil && right != nil && *left == *right
}
