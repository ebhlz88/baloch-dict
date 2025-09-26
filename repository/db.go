package repository

import (
	"context"
	"fmt"

	"github.com/ebhlz88/baloch-dict/models"
	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Repository interface {
	AutoMigrate() error
	Close() error
	Ping() error
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	DeleteUser(ctx context.Context, id string) error
}

type postgresRepository struct {
	DB *gorm.DB
}

func InitDB(host, port, user, password, dbname string) (Repository, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return &postgresRepository{
		DB: db,
	}, nil
}

func (r *postgresRepository) AutoMigrate() error {
	if err := r.DB.AutoMigrate(&models.User{}, &models.Words{}); err != nil {
		return err
	}
	return nil
}

func (r *postgresRepository) Close() error {
	sqlDB, err := r.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func (r *postgresRepository) Ping() error {
	sqlDB, err := r.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

func (r *postgresRepository) CreateUser(ctx context.Context, user *models.User) error {
	return gorm.G[models.User](r.DB).Create(ctx, user)
}

func (r *postgresRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user, err := gorm.G[models.User](r.DB).Where("email = ?", email).First(ctx)
	if err != nil {
		return nil, err
	}
	return &user, nil

}

func (r *postgresRepository) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	user, err := gorm.G[models.User](r.DB).Where("id = ?", id).First(ctx)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *postgresRepository) UpdateUser(ctx context.Context, user *models.User) error {
	_, err := gorm.G[models.User](r.DB).Where("id = ?", user.ID).Updates(ctx, *user)
	return err
}

func (r *postgresRepository) DeleteUser(ctx context.Context, id string) error {
	_, err := gorm.G[models.User](r.DB).Where("id = ?", id).Delete(ctx)
	return err
}
