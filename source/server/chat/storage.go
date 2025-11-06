package chat

import (
	"log"
	"source/server/db"
)

// SaveMessage lưu tin nhắn mới vào PostgreSQL
func SaveMessage(roomID, senderID, content string) error {
	message := db.Message{
		RoomID:   roomID,
		SenderID: senderID,
		Content:  content,
	}

	result := db.DB.Create(&message)
	if result.Error != nil {
		log.Printf("[DB] ❌ Lỗi lưu message: %v", result.Error)
		return result.Error
	}

	log.Printf("[DB] 💾 Đã lưu tin nhắn: %s (%s)", senderID, roomID)
	return nil
}

// LoadHistory tải danh sách tin nhắn của 1 room
func LoadHistory(roomID string, limit int) ([]db.Message, error) {
	var messages []db.Message

	result := db.DB.
		Where("room_id = ?", roomID).
		Order("timestamp DESC").
		Limit(limit).
		Find(&messages)

	if result.Error != nil {
		log.Printf("[DB] ❌ Lỗi tải lịch sử: %v", result.Error)
		return nil, result.Error
	}

	// Đảo ngược thứ tự để hiển thị từ cũ → mới
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}
