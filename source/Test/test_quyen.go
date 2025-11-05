package main

import (
	"fmt"
	"log"
	"time"

	"mid-project/source/server/chat"
	"mid-project/source/server/db"
	"mid-project/source/server/presence"
	"mid-project/source/server/proto"
)

func main() {
	fmt.Println("🚀 Bắt đầu kiểm tra module của Quyền (Lưu Message + Presence)")

	// 1️⃣ Khởi tạo kết nối database
	fmt.Println("\n🔹 Kiểm tra kết nối PostgreSQL...")
	db.InitPostgres()
	sqlDB := db.GetDB()
	if sqlDB == nil {
		log.Fatal("❌ Không kết nối được database!")
	}
	fmt.Println("✅ Kết nối PostgreSQL thành công!")

	// 2️⃣ Kiểm tra chức năng lưu message
	fmt.Println("\n🔹 Kiểm tra lưu tin nhắn...")
	msg := &proto.ChatRequest{
		UserId:    "user_test_01",
		RoomId:    "room_demo",
		Content:   "Hello from Quyền test!",
		Timestamp: time.Now().Unix(),
	}

	err := chat.SaveMessage(msg)
	if err != nil {
		log.Fatalf("❌ Lỗi khi lưu tin nhắn: %v", err)
	} else {
		fmt.Println("✅ Đã lưu tin nhắn thành công!")
	}

	// 3️⃣ Kiểm tra presence (Redis)
	fmt.Println("\n🔹 Kiểm tra lưu presence...")
	presence.InitPresenceStore()

	err = presence.SavePresence("user_test_01", "Server-1")
	if err != nil {
		log.Fatalf("❌ Lỗi khi lưu presence: %v", err)
	}
	fmt.Println("✅ Đã lưu presence user_test_01 -> Server-1")

	// 4️⃣ Kiểm tra lấy presence
	serverID, err := presence.GetPresence("user_test_01")
	if err != nil {
		log.Fatalf("❌ Lỗi khi đọc presence: %v", err)
	}
	fmt.Printf("✅ Presence tìm thấy: user_test_01 đang ở %s\n", serverID)

	// 5️⃣ Kiểm tra xóa presence
	fmt.Println("\n🔹 Kiểm tra xoá presence...")
	err = presence.RemovePresence("user_test_01")
	if err != nil {
		log.Fatalf("❌ Lỗi khi xoá presence: %v", err)
	}
	fmt.Println("✅ Đã xoá presence thành công!")

	fmt.Println("\n🎯 Hoàn tất kiểm tra module Quyền ✅")
}
