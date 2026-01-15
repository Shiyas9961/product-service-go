package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Shiyas9961/product-service-go/internal/routes"
)

func TestHealthEndPoint(t *testing.T) {
	router := routes.SetupRoutes()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Code)
	}
}