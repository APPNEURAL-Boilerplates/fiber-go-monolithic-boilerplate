package requestid

import "github.com/gofiber/fiber/v2"

const ContextKey = "requestID"
const Header = "X-Request-Id"

func Get(c *fiber.Ctx) string {
	value := c.Locals(ContextKey)
	if value == nil {
		return ""
	}

	requestID, ok := value.(string)
	if !ok {
		return ""
	}

	return requestID
}
