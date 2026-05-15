package app

import (
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/example/fiber-go-monolithic-boilerplate/internal/common/apperror"
	"github.com/example/fiber-go-monolithic-boilerplate/internal/common/response"
	"github.com/example/fiber-go-monolithic-boilerplate/internal/config"
	"github.com/example/fiber-go-monolithic-boilerplate/internal/http/middleware"
	"github.com/example/fiber-go-monolithic-boilerplate/internal/modules/health"
	"github.com/example/fiber-go-monolithic-boilerplate/internal/modules/root"
	"github.com/example/fiber-go-monolithic-boilerplate/internal/modules/users"
)

func NewRouter(cfg config.Config, logger *slog.Logger) *fiber.App {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
	})

	app.Use(
		middleware.RequestID(),
		middleware.SecurityHeaders(),
		middleware.CORS(cfg.AllowedOrigins),
		middleware.Recovery(logger),
		middleware.Logger(logger),
	)

	root.RegisterRoutes(app, cfg)
	health.RegisterRoutes(app)

	api := app.Group("/api/v1")
	userRepository := users.NewInMemoryRepository()
	userService := users.NewService(userRepository)
	userHandler := users.NewHandler(userService)
	users.RegisterRoutes(api, userHandler)

	app.Use(func(c *fiber.Ctx) error {
		return response.Error(c, apperror.New(
			http.StatusNotFound,
			"NOT_FOUND",
			"The requested endpoint was not found.",
			nil,
		))
	})

	return app
}
