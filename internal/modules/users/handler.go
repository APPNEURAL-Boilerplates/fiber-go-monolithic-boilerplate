package users

import (
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/example/fiber-go-monolithic-boilerplate/internal/common/apperror"
	"github.com/example/fiber-go-monolithic-boilerplate/internal/common/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func RegisterRoutes(router fiber.Router, handler *Handler) {
	users := router.Group("/users")
	users.Get("", handler.List)
	users.Post("", handler.Create)
	users.Get("/:id", handler.GetByID)
	users.Patch("/:id", handler.Update)
	users.Delete("/:id", handler.Delete)
}

func (h *Handler) List(c *fiber.Ctx) error {
	users, err := h.service.List(c.Context())
	if err != nil {
		return response.Error(c, err)
	}
	return response.Success(c, http.StatusOK, users)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	var request CreateUserRequest
	if err := c.BodyParser(&request); err != nil {
		return response.Error(c, apperror.Validation("Invalid request body.", map[string]any{"reason": err.Error()}))
	}

	user, err := h.service.Create(c.Context(), request)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Success(c, http.StatusCreated, user)
}

func (h *Handler) GetByID(c *fiber.Ctx) error {
	user, err := h.service.GetByID(c.Context(), c.Params("id"))
	if err != nil {
		return response.Error(c, err)
	}
	return response.Success(c, http.StatusOK, user)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	var request UpdateUserRequest
	if err := c.BodyParser(&request); err != nil {
		return response.Error(c, apperror.Validation("Invalid request body.", map[string]any{"reason": err.Error()}))
	}

	user, err := h.service.Update(c.Context(), c.Params("id"), request)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Success(c, http.StatusOK, user)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	if err := h.service.Delete(c.Context(), c.Params("id")); err != nil {
		return response.Error(c, err)
	}
	return response.NoContent(c)
}
