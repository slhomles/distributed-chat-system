package chat

import (
	"context"
	"log"
	pb "source/server/proto"
	"time"
)

func (s *ChatServer) BroadcastMessage(ctx context.Context, msg *pb.ChatRequest, senderConnID string) { // 👈 (Tôi đổi tên "senderID" thành "senderConnID" cho rõ)
	s.mu.RLock()
	defer s.mu.RUnlock()

	resp := &pb.ChatResponse{
		UserId:    msg.UserId,
		RoomId:    msg.RoomId,
		Content:   msg.Content,
		Timestamp: time.Now().Unix(),
	}

	for connID, client := range s.activeClients { // 👈 Đổi "stream" thành "client"
		
		// Bỏ qua chính người gửi
		if connID == senderConnID {
			continue
		}

		// ❗️ THAY ĐỔI QUAN TRỌNG: Chỉ gửi cho client ở CÙNG PHÒNG
		if client.RoomID == msg.RoomId {
			// ❗️ THAY ĐỔI QUAN TRỌNG: Gọi .Stream.Send()
			if err := client.Stream.Send(resp); err != nil {
				log.Printf("⚠️ Gửi lỗi tới client %s: %v", connID, err)
			}
		}
	}
}