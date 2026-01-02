package userrepo

import (
	"context"
	database "orderManagement/internal/Database"
	"orderManagement/internal/models"
)

type UserRepo struct {
	DB database.DBTX
}

func NewUserRepo(DB database.DBTX) UserRepository {
	return &UserRepo{
		DB: DB,
	}
}

func (u *UserRepo) Create(ctx context.Context, user *models.User) error {
	query := `INSERT INTO users(name,email,password)
	 	        VALUES($1,$2,$3)
				RETURNING id,role,created_at`

	return u.DB.QueryRowxContext(ctx, query, user.Name, user.Email, user.Password).Scan(&user.ID, &user.Role, &user.CreatedAt)

}

func (u *UserRepo) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT id,name,email,password,role,created_at
            FROM users
			WHERE email=$1`

	var user models.User
	err := u.DB.GetContext(ctx, &user, query, email)

	return &user, err
}

func (u *UserRepo) IsEmailExist(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS (
	          SELECT 1 FROM users 
			  WHERE email = $1
	 )`

	var exists bool
	err := u.DB.QueryRowxContext(ctx, query, email).Scan(&exists)

	return exists, err
}

func (u *UserRepo) AddUserAddr(ctx context.Context, addr *models.Address) error {

	query := `INSERT INTO addresses(user_id,city)
	           VALUES($1,$2)
			   RETURNING id`

	return u.DB.QueryRowxContext(ctx, query, addr.UserId, addr.City).Scan(&addr.ID)

}

func (u *UserRepo) UpdateRole(ctx context.Context, role models.Role, email string) error {
	query := `UPDATE users 
            SET role = $1
			WHERE email = $2
			RETURNING id
			`

	_, err := u.DB.ExecContext(ctx, query, role, email)
	return err
}
