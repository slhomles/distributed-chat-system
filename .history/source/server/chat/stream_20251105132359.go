package chat

import (
    "io"
    "log"
    "context"
    pb "source/server/proto" // import proto generated file
)

func (s *ChatServer) ChatStream(stream pb.ChatService_ChatStreamServer) error {
    // Nhận yêu cầu kết nối đầu tiên để lấy thông tin user
    req, err := stream.Recv()
    if err != nil {
        return err
    }
    clientID := req.GetUserId()

    // Lưu client vào map
    s.mu.Lock()
    s.activeClients[clientID] = stream
    s.mu.Unlock()
    log.Printf("✅ Client %s connected", clientID)

    // Lắng nghe tin nhắn đến từ client
    for {
        msg, err := stream.Recv()
        if err == io.EOF {
            break // client đóng stream
        }
        if err != nil {
            log.Printf("❌ Stream error for %s: %v", clientID, err)
            break
        }

        // (sau commit sau: broadcast msg)
        log.Printf("📩 Received from %s: %s", clientID, msg.Content)

        // 👉 Gọi broadcast nội bộ (đã được định nghĩa trong message_handler.go)
        go s.BroadcastMessage(context.Background(), msg, clientID)
    }

    // Cleanup khi disconnect
    s.mu.Lock()
    delete(s.activeClients, clientID)
    s.mu.Unlock()
    log.Printf("👋 Client %s disconnected", clientID)
    return nil
}

