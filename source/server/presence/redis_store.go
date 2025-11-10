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
	_, err := rdb.Expire(ctx, key, 10*time.Second).Result()
	if err != nil {
		// nếu lỗi (ví dụ key không tồn tại) ta log nhưng không fatal
		log.Printf("⚠️ RefreshPresence lỗi cho %s: %v", id, err)
	}
}

// 🔍 Kiểm tra presence theo ID
func GetPresence(id string) string {
	key := fmt.Sprintf("presence:%s", id)
	val, err := rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		// không online
		return ""
	} else if err != nil {
		log.Printf("❌ Lỗi khi đọc Redis: %v", err)
		return ""
	}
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

// ❌ Xóa presence khi user rời phòng hoặc disconnect
func DeletePresence(id string) {
	key := fmt.Sprintf("presence:%s", id)
	err := rdb.Del(ctx, key).Err()
	if err != nil {
		log.Printf("❌ Lỗi xóa presence %s: %v", id, err)
	} else {
		log.Printf("🗑️ Đã xóa presence '%s' khỏi Redis", id)
	}
}


//
// ========== ⬇️ CÁC HÀM MỚI QUẢN LÝ PHÒNG ⬇️ ==========
//

// AddUserToRoom thêm một user vào một Set của phòng
func AddUserToRoom(roomID, userID string) {
	if roomID == "" || userID == "" {
		return
	}
	key := fmt.Sprintf("room:%s", roomID)
	// SAdd sẽ tự động xử lý việc trùng lặp
	rdb.SAdd(ctx, key, userID)
	// (Bạn có thể thêm TTL cho key của phòng nếu muốn)
}

// RemoveUserFromRoom xóa một user khỏi Set của phòng
func RemoveUserFromRoom(roomID, userID string) {
	if roomID == "" || userID == "" {
		return
	}
	key := fmt.Sprintf("room:%s", roomID)
	rdb.SRem(ctx, key, userID)
}

// GetUsersInRoom lấy danh sách tất cả user trong Set của phòng
func GetUsersInRoom(roomID string) ([]string, error) {
	if roomID == "" {
		return []string{}, nil
	}
	key := fmt.Sprintf("room:%s", roomID)
	// SMembers trả về tất cả thành viên của Set
	return rdb.SMembers(ctx, key).Result()
}
// 
// ========== ⬆️ KẾT THÚC CÁC HÀM MỚI ⬆️ ==========
//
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
