package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"google.golang.org/grpc"

	"source/client/config" // 👈 thêm phần config loader
	pb "source/server/proto"
)

func main() {
	// --- Bước 1: Load cấu hình từ file .env ---
	cfg := config.LoadConfig()

	// --- Bước 2: Kết nối tới server gRPC ---
	conn, err := grpc.Dial(cfg.GRPCServerAddr, grpc.WithInsecure())
	if err != nil {
		log.Fatalf("❌ Không thể kết nối tới server (%s): %v", cfg.GRPCServerAddr, err)
	}
	defer conn.Close()

	client := pb.NewChatServiceClient(conn)

	// --- Bước 3: Tạo stream 2 chiều ---
	stream, err := client.ChatStream(context.Background())
	if err != nil {
		log.Fatalf("❌ Không thể mở stream: %v", err)
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Nhập user ID: ")
	userID, _ := reader.ReadString('\n')
	userID = strings.TrimSpace(userID)

	// Dùng room mặc định trong .env nếu không nhập
	fmt.Printf("Nhập room ID (Enter để dùng mặc định: %s): ", cfg.DefaultRoomID)
	roomID, _ := reader.ReadString('\n')
	roomID = strings.TrimSpace(roomID)
	if roomID == "" {
		roomID = cfg.DefaultRoomID
	}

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
