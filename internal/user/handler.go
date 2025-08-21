package user

import (
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	UseCase UseCase
}

func NewUserHandler(app *fiber.App, uc UseCase) {
	h := &Handler{UseCase: uc}

	app.Get("/users/getAll", h.GetUsers)

}

func (h *Handler) GetUsers(c *fiber.Ctx) error {
	users, err := h.UseCase.GetUsers()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(users)
}
