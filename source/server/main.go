package main

import (
	"log"
	"source/server/chat"
	"source/server/db"
	"source/server/presence"
	"time"
)

func main() {
	db.ConnectDB()
	presence.InitRedis()

	serverID := "serverB"

	// Ghi presence của server khi khởi động
	presence.SetPresence(serverID, "online")

	// Tạo goroutine để keep-alive mỗi 5s
	go func() {
		for {
			time.Sleep(5 * time.Second)
			presence.RefreshPresence(serverID)
		}
	}()

	// Khởi chạy server chat
	serverB := chat.NewChatServer()
	serverB.SubscribeRoom("room1")
	log.Println("[Server B] Running on port 50052")

	if err := serverB.Start(50052); err != nil {
		log.Fatalf("Server B lỗi: %v", err)
	}
}
