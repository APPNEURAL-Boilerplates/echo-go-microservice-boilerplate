package common

import "github.com/labstack/echo/v4"

type SuccessResponse struct {
	OK   bool `json:"ok"`
	Data any  `json:"data,omitempty"`
}

type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	OK    bool         `json:"ok"`
	Error ErrorPayload `json:"error"`
}

func JSON(c echo.Context, status int, data any) error {
	return c.JSON(status, SuccessResponse{OK: true, Data: data})
}

func ErrorResponseJSON(c echo.Context, err error) error {
	appError := ToAppError(err)
	return c.JSON(appError.Status, ErrorResponse{
		OK: false,
		Error: ErrorPayload{
			Code:    appError.Code,
			Message: appError.Message,
		},
	})
}
