package main

import (
	"fmt"
	"log"
	"time"

	"mid-project/source/common/models"
	"mid-project/source/server/chat"
	"mid-project/source/server/db"
	"mid-project/source/server/presence"
)

func main() {
	fmt.Println("🚀 Bắt đầu kiểm tra module của Quyền...")

	// 1️⃣ Kết nối PostgreSQL
	fmt.Println("🧩 Đang kiểm tra kết nối PostgreSQL...")
	db.InitPostgres()
	fmt.Println("✅ PostgreSQL đã sẵn sàng!")

	// 2️⃣ Kiểm tra Redis (presence)
	fmt.Println("🧩 Đang khởi tạo Redis (Presence Store)...")
	presence.InitPresenceStore()

	userID := "user_123"
	serverID := "Server-1"

	if err := presence.SavePresence(userID, serverID); err != nil {
		log.Fatalf("❌ Lỗi lưu presence: %v", err)
	}

	got, err := presence.GetPresence(userID)
	if err != nil {
		log.Fatalf("❌ Lỗi đọc presence: %v", err)
	}

	if got == serverID {
		fmt.Printf("✅ Presence hoạt động đúng: %s đang ở %s\n", userID, got)
	} else {
		fmt.Printf("⚠️ Presence sai: expected=%s, got=%s\n", serverID, got)
	}

	// 3️⃣ Kiểm tra lưu tin nhắn vào PostgreSQL
	fmt.Println("🧩 Đang kiểm tra lưu tin nhắn...")

	msg := &models.Message{
		SenderID:  userID,
		RoomID:    "room_test",
		Content:   "Xin chào từ Quyền 👋",
		Timestamp: time.Now(),
	}

	chat.SaveMessage(msg)

	fmt.Println("✅ Đã gọi SaveMessage(), kiểm tra trong database để xác nhận.")
	fmt.Println("🎉 Tất cả bài kiểm tra hoàn tất!")
}
