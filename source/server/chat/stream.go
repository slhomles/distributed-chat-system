package chat

import (
	// "io" // Xóa import này nếu bạn không dùng
	"log"
	"strings"
	"time"

	"github.com/google/uuid" // 👈 Cần import này
	"source/server/broker"
	"source/server/presence"
	pb "source/server/proto"
)

// ChatStream là RPC 2 chiều client ↔ server
func (s *ChatServer) ChatStream(stream pb.ChatService_ChatStreamServer) error {
	// 1. Tạo ID kết nối duy nhất
	connID := uuid.NewString()
	var currentUser string // Vẫn lưu UserID để quản lý presence

	log.Printf("[ChatServer] ✅ Client mới kết nối, connID: %s", connID)

	// 2. Đăng ký kết nối và dọn dẹp khi thoát
	s.mu.Lock()
	s.activeClients[connID] = ClientStream{Stream: stream, RoomID: ""} // Bắt đầu chưa ở phòng nào
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.activeClients, connID)
		s.mu.Unlock()
		if currentUser != "" {
			presence.DeletePresence(currentUser)
		}
		log.Printf("[ChatServer] ❌ Đã dọn dẹp kết nối %s", connID)
	}()

	// 3. Vòng lặp chính nhận tin nhắn
	for {
		req, err := stream.Recv()
		if err != nil {
			// (EOF, Canceled,...)
			return err // Defer sẽ tự động chạy để dọn dẹp
		}

		// 4. Cập nhật presence (nếu là lần đầu hoặc user thay đổi)
		if currentUser != req.UserId {
			currentUser = req.UserId
			presence.SetPresence(currentUser, s.ServerID)
			// TODO: Bạn nên chạy goroutine gia hạn presence ở đây
		}

		// 5. Kiểm tra logic đổi phòng
		clientState := s.activeClients[connID]
		if req.RoomId != clientState.RoomID {
			log.Printf("[ChatServer] Client %s (connID %s) đổi từ phòng [%s] sang [%s]",
				currentUser, connID, clientState.RoomID, req.RoomId)
			
			// Cập nhật phòng mới cho client
			clientState.RoomID = req.RoomId
			s.mu.Lock()
			s.activeClients[connID] = clientState
			s.mu.Unlock()

			// Đăng ký NATS cho phòng mới (nếu chưa)
			s.SubscribeRoom(req.RoomId) // Hàm này cần được làm "idempotent"

			// Gửi lịch sử chat cho phòng mới
			history, err := LoadHistory(req.RoomId, 20)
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
		}

		// 6. Lưu và phát tin nhắn
		// (Chạy goroutine để không block vòng lặp nhận)
		go func(msg *pb.ChatRequest) {
			if err := SaveMessage(msg.RoomId, msg.UserId, msg.Content); err != nil {
				log.Printf("[ChatServer] ❌ Lỗi lưu tin nhắn: %v", err)
				return
			}
			// Message format: "UserID: Content"
			fullMsg := msg.UserId + ": " + msg.Content
			if err := broker.PublishMessage(msg.RoomId, fullMsg); err != nil {
				log.Printf("[ChatServer] ❌ Publish lỗi: %v", err)
			}
		}(req)
	}
}

// SubscribeRoom đăng ký nhận tin nhắn trong 1 room qua NATS
func (s *ChatServer) SubscribeRoom(roomID string) {
	// Dùng Mutex để đảm bảo chúng ta chỉ subcribe 1 lần
	s.mu.Lock()
	if s.subscribedRooms[roomID] {
		s.mu.Unlock()
		return // Đã subcribe phòng này rồi
	}
	s.subscribedRooms[roomID] = true
	s.mu.Unlock()

	log.Printf("[NATS] ✅ Bắt đầu subscribe room: %s", roomID)

	err := broker.SubscribeRoom(roomID, func(message string) {
		s.mu.RLock()
		defer s.mu.RUnlock()

		// Parse message (Giả định format là "UserID: Content")
		parts := strings.SplitN(message, ": ", 2)
		var senderID, content string
		if len(parts) == 2 {
			senderID = parts[0]
			content = parts[1]
		} else {
			senderID = "System"
			content = message
		}

		// Gửi tin nhắn cho TẤT CẢ client đang ở trong phòng này
		for connID, client := range s.activeClients {
			if client.RoomID == roomID {
				// ❗️ SỬA LỖI Ở ĐÂY: Dùng client.Stream.Send
				err := client.Stream.Send(&pb.ChatResponse{
					UserId:    senderID,
					RoomId:    roomID,
					Content:   content,
					Timestamp: time.Now().Unix(),
				})
				if err != nil {
					log.Printf("[NATS] ❌ Lỗi gửi tới client %s (room %s): %v", connID, roomID, err)
				}
			}
		}
	})
	if err != nil {
		log.Printf("[NATS] ❌ Lỗi subscribe room %s: %v", roomID, err)
		s.mu.Lock()
		delete(s.subscribedRooms, roomID) // Thử lại lần sau
		s.mu.Unlock()
	}
}