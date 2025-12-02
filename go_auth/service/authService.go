package service

import (
	"go_auth/model"
	"go_auth/utils"

	"github.com/gofiber/fiber/v2"
)

type AuthService interface {
	Register(user *model.User) (fiber.Map, error)
	Login(user *model.User) (fiber.Map, error)
}

type authService struct {
	userService UserService
}

func NewAuthService(userService UserService) AuthService {
	return &authService{
		userService: userService,
	}
}

func (s *authService) Register(user *model.User) (fiber.Map, error) {
	if err := s.userService.CreateUser(user); err != nil {
		return nil, err
	}

	token, err := utils.GenerateJWT(user.Name)
	if err != nil {
		return nil, err
	}
	return fiber.Map{
		"token": "Bearer " + token,
		"user":  user,
	}, nil
}

func (s *authService) Login(user *model.User) (fiber.Map, error) {
	foundUser, err := s.userService.GetUserByEmail(user.Email)
	if err != nil {
		return nil, err
	}

	if foundUser == nil {
		return nil, fiber.ErrNotFound
	}
	if foundUser.Password != user.Password {
		return nil, fiber.ErrUnauthorized
	}
	token, err := utils.GenerateJWT(foundUser.Name)
	if err != nil {
		return nil, err
	}
	return fiber.Map{
		"token": "Bearer " + token,
		"user":  foundUser,
	}, nil
}
