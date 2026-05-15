package health

import (
	"net/http"
	"time"

	"github.com/example/echo-go-microservice-boilerplate/internal/config"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	cfg       config.Config
	startedAt time.Time
}

func NewHandler(cfg config.Config) *Handler {
	return &Handler{
		cfg:       cfg,
		startedAt: time.Now().UTC(),
	}
}

func (h *Handler) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, echo.Map{
		"ok":             true,
		"status":         "healthy",
		"service":        h.cfg.ServiceName,
		"environment":    h.cfg.Environment,
		"uptime_seconds": int(time.Since(h.startedAt).Seconds()),
		"timestamp":      time.Now().UTC().Format(time.RFC3339),
	})
}

func (h *Handler) Ready(c echo.Context) error {
	return c.JSON(http.StatusOK, echo.Map{
		"ok":      true,
		"status":  "ready",
		"service": h.cfg.ServiceName,
	})
}
