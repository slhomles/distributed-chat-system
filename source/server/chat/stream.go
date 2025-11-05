package chat

import (
	"io"
	"log"

	"mid-project/source/common/models"
	"mid-project/source/server/presence"
	pb "mid-project/source/server/proto"
)

func (s *ChatServer) ChatStream(stream pb.ChatService_ChatStreamServer) error {
	var userID string

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			if userID != "" {
				presence.RemovePresence(userID)
			}
			log.Printf("Client %s disconnected (EOF)", userID)
			return nil
		}
		if err != nil {
			log.Printf("Error receiving from stream: %v", err)
			if userID != "" {
				presence.RemovePresence(userID)
			}
			return err
		}

		userID = req.UserId
		roomID := req.RoomId

		_ = presence.SavePresence(userID, "Server-1")

		msg := &models.Message{
			SenderID: userID,
			RoomID:   roomID,
			Content:  req.Content,
		}
		SaveMessage(msg)

		resp := &pb.ChatResponse{
			UserId:    userID,
			RoomId:    roomID,
			Content:   req.Content,
			Timestamp: msg.Timestamp.Unix(),
		}
		if err := stream.Send(resp); err != nil {
			log.Printf("❌ Lỗi gửi phản hồi: %v", err)
		}
	}
}
