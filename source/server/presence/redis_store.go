package presence

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client
var ctx = context.Background()

func InitPresenceStore() {
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379", // hoặc lấy từ config
	})
}

// SavePresence – lưu user đang online ở server nào
func SavePresence(userID, serverID string) error {
	return rdb.Set(ctx, fmt.Sprintf("presence:%s", userID), serverID, 0).Err()
}

// GetPresence – trả về serverID của user
func GetPresence(userID string) (string, error) {
	return rdb.Get(ctx, fmt.Sprintf("presence:%s", userID)).Result()
}

// RemovePresence – xóa khi user offline
func RemovePresence(userID string) error {
	return rdb.Del(ctx, fmt.Sprintf("presence:%s", userID)).Err()
}
