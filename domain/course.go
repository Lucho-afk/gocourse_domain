package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Course struct {
	ID        string         `json:"id" gorm:"type:char(36);not null;uniqueIndex;primaryKey"`
	Name      string         `json:"name" gorm:"type:varchar(100);not null"`
	StartDate time.Time      `json:"start_date" gorm:"type:date;not null"`
	EndDate   time.Time      `json:"end_date" gorm:"type:date;not null"`
	User *User `gorm:"-"`
	CreatedAt *time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt *time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

func (c *Course) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}