// struct dùng chung cho client-server
package models

import "time"

type Message struct {
	ID        uint      `gorm:"primaryKey"`
	SenderID  string    `gorm:"not null"`
	RoomID    string    `gorm:"not null"`
	Content   string    `gorm:"type:text"`
	Timestamp time.Time `gorm:"autoCreateTime"`
}
