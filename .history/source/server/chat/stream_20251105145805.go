package chat

import (
	"io"
	"log"
	"source/server/broker"

	pb "source/server/proto"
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

		s.mu.Lock()
		s.activeClients[currentUser] = stream
		s.mu.Unlock()

		// 👉 Gửi message lên NATS để các server khác nhận được
		go func(msg *pb.ChatRequest) {
			err := broker.PublishMessage(msg.RoomId, msg.UserId+": "+msg.Content)
			if err != nil {
				log.Printf("❌ Publish lỗi: %v", err)
			}
		}(req)

		// 👇 Dòng này giúp tránh lỗi “declared and not used”
		_ = currentRoom
	}
}

// SubscribeRoom đăng ký nhận tin nhắn trong 1 room qua broker (NATS)
func (s *ChatServer) SubscribeRoom(roomID string) {
	err := broker.SubscribeRoom(roomID, func(message string) {
		s.mu.RLock()
		defer s.mu.RUnlock()

		// Gửi message đến tất cả client trong room
		for _, stream := range s.activeClients {
			err := stream.Send(&pb.ChatResponse{
				UserId:    "system", // hoặc bạn có thể parse ra user trong message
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
