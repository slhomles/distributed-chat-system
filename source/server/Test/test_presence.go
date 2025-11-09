package main

import (
	"context"
	"log"
	pb "source/server/proto"
	"time"

	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial("localhost:50053", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("❌ Kết nối gRPC thất bại: %v", err)
	}
	defer conn.Close()

	client := pb.NewPresenceServiceClient(conn)

	for {
		resp, err := client.GetUserPresence(context.Background(), &pb.PresenceRequest{UserId: "serverB"})
		if err != nil {
			log.Printf("❌ Lỗi gọi GetUserPresence: %v", err)
		} else {
			log.Printf("📡 Online: %v, Server: %s", resp.Online, resp.ServerId)
		}
		time.Sleep(5 * time.Second)
	}
}
