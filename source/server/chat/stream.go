package chat

import (
	// "io" // Xóa import này nếu bạn không dùng
	"log"
	"strings"
	"time"

	"github.com/google/uuid" 
	"source/server/broker"
	"source/server/presence"
	pb "source/server/proto"
)

// ChatStream là RPC 2 chiều client ↔ server
func (s *ChatServer) ChatStream(stream pb.ChatService_ChatStreamServer) error {
	// 1. Tạo ID kết nối duy nhất
	connID := uuid.NewString()
	var currentUser string // Vẫn lưu UserID
	var currentRoom string // 👈 THÊM VÀO: Biến theo dõi phòng hiện tại

	log.Printf("[ChatServer] ✅ Client mới kết nối, connID: %s", connID)

	// 2. Đăng ký kết nối
	s.mu.Lock()
	s.activeClients[connID] = ClientStream{Stream: stream, RoomID: ""} 
	s.mu.Unlock()

	// 3. Dọn dẹp khi thoát (Defer)
	defer func() {
		s.mu.Lock()
		delete(s.activeClients, connID)
		s.mu.Unlock()
		
		if currentUser != "" {
			presence.DeletePresence(currentUser)
			// ⬇️ THÊM 2 DÒNG SAU ⬇️
			presence.RemoveUserFromRoom(currentRoom, currentUser)
			s.broadcastUserListUpdate(currentRoom) // Thông báo cho người khác
		}
		log.Printf("[ChatServer] ❌ Đã dọn dẹp kết nối %s", connID)
	}()

	// 4. Vòng lặp chính nhận tin nhắn
	for {
		req, err := stream.Recv()
		if err != nil {
			return err // Defer sẽ tự động chạy
		}

		// 5. Cập nhật presence
		if currentUser != req.UserId {
			currentUser = req.UserId
			presence.SetPresence(currentUser, s.ServerID)
			// TODO: chạy goroutine gia hạn presence
		}

		// 6. Kiểm tra logic đổi phòng
		clientState := s.activeClients[connID]
		if req.RoomId != clientState.RoomID { // 👈 Phát hiện đổi phòng
			log.Printf("[ChatServer] Client %s đổi từ phòng [%s] sang [%s]",
				currentUser, clientState.RoomID, req.RoomId)
			
			// ⬇️ THÊM KHỐI LOGIC NÀY ⬇️
			// 1. Rời phòng cũ (nếu có)
			presence.RemoveUserFromRoom(clientState.RoomID, currentUser)
			s.broadcastUserListUpdate(clientState.RoomID) // Cập nhật phòng cũ
			
			// 2. Vào phòng mới
			presence.AddUserToRoom(req.RoomId, currentUser)
			s.broadcastUserListUpdate(req.RoomId) // Cập nhật phòng mới
			// ⬆️ KẾT THÚC THÊM ⬆️
			
			// Cập nhật trạng thái local
			currentRoom = req.RoomId // 👈 THÊM VÀO
			clientState.RoomID = req.RoomId
			s.mu.Lock()
			s.activeClients[connID] = clientState
			s.mu.Unlock()

			// Đăng ký NATS (giữ nguyên)
			s.SubscribeRoom(req.RoomId) 

			// Gửi lịch sử chat (giữ nguyên)
			history, err := LoadHistory(req.RoomId, 20)
			// ... (code gửi history giữ nguyên) ...
		}

		// 7. Lưu và phát tin nhắn (giữ nguyên)
		go func(msg *pb.ChatRequest) {
			// ... (code lưu và publish giữ nguyên) ...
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

// broadcastUserListUpdate gửi danh sách user mới cho mọi client trong phòng
func (s *ChatServer) broadcastUserListUpdate(roomID string) {
	if roomID == "" {
		return
	}
	
	users, err := presence.GetUsersInRoom(roomID)
	if err != nil {
		log.Printf("[Presence] Lỗi lấy danh sách user phòng %s: %v", roomID, err)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, client := range s.activeClients {
		if client.RoomID == roomID {
			// 1. Gửi lệnh "Xóa list cũ"
			client.Stream.Send(&pb.ChatResponse{
				UserId: "System:UserList:Clear",
				RoomId: roomID, // Gửi kèm RoomID để client biết
			})
			
			// 2. Gửi từng user để thêm vào list
			for _, user := range users {
				client.Stream.Send(&pb.ChatResponse{
					UserId:  "System:UserList:Add",
					RoomId:  roomID,
					Content: user, // Tên user
				})
			}
		}
	}
}