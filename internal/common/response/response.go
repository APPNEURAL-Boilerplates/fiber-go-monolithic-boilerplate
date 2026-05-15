package response

import (
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/example/fiber-go-monolithic-boilerplate/internal/common/apperror"
	"github.com/example/fiber-go-monolithic-boilerplate/internal/common/requestid"
)

type Envelope struct {
	OK        bool       `json:"ok"`
	Data      any        `json:"data,omitempty"`
	Error     *ErrorBody `json:"error,omitempty"`
	RequestID string     `json:"requestId,omitempty"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func Success(c *fiber.Ctx, status int, data any) error {
	if status == 0 {
		status = http.StatusOK
	}

	return c.Status(status).JSON(Envelope{OK: true, Data: data, RequestID: requestid.Get(c)})
}

func NoContent(c *fiber.Ctx) error {
	return c.SendStatus(http.StatusNoContent)
}

func Error(c *fiber.Ctx, err error) error {
	appErr := apperror.From(err)
	if appErr == nil {
		appErr = apperror.Internal()
	}

	return c.Status(appErr.Status).JSON(Envelope{
		OK: false,
		Error: &ErrorBody{
			Code:    appErr.Code,
			Message: appErr.Message,
			Details: appErr.Details,
		},
		RequestID: requestid.Get(c),
	})
}
