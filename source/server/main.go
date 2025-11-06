package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"source/server/chat"
	"source/server/db"
	"source/server/presence"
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
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			fmt.Println("\n🟢 Danh sách user/server đang online:")
			users := presence.ListOnlineUsers()
			if len(users) == 0 {
				fmt.Println(" (Không có ai online)")
			}
			for _, u := range users {
				fmt.Println(" -", u)
			}
		}
	}()

	// 8️⃣ Khởi tạo và chạy ChatServer
	serverB := chat.NewChatServer(serverID)
	serverB.ServerID = serverID // 👈 thêm trường ServerID để stream.go dùng được
	serverB.SubscribeRoom("room1")

	log.Println("[Server B] Running on port 50052")

	// Chạy gRPC Chat Server (blocking)
	go func() {
		if err := serverB.Start(50052); err != nil {
			log.Fatalf("❌ Server B lỗi: %v", err)
		}
	}()

	// 9️⃣ Lắng nghe tín hiệu hệ điều hành để cleanup (Ctrl+C)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n🛑 Dừng server... dọn dẹp presence.")
	presence.DeletePresence(serverID)
	fmt.Println("✅ Đã thoát an toàn.")
}
