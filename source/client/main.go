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
	pb "source/server/proto"

	"context"
)

func main() {
	// --- 1. Load config ---
	cfg := config.LoadConfig()

	// --- 2. Nhập user info ---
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
	// --- 3. Tạo ChatClient & Kết nối gRPC ---
	chatClient := &chat.ChatClient{Config: cfg}
	if err := chatClient.Connect(); err != nil {
		log.Fatalf("❌ Cannot connect: %v", err)
	}
	defer chatClient.Close()

	// --- 4. Bắt đầu Stream ---
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := chatClient.StartStream(ctx)
	if err != nil {
		log.Fatalf("❌ Cannot start stream: %v", err)
	}

	// --- 5. Tạo TUI và liên kết ---
	tui := ui.NewChatUI()
	tui.SetStream(stream)      // Gán stream cho TUI
	tui.SetUsername(userID)    // Gán username cho TUI
	tui.SetCurrentRoom(roomID) // Gán room cho TUI

	// --- 6. Chạy Goroutine nhận tin nhắn ---
	// Goroutine này sẽ nhận tin từ gRPC và gọi tui.AddMessage
	go chatClient.ReceiveMessages(stream, tui)

	// --- 7. Gửi tin nhắn "tham gia phòng" ---
	err = stream.Send(&pb.ChatRequest{
		UserId:  "System", // Hoặc userID
		RoomId:  roomID,
		Content: fmt.Sprintf("%s đã tham gia phòng %s", userID, roomID),
	})
	if err != nil {
		log.Fatalf("❌ Lỗi gửi tin nhắn join: %v", err)
	}

	// --- 8. Chạy TUI (Đây là vòng lặp chính) ---
	// tui.Run() sẽ block cho đến khi người dùng thoát
	if err := tui.Run(); err != nil {
		log.Fatalf("Lỗi khi chạy giao diện: %v", err)
	}
}
