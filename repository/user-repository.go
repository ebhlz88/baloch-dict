package repository

import (
	"context"

	"github.com/ebhlz88/baloch-dict/models"
	"gorm.io/gorm"
)

type userRepository struct {
	DB *gorm.DB
}

type UserRepository interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	DeleteUser(ctx context.Context, id string) error
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{DB: db}
}

func (r *userRepository) CreateUser(ctx context.Context, user *models.User) error {
	return gorm.G[models.User](r.DB).Create(ctx, user)
}

func (r *userRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user, err := gorm.G[models.User](r.DB).Where("email = ?", email).First(ctx)
	if err != nil {
		return nil, err
	}
	return &user, nil

}

func (r *userRepository) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	user, err := gorm.G[models.User](r.DB).Where("id = ?", id).First(ctx)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) UpdateUser(ctx context.Context, user *models.User) error {
	_, err := gorm.G[models.User](r.DB).Where("id = ?", user.ID).Updates(ctx, *user)
	return err
}

func (r *userRepository) DeleteUser(ctx context.Context, id string) error {
	_, err := gorm.G[models.User](r.DB).Where("id = ?", id).Delete(ctx)
	return err
}
