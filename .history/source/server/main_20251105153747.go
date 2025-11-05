package main

import (
	"log"
	"source/server/chat"
)

func main() {
	serverA := chat.NewChatServer()
	serverA.SubscribeRoom("room1") // Cùng room ID để chia sẻ tin nhắn
	log.Println("[Server A] Running on port 50051")
	if err := serverA.Start(50051); err != nil {
		log.Fatalf("Server A  lỗi: %v", err)
	}
}
