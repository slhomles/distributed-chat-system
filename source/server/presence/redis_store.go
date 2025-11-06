package presence

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	pb "source/server/proto" // presence.proto sau khi generate

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

var (
	rdb *redis.Client
	ctx = context.Background()
)

// ✅ Khởi tạo kết nối Redis
func InitRedis() {
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("❌ Kết nối Redis thất bại: %v", err)
	}
	log.Println("✅ [Redis] Kết nối thành công")
}

// 💾 Lưu presence user hoặc server với TTL = 10s
func SetPresence(id, serverID string) {
	key := fmt.Sprintf("presence:%s", id)
	err := rdb.Set(ctx, key, serverID, 10*time.Second).Err()
	if err != nil {
		log.Printf("❌ Lỗi lưu presence cho %s: %v", id, err)
	} else {
		log.Printf("💾 Presence '%s' lưu tại server '%s'", id, serverID)
	}
}

// 🔁 Làm mới TTL để giữ online
func RefreshPresence(id string) {
	key := fmt.Sprintf("presence:%s", id)
	rdb.Expire(ctx, key, 10*time.Second)
}

// 🔍 Kiểm tra presence theo ID
func GetPresence(id string) string {
	key := fmt.Sprintf("presence:%s", id)
	val, err := rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		log.Printf("⚠️ '%s' hiện không online.", id)
		return ""
	} else if err != nil {
		log.Printf("❌ Lỗi khi đọc Redis: %v", err)
		return ""
	}
	log.Printf("👀 '%s' đang hoạt động tại server '%s'", id, val)
	return val
}

// 📋 Liệt kê tất cả user/server đang online
func ListOnlineUsers() []string {
	keys, err := rdb.Keys(ctx, "presence:*").Result()
	if err != nil {
		log.Printf("❌ Lỗi lấy danh sách presence: %v", err)
		return nil
	}

	users := []string{}
	for _, key := range keys {
		val, _ := rdb.Get(ctx, key).Result()
		users = append(users, fmt.Sprintf("%s → %s", key, val))
	}
	return users
}

//
// ========== PHẦN gRPC SERVICE ==========
//

// PresenceServiceServer triển khai từ proto
type PresenceServiceServer struct {
	pb.UnimplementedPresenceServiceServer
}

// ✅ Khởi chạy gRPC Presence Service
func StartPresenceService(address string) error {
	lis, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("❌ Lỗi lắng nghe tại %s: %v", address, err)
	}

	s := grpc.NewServer()
	pb.RegisterPresenceServiceServer(s, &PresenceServiceServer{})

	log.Printf("✅ [PresenceService] Đang chạy tại %s", address)
	return s.Serve(lis)
}

// 📡 Hàm GetUserPresence — dùng để query user/server đang ở đâu
func (s *PresenceServiceServer) GetUserPresence(ctx context.Context, req *pb.PresenceRequest) (*pb.PresenceResponse, error) {
	serverID := GetPresence(req.UserId)
	if serverID == "" {
		return &pb.PresenceResponse{Online: false}, nil
	}
	return &pb.PresenceResponse{ServerId: serverID, Online: true}, nil
}
