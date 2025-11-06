package chat

import (
	"io"
	"log"
	"source/server/broker"
	"source/server/presence"
	pb "source/server/proto"
	"time"
)

// ChatStream là RPC 2 chiều client ↔ server
func (s *ChatServer) ChatStream(stream pb.ChatService_ChatStreamServer) error {
	var currentUser string
	var currentRoom string

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			log.Printf("[ChatServer] ⚠️ Lỗi stream: %v", err)
			return err
		}

		currentUser = req.UserId
		currentRoom = req.RoomId

		// 🔹 Lưu user presence vào Redis
		presence.SetPresence(currentUser, "serverB")
		go func(user string) {
			for {
				time.Sleep(5 * time.Second)
				presence.RefreshPresence(user)
			}
		}(req.UserId)
		// ✅ Lưu stream client đang hoạt động
		s.mu.Lock()
		s.activeClients[currentUser] = stream
		s.mu.Unlock()

		// ✅ Nếu là lần đầu user join room → gửi lịch sử
		history, err := LoadHistory(currentRoom, 20) // tải 20 tin gần nhất
		if err == nil && len(history) > 0 {
			for _, msg := range history {
				err := stream.Send(&pb.ChatResponse{
					UserId:    msg.SenderID,
					RoomId:    msg.RoomID,
					Content:   msg.Content,
					Timestamp: msg.Timestamp,
				})
				if err != nil {
					log.Printf("[ChatServer] ⚠️ Lỗi gửi lịch sử tới client: %v", err)
				}
			}
		}

		// ✅ Xử lý tin nhắn gửi đi
		go func(msg *pb.ChatRequest) {
			// 1️⃣ Lưu message vào DB
			if err := SaveMessage(msg.RoomId, msg.UserId, msg.Content); err != nil {
				log.Printf("[ChatServer] ❌ Lỗi lưu tin nhắn: %v", err)
				return
			}

			// 2️⃣ Gửi lên NATS để các server khác nhận được
			if err := broker.PublishMessage(msg.RoomId, msg.UserId+": "+msg.Content); err != nil {
				log.Printf("[ChatServer] ❌ Publish lỗi: %v", err)
			}
		}(req)
	}
}

// SubscribeRoom đăng ký nhận tin nhắn trong 1 room qua broker (NATS)
func (s *ChatServer) SubscribeRoom(roomID string) {
	err := broker.SubscribeRoom(roomID, func(message string) {
		s.mu.RLock()
		defer s.mu.RUnlock()

		// ✅ Gửi message đến tất cả client đang hoạt động
		for _, stream := range s.activeClients {
			err := stream.Send(&pb.ChatResponse{
				UserId:    "system", // hoặc có thể parse user từ message
				RoomId:    roomID,
				Content:   message,
				Timestamp: 0,
			})
			if err != nil {
				log.Printf("[NATS] ❌ Lỗi gửi tới client: %v", err)
			}
		}
	})
	if err != nil {
		log.Printf("[NATS] ❌ Lỗi subscribe room %s: %v", roomID, err)
	} else {
		log.Printf("[NATS] ✅ Subscribed room: %s", roomID)
	}
}
