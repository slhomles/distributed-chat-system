package main

import (
	"log"
	"mid-project/source/server/chat"
	"mid-project/source/server/db"
	"mid-project/source/server/presence"
)

func main() {
	db.InitPostgres()
	presence.InitPresenceStore()

	server := chat.NewChatServer()
	if err := server.Start(50051); err != nil {
		log.Fatalf("Failed to start ChatServer: %v", err)
	}
}
