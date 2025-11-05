package db

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Biến toàn cục để giữ kết nối DB
var DB *gorm.DB

// User model
type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"unique;not null"`
	Email    string `gorm:"unique;not null"`
	Password string `gorm:"not null"`
}

// Message model
type Message struct {
	ID     uint   `gorm:"primaryKey"`
	UserID uint   `gorm:"not null"`
	Text   string `gorm:"not null"`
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
		log.Fatalf("❌ Không thể kết nối tới PostgreSQL: %v", err)
	}

	DB = db
	log.Println("✅ Đã kết nối PostgreSQL thành công")

	// Migrate các model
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
