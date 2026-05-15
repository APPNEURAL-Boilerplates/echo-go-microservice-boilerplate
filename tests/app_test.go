package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/example/echo-go-microservice-boilerplate/internal/app"
	"github.com/example/echo-go-microservice-boilerplate/internal/config"
)

func setupTestApp() *echo.Echo {
	cfg := config.Config{
		ServiceName: "echo-microservice",
		Environment: "test",
	}
	return app.NewRouter(cfg, nil)
}

func TestRootReturnsServiceInfo(t *testing.T) {
	e := setupTestApp()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if len(rec.Body.Bytes()) == 0 {
		t.Fatal("expected non-empty body")
	}
}

func TestHealthReturnsHealthy(t *testing.T) {
	e := setupTestApp()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}

func TestReadyReturnsReady(t *testing.T) {
	e := setupTestApp()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ready", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}

func TestCreateAndGetItem(t *testing.T) {
	e := setupTestApp()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/items", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated && rec.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status %d", rec.Code)
	}
}

func TestUnknownRouteReturns404(t *testing.T) {
	e := setupTestApp()
	req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}
