package middleware

import (
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/example/fiber-go-monolithic-boilerplate/internal/common/apperror"
	"github.com/example/fiber-go-monolithic-boilerplate/internal/common/response"
)

func Recovery(logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic recovered",
					"panic", rec,
					"method", c.Method(),
					"path", c.Path(),
					"request_id", GetRequestID(c),
				)
				_ = response.Error(c, apperror.New(http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred.", nil))
			}
		}()
		return c.Next()
	}
}
