package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"source/server/chat"
	"source/server/db"
	"source/server/presence"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// ====================== 🔹 NHẬP PORT CHATSERVER ======================
	fmt.Print("🟢 Nhập port cho ChatServer (mặc định 50052): ")
	portChat, _ := reader.ReadString('\n')
	portChat = strings.TrimSpace(portChat)
	if portChat == "" {
		portChat = "50052"
	}

	// ✅ Ghi lại port thật vào client/.env
	updateClientEnv(portChat)

	// ====================== 🔹 TỰ ĐỘNG CHỌN PORT PRESENCE ======================
	portPresence := findNextFreePort(parsePort(portChat) + 1)
	fmt.Printf("✅ Sẽ khởi động ChatServer tại :%s và PresenceService tự động chọn :%d\n\n",
		portChat, portPresence)

	// ====================== 1️⃣ Kết nối database ======================
	db.ConnectDB()

	// ====================== 2️⃣ Khởi tạo Redis ======================
	presence.InitRedis()

	// ====================== 3️⃣ Định danh server ======================
	serverID := fmt.Sprintf("server-%s", portChat)

	// ====================== 4️⃣ Ghi presence khi khởi động ======================
	presence.SetPresence(serverID, "online")

	// ====================== 5️⃣ Duy trì TTL của presence ======================
	go func() {
		for {
			time.Sleep(5 * time.Second)
			presence.RefreshPresence(serverID)
		}
	}()

	// ====================== 6️⃣ Khởi chạy PresenceService gRPC ======================
	go func() {
		address := fmt.Sprintf(":%d", portPresence)
		log.Printf("✅ [PresenceService] gRPC chạy tại cổng %s", address)
		if err := presence.StartPresenceService(address); err != nil {
			log.Fatalf("❌ PresenceService lỗi: %v", err)
		}
	}()

	// ====================== 7️⃣ In danh sách user/server đang online ======================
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

	// ====================== 8️⃣ Khởi tạo và chạy ChatServer ======================
	server := chat.NewChatServer(serverID)
	server.ServerID = serverID
	server.SubscribeRoom("room1")

	log.Printf("[Server %s] Running on port %s\n", serverID, portChat)

	go func() {
		if err := server.Start(parsePort(portChat)); err != nil {
			log.Fatalf("❌ ChatServer lỗi: %v", err)
		}
	}()

	// ====================== 9️⃣ Cleanup ======================
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n🛑 Dừng server... dọn dẹp presence.")
	presence.DeletePresence(serverID)
	fmt.Println("✅ Đã thoát an toàn.")
}

// ============================================================
// 🔧 HÀM PHỤ
// ============================================================

// Ghi port thật vào file client/.env
func updateClientEnv(port string) {
	filePath := "../client/.env"
	content := fmt.Sprintf(
		"GRPC_SERVER_ADDR=localhost:%s\nCLIENT_TIMEOUT_SECONDS=5\nDEFAULT_ROOM_ID=room1\n",
		port,
	)
	err := os.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		fmt.Println("⚠️ Không thể ghi client/.env:", err)
		return
	}
	fmt.Printf("💾 Đã cập nhật client/.env với port %s\n", port)
}

// parsePort chuyển string sang int
func parsePort(s string) int {
	var p int
	fmt.Sscanf(s, "%d", &p)
	return p
}

// findNextFreePort tìm port trống kế tiếp
func findNextFreePort(portStart int) int {
	for p := portStart; p < portStart+10; p++ {
		ln, err := net.Listen("tcp", fmt.Sprintf(":%d", p))
		if err == nil {
			ln.Close()
			return p
		}
	}
	log.Fatalf("❌ Không tìm được port trống kế tiếp sau %d", portStart)
	return 0
}
