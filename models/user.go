package models

import (
	"github.com/google/uuid"
	"gopkg.in/validator.v2"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	ID       uuid.UUID `gorm:"type:uuid;default:gen_random_uuid()" json:"id"`
	Name     string    `gorm:"not null" json:"name" validate:"nonzero"`
	Email    string    `gorm:"uniqueIndex;not null" json:"email" validate:"nonzero,regexp=^[a-z0-9._%+-]+@[a-z0-9.-]+\\.[a-z]{2\\,}$"`
	IsActive bool      `gorm:"default:true" json:"isActive"`
}

var Users []User

func ValidateUser(user *User) error {
	if err := validator.Validate(user); err != nil {
		return err
	}
	return nil
}
