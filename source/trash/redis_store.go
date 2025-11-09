package presence

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	rdb *redis.Client
	ctx = context.Background()
)

func InitRedis() {
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("❌ Kết nối Redis thất bại: %v", err)
	}
	log.Println("✅ Đã kết nối Redis thành công!")
}

// Lưu presence user hoặc server với TTL = 10s
func SetPresence(id, serverID string) {
	key := fmt.Sprintf("presence:%s", id)
	err := rdb.Set(ctx, key, serverID, 10*time.Second).Err()
	if err != nil {
		log.Printf("❌ Lỗi lưu presence cho %s: %v", id, err)
	} else {
		log.Printf("💾 Presence '%s' lưu tại server '%s'", id, serverID)
	}
}

// Làm mới TTL để giữ online
func RefreshPresence(id string) {
	key := fmt.Sprintf("presence:%s", id)
	rdb.Expire(ctx, key, 10*time.Second)
}

// Kiểm tra presence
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
