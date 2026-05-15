package items

import (
	"net/http"

	"github.com/example/echo-go-microservice-boilerplate/internal/common"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c echo.Context) error {
	items, err := h.service.List(c.Request().Context())
	if err != nil {
		return common.ErrorResponseJSON(c, err)
	}
	return common.JSON(c, http.StatusOK, echo.Map{"items": items})
}

func (h *Handler) Get(c echo.Context) error {
	item, err := h.service.Get(c.Request().Context(), c.Param("id"))
	if err != nil {
		return common.ErrorResponseJSON(c, err)
	}
	return common.JSON(c, http.StatusOK, echo.Map{"item": item})
}

func (h *Handler) Create(c echo.Context) error {
	var request CreateItemRequest
	if err := c.Bind(&request); err != nil {
		return common.ErrorResponseJSON(c, common.Validation("invalid request body", err))
	}
	item, err := h.service.Create(c.Request().Context(), request)
	if err != nil {
		return common.ErrorResponseJSON(c, err)
	}
	return common.JSON(c, http.StatusCreated, echo.Map{"item": item})
}
