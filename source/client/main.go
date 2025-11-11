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
	// --- 1️⃣ Load config từ client/.env (server đã ghi port thực tế vào đây) ---
	cfg := config.LoadConfig()
	fmt.Printf("✅ Config loaded: %+v\n", cfg)

	// --- 2️⃣ Nhập thông tin người dùng ---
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

	// --- 3️⃣ Tạo ChatClient & Kết nối gRPC ---
	chatClient := &chat.ChatClient{Config: cfg}
	if err := chatClient.Connect(); err != nil {
		log.Fatalf("❌ Cannot connect to gRPC server (%s): %v", cfg.GRPCServerAddr, err)
	}
	defer chatClient.Close()

	fmt.Printf("✅ Connected to gRPC server at %s\n", cfg.GRPCServerAddr)

	// --- 4️⃣ Bắt đầu stream ---
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := chatClient.StartStream(ctx)
	if err != nil {
		log.Fatalf("❌ Cannot start stream: %v", err)
	}

	// --- 5️⃣ Tạo TUI và liên kết ---
	tui := ui.NewChatUI()
	tui.SetStream(stream)
	tui.SetUsername(userID)
	tui.SetCurrentRoom(roomID)

	// Hiển thị thông tin user và phòng ngay khi mở giao diện
	tui.UserList.AddItem(fmt.Sprintf("Room: #%s", roomID), "", 0, nil)
	tui.UserList.AddItem(fmt.Sprintf("User: %s (You)", userID), "", 0, nil)

	// --- 6️⃣ Goroutine nhận tin nhắn từ server ---
	go chatClient.ReceiveMessages(stream, tui)

	// --- 7️⃣ Gửi tin nhắn hệ thống khi tham gia phòng ---
	err = stream.Send(&pb.ChatRequest{
		UserId:  userID,
		RoomId:  roomID,
		Content: fmt.Sprintf("%s đã tham gia phòng %s", userID, roomID),
	})
	if err != nil {
		log.Fatalf("❌ Lỗi gửi tin nhắn join: %v", err)
	}

	// --- 8️⃣ Chạy giao diện chính (vòng lặp TUI) ---
	if err := tui.Run(); err != nil {
		log.Fatalf("Lỗi khi chạy giao diện: %v", err)
	}
}
