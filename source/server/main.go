package main

import (
	"fmt"
	"log"
	"source/server/chat"
	"source/server/db"
	"source/server/presence"
	"time"
)

func main() {
	// 1️⃣ Kết nối database
	db.ConnectDB()

	// 2️⃣ Khởi tạo Redis
	presence.InitRedis()

	// 3️⃣ Định danh server
	serverID := "serverB"

	// 4️⃣ Ghi presence của server khi khởi động
	presence.SetPresence(serverID, "online")

	// 5️⃣ Duy trì TTL của presence (tự refresh mỗi 5 giây)
	go func() {
		for {
			time.Sleep(5 * time.Second)
			presence.RefreshPresence(serverID)
		}
	}()

	// 6️⃣ Khởi chạy PresenceService gRPC
	go func() {
		log.Println("✅ [PresenceService] gRPC chạy tại cổng :50053")
		if err := presence.StartPresenceService(":50053"); err != nil {
			log.Fatalf("❌ PresenceService lỗi: %v", err)
		}
	}()

	// 7️⃣ In danh sách user/server đang online mỗi 15 giây
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	go func() {
		for range ticker.C {
			fmt.Println("\n🟢 Danh sách user/server đang online:")
			for _, u := range presence.ListOnlineUsers() {
				fmt.Println(" -", u)
			}
		}
	}()

	// 8️⃣ Khởi chạy ChatServer
	serverB := chat.NewChatServer()
	serverB.SubscribeRoom("room1")

	log.Println("[Server B] Running on port 50052")
	if err := serverB.Start(50052); err != nil {
		log.Fatalf("❌ Server B lỗi: %v", err)
	}
}
