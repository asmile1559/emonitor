package models

import (
	"time"

	"gorm.io/gorm"
)

type PowerUsageModel struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	Time    string `gorm:"index:idx_time,unique"`
	RoomNo  string
	Balance string
	Rate    string
	Money   string
	Energy  float64
}
