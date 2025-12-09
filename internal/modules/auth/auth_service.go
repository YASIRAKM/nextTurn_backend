package auth

import (
	"errors"
	"nextturn-backend/internal/models"
	

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(name, email, password, role string) error
	Login(email, password string) (*models.User, error)
}

type authService struct {
	repo AuthRepository
}

func NewAuthService(r AuthRepository) AuthService {
	return &authService{repo: r}
}

func (s *authService) Register(name, email, password, role string) error{
	existing, _ := s.repo.FindByMail(email)
	if existing.ID != 0 {
		return  errors.New("email already in use")
		
	}
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), 12)

	user := models.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
		Role:     role, // "admin" or "user"
	}

	return s.repo.CreateUser(&user)
}

func (s *authService) Login(email, password string) (*models.User, error) {
	user, err := s.repo.FindByMail(email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}