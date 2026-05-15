package middleware

import (
	"github.com/gofiber/fiber/v2"

	"github.com/example/fiber-go-monolithic-boilerplate/internal/common/id"
	"github.com/example/fiber-go-monolithic-boilerplate/internal/common/requestid"
)

func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := c.Get(requestid.Header)
		if requestID == "" {
			requestID = id.New()
		}

		c.Locals(requestid.ContextKey, requestID)
		c.Set(requestid.Header, requestID)
		return c.Next()
	}
}

func GetRequestID(c *fiber.Ctx) string {
	return requestid.Get(c)
}
