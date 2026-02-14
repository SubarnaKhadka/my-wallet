package service

import (
	"context"
	"errors"
	"fmt"
	"my-wallet/services/user-service/internal/model"
	"my-wallet/services/user-service/internal/repository"
	"my-wallet/services/user-service/internal/utils"

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Signup(ctx context.Context, user model.User) error
	Login(ctx context.Context, user model.User) (string, error)
}

type authService struct {
	userRepository repository.UserRepository
	userService    UserService
}

func NewAuthService(userRepository repository.UserRepository, userService UserService) AuthService {
	return &authService{
		userRepository: userRepository,
		userService:    userService,
	}
}

func (s *authService) Signup(ctx context.Context, user model.User) error {
	_, err := s.userRepository.FindByEmail(ctx, user.Email)
	if err == nil {
		return fmt.Errorf("User with email already exists")
	}

	user.SetRole(model.RoleUser)

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(user.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	user.SetPassword(string(hashedPassword))

	if _, err := s.userService.Create(ctx, user); err != nil {
		return err
	}

	return nil
}

func (s *authService) Login(ctx context.Context, user model.User) (string, error) {
	existingUser, err := s.userRepository.FindByEmail(ctx, user.Email)
	if err != nil {
		return "", fmt.Errorf("User not found")
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(existingUser.Password),
		[]byte(user.Password),
	); err != nil {
		return "", errors.New("invalid email or password")
	}

	token, err := utils.GenerateAccessToken(user.ID, user.Email, existingUser.Role)
	if err != nil {
		return "", err
	}

	return token, nil
}
