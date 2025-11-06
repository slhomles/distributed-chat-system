package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"source/client/chat"
	"source/client/config"
)

func main() {
	cfg := config.LoadConfig()

	chatClient := &chat.ChatClient{Config: cfg}
	if err := chatClient.Connect(); err != nil {
		log.Fatalf("❌ Cannot connect: %v", err)
	}
	defer chatClient.Close()

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Nhập user ID: ")
	userID, _ := reader.ReadString('\n')
	userID = strings.TrimSpace(userID)

	fmt.Printf("Nhập room ID (Enter để dùng mặc định: %s): ", cfg.DefaultRoomID)
	roomID, _ := reader.ReadString('\n')
	roomID = strings.TrimSpace(roomID)
	if roomID == "" {
		roomID = cfg.DefaultRoomID
	}

	// Chạy goroutine gửi/nhận tin nhắn
	if err := chatClient.Run(userID, roomID); err != nil {
		log.Fatalf("❌ Chat error: %v", err)
	}
}
