package userservice

import (
	"context"
	"errors"
	"fmt"
	database "orderManagement/internal/Database"
	"orderManagement/internal/dto"
	"orderManagement/internal/middleware"
	"orderManagement/internal/models"
	"orderManagement/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	Repository repository.RepositoryManger
	JwtSecret  string
	pg         *database.Postgres
}

func NewUserService(repository repository.RepositoryManger, secret string, pg *database.Postgres) *UserService {
	return &UserService{
		Repository: repository,
		JwtSecret:  secret,
		pg:         pg,
	}
}

func (s *UserService) RegisterUser(ctx context.Context, req *dto.RegisterRequest) (dto.RegisterResponse, error) {
	hashpass, err := hashpassword(req.Password)
	var res dto.RegisterResponse
	if err != nil {
		return res, err
	}

	exists, err := s.Repository.UserRepo.IsEmailExist(ctx, req.Email)

	if err != nil {
		return res, err
	}

	if exists {
		return res, errors.New("email already exists")
	}

	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashpass,
	}

	err = s.Repository.UserRepo.Create(ctx, &user)

	if err != nil {
		return res, err
	}

	return dto.RegisterResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}, nil

}

func (s *UserService) Login(ctx context.Context, req *dto.LoginRequest) (string, error) {
	user, err := s.Repository.UserRepo.GetUserByEmail(ctx, req.Email)

	if err != nil {
		fmt.Println(err)
		return "", errors.New("invalid email or password")
	}

	err1 := camparePassword(req.Password, user.Password)
	if err1 != nil {
		return "", errors.New("invalid email or password")
	}

	token, err2 := middleware.GenrateJwtToken(user.ID, user.Role, s.JwtSecret)
	if err2 != nil {
		return "", err
	}
	return token, nil
}

func (s *UserService) AddAddress(ctx context.Context, user_id string, city string) error {
	addr := models.Address{
		UserId: user_id,
		City:   city,
	}
	err := s.Repository.UserRepo.AddUserAddr(ctx, &addr)
	if err != nil {
		return err
	}
	return nil
}

func (s *UserService) UpdateRole(ctx context.Context, req dto.UpdateRole) error {
	email := req.Email
	role := req.Role

	err := s.Repository.UserRepo.UpdateRole(ctx, role, email)
	return err
}

func camparePassword(password string, hashpassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashpassword), []byte(password))
}

func hashpassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}
