package app

import (
	"io"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/example/echo-go-microservice-boilerplate/internal/config"
	"github.com/example/echo-go-microservice-boilerplate/internal/modules/health"
	"github.com/example/echo-go-microservice-boilerplate/internal/modules/items"
	"github.com/example/echo-go-microservice-boilerplate/internal/modules/root"
)

func NewRouter(cfg config.Config, logger *slog.Logger) *echo.Echo {
	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(io.Discard, nil))
	}

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Recover())

	rootHandler := root.NewHandler(cfg)
	healthHandler := health.NewHandler(cfg)

	itemRepository := items.NewMemoryRepository()
	itemService := items.NewService(itemRepository)
	itemHandler := items.NewHandler(itemService)

	e.GET("/", rootHandler.Get)

	v1 := e.Group("/api/v1")
	v1.GET("/health", healthHandler.Health)
	v1.GET("/ready", healthHandler.Ready)

	itemsGroup := v1.Group("/items")
	itemsGroup.GET("", itemHandler.List)
	itemsGroup.POST("", itemHandler.Create)
	itemsGroup.GET("/:id", itemHandler.Get)

	e.RouteNotFound("/*", func(c echo.Context) error {
		return c.JSON(http.StatusNotFound, echo.Map{
			"ok": false,
			"error": echo.Map{
				"code":    "NOT_FOUND",
				"message": "Route not found",
			},
		})
	})

	return e
}
