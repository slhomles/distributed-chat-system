package chat

import (
	"fmt"
	"log"
	"net"
	"sync"

	pb "source/server/proto"

	"google.golang.org/grpc"
)

// ChatServer implements the gRPC ChatService interface
type ChatServer struct {
	pb.UnimplementedChatServiceServer
	ServerID      string                                     // 👈 Thêm dòng này
	activeClients map[string]pb.ChatService_ChatStreamServer // clientID -> stream
	mu            sync.RWMutex
}

// NewChatServer returns a new instance of ChatServer
func NewChatServer(serverID string) *ChatServer { // 👈 sửa để truyền vào serverID
	return &ChatServer{
		ServerID:      serverID,
		activeClients: make(map[string]pb.ChatService_ChatStreamServer),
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
