package router

import (
	"net/http"
	"testing"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/provider"

	"github.com/gin-gonic/gin"
)

func TestSetupRouterRegistersSupplierStockRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{}
	engine := SetupRouter(cfg, &provider.Container{Config: cfg})
	routes := engine.Routes()

	for _, want := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/supplier/products/:id/stock-summary"},
		{http.MethodGet, "/api/v1/supplier/products/:id/cards"},
		{http.MethodPost, "/api/v1/supplier/products/:id/cards"},
		{http.MethodDelete, "/api/v1/supplier/cards/:card_id"},
		{http.MethodPost, "/api/v1/supplier/daily-reset"},
		{http.MethodGet, "/api/v1/admin/suppliers/:id/cards"},
		{http.MethodGet, "/api/v1/admin/suppliers/:id/stock-events"},
		{http.MethodGet, "/api/v1/admin/products/:id/supplier-stock-summary"},
	} {
		if !routeExists(routes, want.method, want.path) {
			t.Fatalf("route %s %s was not registered", want.method, want.path)
		}
	}
}

func routeExists(routes gin.RoutesInfo, method, path string) bool {
	for _, route := range routes {
		if route.Method == method && route.Path == path {
			return true
		}
	}
	return false
}
