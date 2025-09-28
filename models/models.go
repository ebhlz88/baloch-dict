package models

import (
	"time"
)

// Words model
type Words struct {
	ID           string `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	WordBalochi  string `json:"word_balochi"`
	WordLatin    string `json:"word_latin"`
	PartOfSpeech string `gorm:"not null" json:"part_of_speech"`
	Dialect      string `gorm:"not null" json:"dialect"`
	Origin       string `gorm:"not null" json:"origin"`
	Status       string `gorm:"type:word_status;default:'pending'" json:"status"`
	CreatedBy    string `json:"created_by"`
	ApprovedBy   string `json:"approved_by"`
	Definition   string `gorm:"not null" json:"definition"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// examples
type Examples struct {
	ID          string `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	WordID      string `gorm:"type:uuid;not null" json:"word_id"`
	Example     string `gorm:"not null" json:"example"`
	Translation string `gorm:"not null" json:"translation"`
	StatusEnum  string `gorm:"default:'pending'" json:"status_enum"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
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
