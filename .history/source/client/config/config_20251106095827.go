package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	GRPCServerAddr      string
	ClientTimeoutSecond int
	DefaultRoomID       string
}

// Load đọc cấu hình từ file .env
func LoadConfig() *Config {
	// Tải biến môi trường từ file .env
	err := godotenv.Load("source/client/config/.env")
	if err != nil {
		log.Printf("[⚠️] Không tìm thấy file .env, sử dụng biến môi trường mặc định")
	}

	cfg := &Config{
		GRPCServerAddr:      getEnv("GRPC_SERVER_ADDR", "localhost:50051"),
		ClientTimeoutSecond: getEnvAsInt("CLIENT_TIMEOUT_SECONDS", 5),
		DefaultRoomID:       getEnv("DEFAULT_ROOM_ID", "room1"),
	}

	log.Printf("[✅] Config loaded: %+v", cfg)
	return cfg
}

// Hàm phụ để lấy giá trị môi trường có giá trị mặc định
func getEnv(key string, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultVal
}

// Hàm phụ để đọc biến dạng số
func getEnvAsInt(key string, defaultVal int) int {
	if valStr, ok := os.LookupEnv(key); ok {
		if val, err := strconv.Atoi(valStr); err == nil {
			return val
		}
	}
	return defaultVal
}
