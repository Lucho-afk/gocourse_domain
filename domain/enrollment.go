package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Enrollment struct {
	ID        string     `json:"id" gorm:"type:char(36); primaryKey; not null; unique_index"`
	UserID    string     `json:"user_id,omitempty" gorm:"type:char(36)"`
	User      *User      `json:"user,omitempty"`
	CourseID  string     `json:"course_id,omitempty" gorm:"type:char(36);not null"`
	Course    *Course    `json:"course,omitempty"`
	Status    string     `json:"status" gorm:"type:char(2)"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

func (c *Enrollment) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}