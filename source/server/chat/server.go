package chat

import (
	"fmt"
	"log"
	"net"
	"sync"

	pb "source/server/proto"

	"google.golang.org/grpc"
)

// ClientStream giữ thông tin về stream và phòng hiện tại của client
type ClientStream struct {
	Stream pb.ChatService_ChatStreamServer
	RoomID string
}

// ChatServer implements the gRPC ChatService interface
type ChatServer struct {
	pb.UnimplementedChatServiceServer
	ServerID string // Giữ nguyên

	// Thay vì "map[string]pb.ChatService_ChatStreamServer"
	activeClients map[string]ClientStream

	subscribedRooms map[string]bool // Để theo dõi các phòng NATS đã subcribe

	mu sync.RWMutex
}

// NewChatServer returns a new instance of ChatServer
func NewChatServer(serverID string) *ChatServer { 
	return &ChatServer{
		ServerID: serverID,

		// Khởi tạo map với type ClientStream mới
		activeClients: make(map[string]ClientStream),

		// Khởi tạo map cho subscribedRooms
		subscribedRooms: make(map[string]bool),
	}
}

// Start initializes and runs the gRPC Chat Server
func (s *ChatServer) Start(port int) error {
	address := fmt.Sprintf(":%d", port)
	lis, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %v", port, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterChatServiceServer(grpcServer, s)

	log.Printf("[ChatServer] gRPC started on %s", address)
	return grpcServer.Serve(lis)
}