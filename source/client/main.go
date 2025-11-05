package client

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	pb "mid-project/source/server/proto"

	"google.golang.org/grpc"
)

func main() {
	// 1️⃣ Kết nối đến server gRPC (đang chạy ở port 50051)
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("❌ Không thể kết nối tới server: %v", err)
	}
	defer conn.Close()

	client := pb.NewChatServiceClient(conn)

	// 2️⃣ Tạo stream 2 chiều
	stream, err := client.ChatStream(context.Background())
	if err != nil {
		log.Fatalf("❌ Lỗi khi tạo ChatStream: %v", err)
	}

	// 3️⃣ Nhập thông tin user
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Nhập user_id: ")
	userID, _ := reader.ReadString('\n')
	userID = strings.TrimSpace(userID)

	fmt.Print("Nhập room_id: ")
	roomID, _ := reader.ReadString('\n')
	roomID = strings.TrimSpace(roomID)

	fmt.Println("✅ Đã vào phòng chat! Gõ tin nhắn và nhấn Enter để gửi.")
	fmt.Println("---------------------------------------------------------")

	// 4️⃣ Goroutine nhận tin nhắn từ server
	go func() {
		for {
			resp, err := stream.Recv()
			if err == io.EOF {
				return
			}
			if err != nil {
				log.Fatalf("❌ Lỗi nhận tin nhắn: %v", err)
			}
			fmt.Printf("[%s][%s]: %s\n", resp.RoomId, resp.UserId, resp.Content)
		}
	}()

	// 5️⃣ Gửi tin nhắn
	for {
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)
		if text == "exit" {
			fmt.Println("👋 Thoát khỏi phòng chat.")
			break
		}
		req := &pb.ChatRequest{
			UserId:  userID,
			RoomId:  roomID,
			Content: text,
		}
		if err := stream.Send(req); err != nil {
			log.Fatalf("❌ Lỗi gửi tin nhắn: %v", err)
		}
	}

	stream.CloseSend()
}
