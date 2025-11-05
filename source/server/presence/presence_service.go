// microservice theo dõi user online
package presence

import (
	"context"
	"log"

	pb "mid-project/source/server/proto"
)

type PresenceServer struct {
	pb.UnimplementedPresenceServiceServer
}

// GetUserServer – trả về server hiện tại mà user đang kết nối
func (s *PresenceServer) GetUserServer(ctx context.Context, req *pb.PresenceRequest) (*pb.PresenceResponse, error) {
	serverID, err := GetPresence(req.UserId)
	if err != nil {
		log.Printf("User %s not found in presence store", req.UserId)
		return &pb.PresenceResponse{Found: false}, nil
	}
	return &pb.PresenceResponse{Found: true, ServerId: serverID}, nil
}
