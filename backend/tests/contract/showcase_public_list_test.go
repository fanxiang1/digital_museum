package contract

import (
	"net/http"
	"net/http/httptest"
	"testing"

	router "digital_museum/backend/internal/transport/http"
)

func TestPublicListRequiresSiteID(t *testing.T) {
	handler := router.NewRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/public/showcase", nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 got %d", res.Code)
	}
}

func TestPublicListReturnsDataSourceHeader(t *testing.T) {
	handler := router.NewRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/public/showcase?siteId=site-1", nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", res.Code)
	}
	if source := res.Header().Get("X-Data-Source"); source == "" {
		t.Fatal("expected X-Data-Source header")
	}
}
