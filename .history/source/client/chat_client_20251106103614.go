package client

import (
	"context"
	"log"

	"source/client/config"
	pb "source/client/proto" // import stub Go generated từ chat.proto

	"google.golang.org/grpc"
)

// ChatClient giữ thông tin kết nối và stub gRPC
type ChatClient struct {
	Conn    *grpc.ClientConn
	Service pb.ChatServiceClient
	Config  *config.Config
}

// Connect kết nối tới gRPC server
func (c *ChatClient) Connect() error {
	conn, err := grpc.Dial(c.Config.GRPCServerAddr, grpc.WithInsecure())
	if err != nil {
		return err
	}
	c.Conn = conn
	c.Service = pb.NewChatServiceClient(conn)
	log.Printf("[✅] Connected to gRPC server at %s", c.Config.GRPCServerAddr)
	return nil
}

// StartStream mở ChatStream (bidirectional stream)
func (c *ChatClient) StartStream(ctx context.Context) (pb.ChatService_ChatStreamClient, error) {
	stream, err := c.Service.ChatStream(ctx)
	if err != nil {
		return nil, err
	}
	log.Printf("[✅] Chat stream started")
	return stream, nil
}

// Close kết thúc kết nối gRPC
func (c *ChatClient) Close() {
	if c.Conn != nil {
		c.Conn.Close()
	}
}
