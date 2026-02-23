package auth

import (
	"errors"

	"github.com/MLbeL/LinkShortener/internal/user"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	UserRepo *user.UserRepository
}

func NewAuthService(userRepo *user.UserRepository) *AuthService {
	return &AuthService{UserRepo: userRepo}
}

func (service *AuthService) Register(email, password, name string) (string, error) {
	existedUser, _ := service.UserRepo.FindByEmail(email)
	if existedUser != nil {
		return "", errors.New(ErrUserExists)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	user := &user.User{Email: email, Password: string(hashedPassword), Name: name}
	_, err = service.UserRepo.Create(user)
	if err != nil {
		return "", err
	}
	return user.Email, nil
}

func (service *AuthService) Login(email, password string) (string, error) {
	existedUser, _ := service.UserRepo.FindByEmail(email)
	if existedUser == nil {
		return "", errors.New(ErrNotComparedEmailOrPassword)
	}
	isValid := bcrypt.CompareHashAndPassword([]byte(existedUser.Password), []byte(password))
	if isValid != nil {
		return "", errors.New(ErrNotComparedEmailOrPassword)
	}
	return existedUser.Email, nil
}
