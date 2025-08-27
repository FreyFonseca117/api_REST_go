package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	FirstName string         `json:"first_name" gorm:"size:255;not null" binding:"required"`
	LastName  string         `json:"last_name" gorm:"size:255;not null" binding:"required"`
	Age       int            `json:"age" gorm:"not null" binding:"required,min=0,max=150"`
	Email     string         `json:"email" gorm:"size:255;not null;unique" binding:"required,email"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// TableName especifica el nombre de la tabla
func (User) TableName() string {
	return "users"
}

// UserResponse para respuestas de la API
type UserResponse struct {
	ID        uint      `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Age       int       `json:"age"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
