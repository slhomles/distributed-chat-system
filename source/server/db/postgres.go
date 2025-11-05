package db

import (
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectPostgres() {
	// ⚠️ Nếu chạy Go ngoài Docker: host=localhost
	dsn := "host=postgres user=postgres password=123 dbname=chat_app port=5432 sslmode=disable TimeZone=Asia/Ho_Chi_Minh"
	var err error

	// Retry nếu PostgreSQL chưa sẵn sàng
	for i := 0; i < 5; i++ {
		DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("⏳ Waiting for PostgreSQL... (%v)", err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("❌ Could not connect to PostgreSQL: %v", err)
	}

	log.Println("✅ Connected to PostgreSQL successfully!")
}
