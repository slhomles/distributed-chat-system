package chat

// placeholder: message storage will be implemented in next commits

import (
	"log"
	"mid-project/source/common/models"
	"mid-project/source/server/db"
)

// Lưu tin nhắn mới vào PostgreSQL
func SaveMessage(msg *models.Message) {
	if err := db.DB.Create(msg).Error; err != nil {
		log.Printf("❌ Error saving message: %v", err)
	} else {
		log.Println("💾 Message saved to database")
	}
}

// Tải lịch sử tin nhắn của phòng (room)
func LoadHistory(roomID string, limit int) ([]models.Message, error) {
	var messages []models.Message
	err := db.DB.Where("room_id = ?", roomID).
		Order("timestamp desc").
		Limit(limit).
		Find(&messages).Error
	return messages, err
}
