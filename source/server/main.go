package main

import (
	"log"
	"source/server/chat"
	"source/server/db"
)

func main() {
	db.ConnectDB()
	serverB := chat.NewChatServer()
	serverB.SubscribeRoom("room1") // Cùng room ID để chia sẻ tin nhắn
	log.Println("[Server B] Running on port 50052")
	if err := serverB.Start(50052); err != nil {
		log.Fatalf("Server B lỗi: %v", err)
	}
}
