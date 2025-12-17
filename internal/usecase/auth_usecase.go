package usecase

import (
	"context"
	"fmt"
	"skyhouse-go/internal/domain/entity"
	"skyhouse-go/internal/domain/repository"
	"skyhouse-go/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase struct {
	userRepo   repository.UserRepository
	jwtService *jwt.JWTService
}

func NewAuthUsecase(userRepo repository.UserRepository, jwtService *jwt.JWTService) *AuthUsecase {
	return &AuthUsecase{
		userRepo:   userRepo,
		jwtService: jwtService,
	}
}

func (a *AuthUsecase) Register(ctx context.Context, email, password, name string) (*entity.User, error) {
	if email == "" || password == "" || name == "" {
		return nil, fmt.Errorf("email, password, and name are required")
	}

	// Check if user already exists
	existingUser, _ := a.userRepo.GetByEmail(ctx, email)
	if existingUser != nil {
		return nil, fmt.Errorf("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &entity.User{
		Email:    email,
		Password: string(hashedPassword),
		Name:     name,
	}

	err = a.userRepo.Create(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (a *AuthUsecase) Login(ctx context.Context, email, password string) (string, *entity.User, error) {
	if email == "" || password == "" {
		return "", nil, fmt.Errorf("email and password are required")
	}

	user, err := a.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", nil, fmt.Errorf("invalid credentials")
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", nil, fmt.Errorf("invalid credentials")
	}

	// Generate JWT token
	token, err := a.jwtService.GenerateToken(user.ID, user.Email)
	if err != nil {
		return "", nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return token, user, nil
}
