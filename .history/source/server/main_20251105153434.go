package main

import (
	"log"
	"source/server/chat"
)

func main() {
	serverC := chat.NewChatServer()
	serverC.SubscribeRoom("room1") // Cùng room ID để chia sẻ tin nhắn
	log.Println("[Server C] Running on port 50053")
	if err := serverC.Start(50052); err != nil {
		log.Fatalf("Server B lỗi: %v", err)
	}
}
