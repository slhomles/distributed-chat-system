package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"source/client/chat"
	"source/client/config"
	"source/client/ui"
	pb "source/server/proto"
)

func main() {
	// --- 1️⃣ Load config ---
	cfg := config.LoadConfig()

	// --- 2️⃣ Đọc port động từ shared/current_port.txt ---
	if data, err := os.ReadFile("shared/current_port.txt"); err == nil {
		port := strings.TrimSpace(string(data))
		if port != "" {
			cfg.GRPCServerAddr = fmt.Sprintf("localhost:%s", port)
			fmt.Println("🔁 Đã đọc port động từ shared/current_port.txt:", cfg.GRPCServerAddr)
		}
	} else {
		fmt.Println("⚠️ Không đọc được shared/current_port.txt, dùng port mặc định từ .env")
	}

	// --- 3️⃣ Nhập user info ---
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

	// --- 4️⃣ Tạo ChatClient & Kết nối gRPC ---
	chatClient := &chat.ChatClient{Config: cfg}
	if err := chatClient.Connect(); err != nil {
		log.Fatalf("❌ Cannot connect: %v", err)
	}
	defer chatClient.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := chatClient.StartStream(ctx)
	if err != nil {
		log.Fatalf("❌ Cannot start stream: %v", err)
	}

	tui := ui.NewChatUI()
	tui.SetStream(stream)
	tui.SetUsername(userID)
	tui.SetCurrentRoom(roomID)

	go chatClient.ReceiveMessages(stream, tui)

	err = stream.Send(&pb.ChatRequest{
		UserId:  userID,
		RoomId:  roomID,
		Content: fmt.Sprintf("%s đã tham gia phòng %s", userID, roomID),
	})
	if err != nil {
		log.Fatalf("❌ Lỗi gửi tin nhắn join: %v", err)
	}

	if err := tui.Run(); err != nil {
		log.Fatalf("Lỗi khi chạy giao diện: %v", err)
	}
}
