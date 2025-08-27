package user

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gitlab.spesolution.net/yogi.subekti/vault-project/pkg/log"
)

type Handler struct {
	UseCase UseCase
}

func NewUserHandler(app *fiber.App, uc UseCase) {
	h := &Handler{UseCase: uc}

	app.Get("/users/getAll", h.GetUsers)
	app.Get("/users/:id", h.GetUserByID)
	app.Post("/users/create", h.CreateUser)

}

func (h *Handler) GetUsers(c *fiber.Ctx) error {
	users, err := h.UseCase.GetUsers()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	log.Logger.Println(users)
	return c.JSON(users)
}

func (h *Handler) GetUserByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	user, err := h.UseCase.GetUserByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}
	log.Logger.Println(user)
	return c.JSON(user)
}

func (h *Handler) CreateUser(c *fiber.Ctx) error {
	var u User
	if err := c.BodyParser(&u); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}

	if err := h.UseCase.RegisterUser(&u); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "user created"})
}
