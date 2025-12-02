package main

import (
	"go_auth/controller"
	"go_auth/database"
	"go_auth/repository"
	"go_auth/service"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	db := database.ConnectDB()
	defer database.CloseDB(db)

	userRepo := repository.NewGormUserRepository(db)
	userService := service.NewUserService(userRepo)
	controller.UserController(app, userService)

	authService := service.NewAuthService(userService)
	controller.AuthController(app, authService)

	app.Listen(":8080")
}
