package repository

import (
	"fmt"
	"os"

	"github.com/ebhlz88/baloch-dict/models"
	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Repository interface {
	AutoMigrate() error
	Close() error
	Ping() error
	GETDB() *gorm.DB
}

type postgresRepository struct {
	DB *gorm.DB
}

func InitDB() (Repository, error) {
	fmt.Println("Database Connection Initializing...")
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return &postgresRepository{
		DB: db,
	}, nil
}

func (r *postgresRepository) GETDB() *gorm.DB {
	return r.DB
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
