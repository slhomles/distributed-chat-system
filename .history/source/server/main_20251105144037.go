package main

import (
	"log"
	"source/server/chat"
)

func main() {
	server := chat.NewChatServer()

	// Kết nối và lắng nghe 2 phòng
	go server.SubscribeRoom("room1")
	go server.SubscribeRoom("room2")

	if err := server.Start(50051); err != nil {
		log.Fatal(err)
	}
}
