package models

import (
	"time"
)

type Message struct {
	ID        uint   `gorm:"primaryKey;autoIncrement"`
	SenderID  string `gorm:"not null"`
	RoomID    string `gorm:"not null"`
	Content   string `gorm:"type:text"`
	Timestamp int64  `gorm:"not null"`
	CreatedAt time.Time
}
