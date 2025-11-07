package models

import (
	"time"
)

type Message struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"`
	SenderID  string    `gorm:"not null"`
	RoomID    string    `gorm:"not null"`
	Content   string    `gorm:"type:text"`
	Timestamp time.Time `gorm:"not null"` // ✅ Dùng time.Time thay vì int64
	CreatedAt time.Time
}
