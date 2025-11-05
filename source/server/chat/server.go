package chat

import (
	"fmt"
	"log"
	"net"
	"sync"

	pb "mid-project/source/server/proto"

	"google.golang.org/grpc"
)

type ChatServer struct {
	pb.UnimplementedChatServiceServer
	activeClients map[string]pb.ChatService_ChatStreamServer
	mu            sync.RWMutex
}

func NewChatServer() *ChatServer {
	return &ChatServer{
		activeClients: make(map[string]pb.ChatService_ChatStreamServer),
	}
}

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
