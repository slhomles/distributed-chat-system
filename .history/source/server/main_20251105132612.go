package main

import (
	"log"
	"source/server/chat"
)

func main() {
	server := chat.NewChatServer()
	if err := server.Start(50052); err != nil {
		log.Fatalf("Failed to start ChatServer: %v", err)
	}
}
