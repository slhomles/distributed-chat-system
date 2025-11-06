package chat

import (
	"io"
	"log"
	"time"

	"source/server/broker"
	"source/server/presence"
	pb "source/server/proto"
)

// ChatStream là RPC 2 chiều client ↔ server
func (s *ChatServer) ChatStream(stream pb.ChatService_ChatStreamServer) error {
	var currentUser string
	var currentRoom string

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			// ✅ Người dùng thoát → xóa presence
			if currentUser != "" {
				presence.DeletePresence(currentUser)
				log.Printf("[ChatServer] ❌ %s đã ngắt kết nối, xóa presence.", currentUser)
			}
			return nil
		}
		if err != nil {
			log.Printf("[ChatServer] ⚠️ Lỗi stream: %v", err)
			if currentUser != "" {
				presence.DeletePresence(currentUser)
			}
			return err
		}

		currentUser = req.UserId
		currentRoom = req.RoomId

		// 🔹 Lưu user presence vào Redis
		presence.SetPresence(currentUser, s.ServerID)

		// ✅ Goroutine tự gia hạn presence
		go func(user string) {
			for {
				time.Sleep(5 * time.Second)
				presence.RefreshPresence(user)
			}
		}(currentUser)

		// ✅ Lưu stream client đang hoạt động
		s.mu.Lock()
		s.activeClients[currentUser] = stream
		s.mu.Unlock()

		// ✅ Gửi lịch sử chat (nếu có)
		history, err := LoadHistory(currentRoom, 20)
		if err == nil {
			for _, msg := range history {
				stream.Send(&pb.ChatResponse{
					UserId:    msg.SenderID,
					RoomId:    msg.RoomID,
					Content:   msg.Content,
					Timestamp: msg.Timestamp,
				})
			}
		}

		// ✅ Lưu message & phát qua NATS
		go func(msg *pb.ChatRequest) {
			if err := SaveMessage(msg.RoomId, msg.UserId, msg.Content); err != nil {
				log.Printf("[ChatServer] ❌ Lỗi lưu tin nhắn: %v", err)
				return
			}
			if err := broker.PublishMessage(msg.RoomId, msg.UserId+": "+msg.Content); err != nil {
				log.Printf("[ChatServer] ❌ Publish lỗi: %v", err)
			}
		}(req)
	}
}

// SubscribeRoom đăng ký nhận tin nhắn trong 1 room qua NATS
func (s *ChatServer) SubscribeRoom(roomID string) {
	err := broker.SubscribeRoom(roomID, func(message string) {
		s.mu.RLock()
		defer s.mu.RUnlock()

		for _, stream := range s.activeClients {
			err := stream.Send(&pb.ChatResponse{
				UserId:    "system",
				RoomId:    roomID,
				Content:   message,
				Timestamp: time.Now().Unix(),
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
