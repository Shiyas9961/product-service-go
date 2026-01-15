package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Shiyas9961/product-service-go/internal/routes"
)

func TestGetProductsUnauthrized(t *testing.T) {
	router := routes.SetupRoutes()

	req := httptest.NewRequest(http.MethodGet, "/api/products", nil)
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", res.Code)
	}
}