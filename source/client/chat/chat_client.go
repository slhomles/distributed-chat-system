package chat

import (
	// "bufio"
	"context"
	"fmt"
	"log"
	// "os"
	// "strings"
	// "time"

	"source/client/ui"
	"source/client/config"
	pb "source/server/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// ChatClient struct
type ChatClient struct {
	Conn    *grpc.ClientConn
	Service pb.ChatServiceClient
	Config  *config.Config
}

// Connect kết nối gRPC
func (c *ChatClient) Connect() error {
	conn, err := grpc.Dial(
		c.Config.GRPCServerAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return err
	}
	c.Conn = conn
	c.Service = pb.NewChatServiceClient(conn)
	log.Printf("[✅] Connected to gRPC server at %s", c.Config.GRPCServerAddr)
	return nil
}

// StartStream mở bidirectional stream
func (c *ChatClient) StartStream(ctx context.Context) (pb.ChatService_ChatStreamClient, error) {
	stream, err := c.Service.ChatStream(ctx)
	if err != nil {
		return nil, err
	}
	log.Printf("[✅] Chat stream started")
	return stream, nil
}

// Close connection
func (c *ChatClient) Close() {
	if c.Conn != nil {
		c.Conn.Close()
		log.Println("[✅] Connection closed")
	}
}

// ReceiveMessages chạy vòng lặp nhận tin từ stream và cập nhật TUI
func (c *ChatClient) ReceiveMessages(stream pb.ChatService_ChatStreamClient, tui *ui.ChatUI) {
	for {
		in, err := stream.Recv()
		if err != nil {
			log.Printf("💤 Stream closed or error: %v", err)
			tui.App.QueueUpdateDraw(func() {
				tui.AddMessage("System", fmt.Sprintf("Mất kết nối: %v", err))
			})
			break
		}

		// ❗️ QUAN TRỌNG: Phải dùng QueueUpdateDraw
		tui.App.QueueUpdateDraw(func() {
			
			// ⬇️ THAY THẾ LOGIC CŨ BẰNG switch NÀY ⬇️
			switch in.UserId {
			case "System:UserList:Clear":
				// Server yêu cầu xóa danh sách user
				tui.UserList.Clear()
				// Thêm lại tiêu đề phòng
				tui.UserList.AddItem(fmt.Sprintf("Room: #%s", in.RoomId), "", 0, nil)

			case "System:UserList:Add":
				// Server yêu cầu thêm 1 user vào danh sách
				tui.UserList.AddItem(fmt.Sprintf("User: %s", in.Content), "", 0, nil)

			case "System":
				// Tin nhắn hệ thống thông thường
				tui.AddMessage(in.UserId, in.Content)
				
			default:
				// Tin nhắn chat thông thường
				tui.AddMessage(in.UserId, in.Content)
			}
			// ⬆️ KẾT THÚC THAY ĐỔI ⬆️
		})
	}
}

// Run thực thi chat client
// func (c *ChatClient) Run(userID, roomID string) error {
// 	ctx, cancel := context.WithCancel(context.Background())
// 	defer cancel()

// 	stream, err := c.StartStream(ctx)
// 	if err != nil {
// 		return err
// 	}

// 	// --- Goroutine nhận tin nhắn ---
// 	go func() {
// 		for {
// 			in, err := stream.Recv()
// 			if err != nil {
// 				log.Printf("💤 Stream closed or error: %v", err)
// 				break
// 			}
// 			ts := time.Unix(in.Timestamp, 0).Format("15:04:05")

// 			// Xóa dòng input tạm, in tin nhắn, in lại prompt
// 			fmt.Printf("\r\033[K") // quay về đầu dòng + xóa dòng
// 			fmt.Printf("[%s][%s] %s: %s\n", ts, in.RoomId, in.UserId, in.Content)
// 			fmt.Print("Bạn: ")
// 		}
// 	}()

// 	// --- Vòng lặp gửi tin nhắn ---
// 	reader := bufio.NewReader(os.Stdin)

// 	// Gửi message đầu tiên join room
// 	err = stream.Send(&pb.ChatRequest{
// 		UserId:  userID,
// 		RoomId:  roomID,
// 		Content: fmt.Sprintf("%s đã tham gia phòng %s", userID, roomID),
// 	})
// 	if err != nil {
// 		return err
// 	}

// 	for {
// 		fmt.Print("Bạn: ")
// 		text, _ := reader.ReadString('\n')
// 		text = strings.TrimSpace(text)

// 		if text == "/quit" {
// 			fmt.Println("\n🚪 Thoát chat...")
// 			stream.CloseSend()
// 			break
// 		}

// 		err := stream.Send(&pb.ChatRequest{
// 			UserId:  userID,
// 			RoomId:  roomID,
// 			Content: text,
// 		})
// 		if err != nil {
// 			log.Printf("❌ Lỗi gửi tin nhắn: %v", err)
// 			break
// 		}
// 	}

// 	return nil
// }
