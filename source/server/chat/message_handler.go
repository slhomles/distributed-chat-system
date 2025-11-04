package chat

import (
    "context"
    "log"
    "time"
    pb "source/server/proto"
)

func (s *ChatServer) BroadcastMessage(ctx context.Context, msg *pb.ChatRequest, senderID string) {
    s.mu.RLock()
    defer s.mu.RUnlock()

    for clientID, stream := range s.activeClients {
        if clientID == senderID {
            continue // không gửi lại cho chính người gửi
        }

        // Tạo ChatResponse từ ChatRequest
        resp := &pb.ChatResponse{
            UserId:    msg.UserId,
            RoomId:    msg.RoomId,
            Content:   msg.Content,
            Timestamp: time.Now().Unix(),
        }

        if err := stream.Send(resp); err != nil {
            log.Printf("⚠️  Send error to %s: %v", clientID, err)
        }
    }
}
