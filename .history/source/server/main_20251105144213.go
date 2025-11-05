package main

import (
	"log"
	"source/server/chat"
)

func main() {
	server := chat.NewChatServer()

	// Đăng ký các room mà server này sẽ lắng nghe từ NATS
	go server.SubscribeRoom("room1")
	go server.SubscribeRoom("room2")

	if err := server.Start(50051); err != nil {
		log.Fatalf("❌ Lỗi khởi động server: %v", err)
	}
}
