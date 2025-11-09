package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"source/client/chat"
	"source/client/config"
	"source/client/ui"
)

func main() {
	// Tạo một instance giao diện TUI
	tui := ui.NewChatUI()

	// Chạy ứng dụng
	if err := tui.Run(); err != nil {
		log.Fatalf("Lỗi khi chạy giao diện: %v", err)
	}
	// --- Load config ---
	cfg := config.LoadConfig()

	// --- Tạo ChatClient ---
	chatClient := &chat.ChatClient{Config: cfg}

	// --- Kết nối gRPC ---
	if err := chatClient.Connect(); err != nil {
		log.Fatalf("❌ Cannot connect: %v", err)
	}
	defer chatClient.Close()

	// --- Nhập user info ---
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

	// --- Chạy chat client ---
	if err := chatClient.Run(userID, roomID); err != nil {
		log.Fatalf("❌ Chat error: %v", err)
	}
}
