package health

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/example/fiber-go-monolithic-boilerplate/internal/common/response"
)

var startedAt = time.Now().UTC()

type statusResponse struct {
	Status    string    `json:"status"`
	StartedAt time.Time `json:"startedAt"`
	Uptime    string    `json:"uptime"`
}

func RegisterRoutes(router fiber.Router) {
	router.Get("/health", func(c *fiber.Ctx) error {
		return response.Success(c, http.StatusOK, statusResponse{
			Status:    "healthy",
			StartedAt: startedAt,
			Uptime:    time.Since(startedAt).Round(time.Second).String(),
		})
	})
}
