package models

import (
	"time"
)

type Event struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Title       string    `json:"title" gorm:"not null"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time" gorm:"not null"`
	EndTime     time.Time `json:"end_time" gorm:"not null"`
	UserID      uint      `json:"user_id" gorm:"not null;index"`
	Tasks       []Task    `json:"tasks,omitempty" gorm:"foreignKey:EventID"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
