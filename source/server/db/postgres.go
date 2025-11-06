package db

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB là biến toàn cục lưu connection
var DB *gorm.DB

// Message model tương ứng với chat.Message protobuf
type Message struct {
	ID        string `gorm:"primaryKey"`         // tương ứng id trong proto
	SenderID  string `gorm:"not null"`           // sender_id
	RoomID    string `gorm:"not null"`           // room_id
	Content   string `gorm:"type:text;not null"` // content
	Timestamp int64  `gorm:"autoCreateTime"`     // timestamp Unix
}

// User model đại diện người dùng chat
type User struct {
	ID       string `gorm:"primaryKey"`      // user_id
	Username string `gorm:"unique;not null"` // tên hiển thị
	Email    string `gorm:"unique;not null"` // email
	Password string `gorm:"not null"`        // password
}

// ConnectDB kết nối PostgreSQL và migrate các bảng
func ConnectDB() {
	// Lấy cấu hình từ environment hoặc dùng mặc định
	host := getEnv("POSTGRES_HOST", "localhost")
	port := getEnv("POSTGRES_PORT", "5432")
	user := getEnv("POSTGRES_USER", "postgres")
	password := getEnv("POSTGRES_PASSWORD", "1234")
	dbname := getEnv("POSTGRES_DB", "mydb")
	sslmode := getEnv("POSTGRES_SSLMODE", "disable")

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		host, user, password, dbname, port, sslmode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Không thể kết nối PostgreSQL: %v", err)
	}

	DB = db
	log.Println("✅ Đã kết nối PostgreSQL thành công")

	// Migrate bảng User và Message
	err = DB.AutoMigrate(&User{}, &Message{})
	if err != nil {
		log.Fatalf("❌ Migrate thất bại: %v", err)
	}

	log.Println("✅ Migrate các bảng User và Message thành công")
}

// getEnv lấy biến môi trường, nếu không có thì trả về default
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
