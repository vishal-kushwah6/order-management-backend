package userrepo

import (
	"context"
	"orderManagement/internal/models"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	IsEmailExist(cts context.Context, email string) (bool, error)
	AddUserAddr(ctx context.Context, addr *models.Address) error
	UpdateRole(ctx context.Context, role models.Role, email string) error
}
