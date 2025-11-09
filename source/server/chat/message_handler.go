package chat

import (
	"context"
	"log"
	pb "source/server/proto"
	"time"
)

func (s *ChatServer) BroadcastMessage(ctx context.Context, msg *pb.ChatRequest, senderID string) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for clientID, stream := range s.activeClients {
		if clientID == senderID {
			continue
		}

		resp := &pb.ChatResponse{
			UserId:    msg.UserId,
			RoomId:    msg.RoomId,
			Content:   msg.Content,
			Timestamp: time.Now().Unix(),
		}

		if err := stream.Send(resp); err != nil {
			log.Printf("⚠️ Gửi lỗi tới client %s: %v", clientID, err)
		}
	}
}
