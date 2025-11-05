package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	pb "source/server/proto" // 👈 theo đúng option go_package trong proto

	"google.golang.org/grpc"
)

func main() {
	// --- Kết nối tới server gRPC ---
	conn, err := grpc.Dial("localhost:50052", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("❌ Không thể kết nối tới server: %v", err)
	}
	defer conn.Close()

	client := pb.NewChatServiceClient(conn)

	// --- Tạo stream 2 chiều ---
	stream, err := client.ChatStream(context.Background())
	if err != nil {
		log.Fatalf("❌ Không thể mở stream: %v", err)
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Nhập user ID: ")
	userID, _ := reader.ReadString('\n')
	userID = strings.TrimSpace(userID)

	fmt.Print("Nhập room ID: ")
	roomID, _ := reader.ReadString('\n')
	roomID = strings.TrimSpace(roomID)

	// --- Gửi tin nhắn đầu tiên (join room) ---
	err = stream.Send(&pb.ChatRequest{
		UserId:  userID,
		RoomId:  roomID,
		Content: fmt.Sprintf("%s đã tham gia phòng %s", userID, roomID),
	})
	if err != nil {
		log.Fatalf("❌ Lỗi gửi message đầu tiên: %v", err)
	}

	// --- Goroutine nhận tin nhắn từ server ---
	go func() {
		for {
			in, err := stream.Recv()
			if err != nil {
				log.Printf("💤 Mất kết nối hoặc stream đóng: %v", err)
				break
			}
			ts := time.Unix(in.Timestamp, 0).Format("15:04:05")
			fmt.Printf("[%s][%s] %s: %s\n", ts, in.RoomId, in.UserId, in.Content)
		}
	}()

	// --- Vòng lặp gửi tin nhắn ---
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
