package controller

import (
	"go_auth/model"
	"go_auth/service"

	"github.com/gofiber/fiber/v2"
)

func AuthController(app *fiber.App, authService service.AuthService) {
	api := app.Group("/api/auth")
	api.Post("/register", func(c *fiber.Ctx) error {
		var user model.User
		if err := c.BodyParser(&user); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Cannot parse JSON",
			})
		}

		res, err := authService.Register(&user)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Cannot create user",
			})
		}

		return c.Status(fiber.StatusCreated).JSON(res)
	})

	api.Post("/login", func(c *fiber.Ctx) error {
		var user model.User
		if err := c.BodyParser(&user); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Cannot parse JSON",
			})
		}

		res, err := authService.Login(&user)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Cannot login user",
			})
		}

		return c.Status(fiber.StatusOK).JSON(res)
	})
}
