package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"source/client/config"
	pb "source/server/proto"
)

func main() {
	cfg := config.LoadConfig()

	chatClient := &ChatClient{Config: cfg} // ✅ ChatClient đã biết trong cùng package

	if err := chatClient.Connect(); err != nil {
		log.Fatalf("❌ Cannot connect: %v", err)
	}
	defer chatClient.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := chatClient.StartStream(ctx)
	if err != nil {
		log.Fatalf("❌ Cannot start chat stream: %v", err)
	}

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

	// Gửi join message
	err = stream.Send(&pb.ChatRequest{
		UserId:  userID,
		RoomId:  roomID,
		Content: fmt.Sprintf("%s đã tham gia phòng %s", userID, roomID),
	})
	if err != nil {
		log.Fatalf("❌ Lỗi gửi message đầu tiên: %v", err)
	}

	// Goroutine nhận tin nhắn
	go func() {
		for {
			in, err := stream.Recv()
			if err != nil {
				log.Printf("💤 Stream closed or error: %v", err)
				break
			}
			ts := time.Unix(in.Timestamp, 0).Format("15:04:05")
			fmt.Printf("[%s][%s] %s: %s\n", ts, in.RoomId, in.UserId, in.Content)
		}
	}()

	// Vòng lặp gửi tin nhắn
	for {
		fmt.Print("Bạn: ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)

		if text == "/quit" {
			fmt.Println("🚪 Thoát chat...")
			stream.CloseSend()
			break
		}

		err := stream.Send(&pb.ChatRequest{
			UserId:  userID,
			RoomId:  roomID,
			Content: text,
		})
		if err != nil {
			log.Printf("❌ Lỗi gửi tin nhắn: %v", err)
			break
		}
	}
}
