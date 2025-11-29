package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID        string     `json:"id"gorm:"type:char(36);not null;uniqueIndex;primaryKey"`
	FirstName string     `json:"first_name" gorm:"type:varchar(50);not null"`
	LastName  string     `json:"last_name" gorm:"type:varchar(50);not null"`
	Email     string     `json:"email" gorm:"type:varchar(100);not null"`
	Phone     string     `json:"phone" gorm:"type:varchar(30);not null"`
	Course *Course `gorm:"-"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at"`
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
	
}