package models

import (
	"time"
)

// Words model
type Words struct {
	ID            string `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name          string `gorm:"not null" json:"name"`
	Meaning       string `gorm:"not null" json:"meaning"`
	ContributedBy string `json:"contributed_by"`
	VerifiedBy    string `json:"verified_by"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// User model
type User struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	Email     string    `gorm:"unique;not null" json:"email"`
	Password  string    `gorm:"not null" json:"password"`
	Role      string    `gorm:"default:'user'" json:"role"`
	Token     string    `json:"token"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
