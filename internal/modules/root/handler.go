package root

import (
	"net/http"

	"github.com/example/echo-go-microservice-boilerplate/internal/config"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	cfg config.Config
}

func NewHandler(cfg config.Config) *Handler {
	return &Handler{cfg: cfg}
}

func (h *Handler) Get(c echo.Context) error {
	return c.JSON(http.StatusOK, echo.Map{
		"ok":      true,
		"service": h.cfg.ServiceName,
		"message": "Go microservice is running",
		"endpoints": echo.Map{
			"health": "/api/v1/health",
			"ready":  "/api/v1/ready",
			"items":  "/api/v1/items",
		},
	})
}
