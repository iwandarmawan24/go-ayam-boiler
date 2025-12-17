package usecase

import (
	"context"
	"fmt"
	"skyhouse-go/internal/domain/entity"
	"skyhouse-go/internal/domain/repository"
)

type UserUsecase struct {
	userRepo repository.UserRepository
}

func NewUserUsecase(userRepo repository.UserRepository) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
	}
}

func (u *UserUsecase) GetUserByID(ctx context.Context, id int64) (*entity.User, error) {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

func (u *UserUsecase) ListUsers(ctx context.Context, limit, offset int) ([]*entity.User, error) {
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	users, err := u.userRepo.List(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	return users, nil
}

func (u *UserUsecase) UpdateUser(ctx context.Context, user *entity.User) error {
	if user.ID == 0 {
		return fmt.Errorf("user id is required")
	}

	if user.Email == "" || user.Name == "" {
		return fmt.Errorf("email and name are required")
	}

	err := u.userRepo.Update(ctx, user)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (u *UserUsecase) DeleteUser(ctx context.Context, id int64) error {
	if id == 0 {
		return fmt.Errorf("user id is required")
	}

	err := u.userRepo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}
