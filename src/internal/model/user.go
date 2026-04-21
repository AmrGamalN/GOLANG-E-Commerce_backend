package model

type User struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Email    string `gorm:"unique;not null" json:"email" validate:"required,email"`
	Password string `gorm:"not null" json:"-" validate:"required,min=8"`
	Role     string `gorm:"not null" json:"role" validate:"required,oneof=admin user"`
}