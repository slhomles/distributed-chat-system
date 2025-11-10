package chat

import (
	// "bufio"
	"context"
	"fmt"
	"log"
	"strings"

	// "os"
	// "strings"
	// "time"

	"source/client/config"
	"source/client/ui"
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

func parseJoinLeaveMessage(content string) (action string, username string) {
	// Kiểm tra tin nhắn "join" từ main.go
	if strings.Contains(content, " đã tham gia phòng ") {
		parts := strings.Split(content, " đã tham gia phòng ")
		return "join", parts[0]
	}

	// Kiểm tra tin nhắn "join" từ command.go
	if strings.Contains(content, " has joined #") {
		parts := strings.Split(content, " has joined #")
		return "join", parts[0]
	}

	// Kiểm tra tin nhắn "leave" chúng ta vừa thêm ở command.go
	if strings.Contains(content, " has left #") {
		parts := strings.Split(content, " has left #")
		return "leave", parts[0]
	}

	return "", ""
}

// ReceiveMessages chạy vòng lặp nhận tin từ stream và cập nhật TUI
func (c *ChatClient) ReceiveMessages(stream pb.ChatService_ChatStreamClient, tui *ui.ChatUI) {
	for {
		in, err := stream.Recv()
		if err != nil {
			// ... (code xử lý lỗi giữ nguyên)
			log.Printf("💤 Stream closed or error: %v", err)
			tui.App.QueueUpdateDraw(func() {
				tui.AddMessage("System", fmt.Sprintf("Mất kết nối: %v", err))
			})
			break
		}

		// ❗️ QUAN TRỌNG: Phải dùng QueueUpdateDraw
		tui.App.QueueUpdateDraw(func() {

			// ⬇️ === THAY THẾ TOÀN BỘ LOGIC SWITCH CŨ CỦA BẠN === ⬇️

			// 1. Luôn in tin nhắn ra chat view (bất kể là gì)
			// (Hàm này đã có sẵn logic tô màu)
			tui.AddMessage(in.UserId, in.Content)

			// 2. Phân tích nội dung để tìm "join" hoặc "leave"
			action, username := parseJoinLeaveMessage(in.Content)

			// 3. Nếu tìm thấy, gọi hàm cập nhật UserList
			// (Các hàm này nằm trong notify.go)
			switch action {
			case "join":
				tui.NotifyUserJoin(username)
			case "leave":
				tui.NotifyUserLeave(username)
			}

			// 4. (Tùy chọn) Vẫn giữ lại logic "System:" cũ của bạn
			// nếu server của bạn cũng hỗ trợ nó,
			// nhưng nó không liên quan đến lỗi join/leave này.
			if in.UserId == "System:UserList:Clear" { //
				tui.UserList.Clear()
				tui.UserList.AddItem(fmt.Sprintf("Room: #%s", in.RoomId), "", 0, nil)
			} else if in.UserId == "System:UserList:Add" { //
				tui.UserList.AddItem(fmt.Sprintf("User: %s", in.Content), "", 0, nil)
			}
			// ⬆️ === KẾT THÚC THAY ĐỔI === ⬆️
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
