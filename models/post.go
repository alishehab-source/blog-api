package models

import (
    "time"
    "gorm.io/gorm"
)

type Post struct {
    ID        uint           `gorm:"primaryKey" json:"id"`
    Title     string         `gorm:"type:varchar(200);not null" json:"title" validate:"required,min=3,max=200"`
    Content   string         `gorm:"type:text;not null" json:"content" validate:"required,min=10"`
    Category  string         `gorm:"type:varchar(100)" json:"category" validate:"omitempty,min=2,max=100"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Post) TableName() string {
    return "posts"
}