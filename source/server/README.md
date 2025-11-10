# MODULE SERVER
---

## 🎯 MỤC TIÊU

Server là trái tim của hệ thống chat realtime, chịu trách nhiệm:
-- Quản lý các kết nối gRPC bidirectional stream từ client.
-- Nhận, xử lý và phát tán tin nhắn tới các client khác.
-- Đồng bộ tin nhắn giữa nhiều server qua NATS Message Broker.
-- Lưu trữ dữ liệu vào PostgreSQL, và quản lý trạng thái người dùng qua Redis Presence Service.

---


## ⚙️ CÔNG NGHỆ SỬ DỤNG

| Thành phần | Công nghệ | Ghi chú |
|------------|-----------|---------|
| Ngôn ngữ | Go 1.25+ |	Server gRPC hiệu năng cao |
| Framework RPC | google.golang.org/grpc |	Bidirectional stream |
| Message Broker |	NATS.io (github.com/nats-io/nats.go) |	Đồng bộ tin nhắn đa server |
| Database |	PostgreSQL + gorm.io/gorm |	Lưu lịch sử chat |
| Presence |	Redis + go-redis/v9 |	Quản lý user online/offline |
| Config | 	spf13/viper |	Quản lý cấu hình |
| Logging |	rs/zerolog |	Log có cấu trúc, dễ debug |
| Container |	Docker + Docker Compose | Triển khai hệ thống toàn diện |

---

## 🚀 HƯỚNG DẪN CHẠY

### Cài đặt


```bash
go mod tidy


# Khởi chạy các dịch vụ nền
```bash
cd deployments
docker-compose up -d



### Khởi động server
```bash
cd source/server
go run main.go

```

Server chạy tại: localhost:50052(mặc định)

---

## 🔗 API / gRPC Interface

| Service | Endpoint | Method | Input | Output |
|---------|----------|--------|-------|--------|
| ChatService | /Chatstream | gRPC Stream (Bidirectional)| ChatRequest { user_id, room_id, content } | ChatResponse { user_id, room_id, content, timestamp } |
| ChatService | /SendMessage | Unary (POST) | SendRequest { user_id, room_id, content } | SendResponse { success, message_id, timestamp } |
|PresenceService | /GetUserServer | Unary (POST) | PresenceRequest { user_id } | PresenceResponse { server_id, is_online } |
| PresenceService | /ListOnlineUsers | Unary (GET) | ListRequest { room_id? } | ListResponse { users: [user_id], count } |
| HealthService | /health | HTTP GET | - | { "status": "ok", "uptime": "<seconds>" } |
> **Lưu ý:** Bổ sung các endpoint của nhóm vào bảng trên.

---

## 📦 CẤU TRÚC
```
├── server/
│   ├── main.go                   # entrypoint cho chat server
│   ├── chat/
│   │   ├── server.go             # gRPC server chính
│   │   ├── stream.go             # quản lý kết nối stream từng client
│   │   ├── message_handler.go    # xử lý tin nhắn gửi/nhận
│   │   └── storage.go            # lưu lịch sử chat
│   ├── presence/
│   │   └── redis_store.go        # kết nối Redis
│   ├── broker/
│   │   └── nats_client.go        # publish/subscribe NATS
│   ├── db/
│   │   └── postgres.go           # lưu dữ liệu user, chat history
│   ├── config/
│   │   └── config.go             # đọc .env và cấu hình
│   ├── proto/
│   │   ├── chat.proto
│   │   └── presence.proto
│   └── logger/
│       └── logger.go             # zap/zerolog


```

## 🧪 TEST
```
Mở hai Terminal 
```bash
# Terminal 1
go run main.go 
# Terminal 2
go run main.go 

LOG HOẠT ĐỘNG MẪU
```pgsql
🟢 Nhập port cho ChatServer (mặc định 50052): 
✅ Sẽ khởi động ChatServer tại :50052 và PresenceService tự động chọn :50053

2025/11/10 23:42:56 ✅ Đã kết nối PostgreSQL thành công
2025/11/10 23:42:56 ✅ Migrate các bảng User và Message thành công
redis: 2025/11/10 23:42:56 redis.go:478: auto mode fallback: maintnotifications disabled due to handshake error: ERR unknown subcommand 'maint_notifications'. Try CLIENT HELP.
2025/11/10 23:42:56 ✅ [Redis] Kết nối thành công
2025/11/10 23:42:56 💾 Presence 'server-50052' lưu tại server 'online'
2025/11/10 23:42:56 ✅ [PresenceService] gRPC chạy tại cổng :50053
2025/11/10 23:42:56 ✅ [PresenceService] Đang chạy tại :50053
2025/11/10 23:42:56 [NATS] ✅ Đã kết nối tới: nats://localhost:4222
2025/11/10 23:42:56 [NATS] ✅ Subscribed room: chat.room1
2025/11/10 23:42:56 [NATS] ✅ Subscribed room: room1
2025/11/10 23:42:56 [Server server-50052] Running on port 50052
2025/11/10 23:42:56 [ChatServer] gRPC started on :50052

🟢 Danh sách user/server đang online:
 - presence:server-50052 → online

```pgsql 
🟢 Nhập port cho ChatServer (mặc định 50052): 50051
✅ Sẽ khởi động ChatServer tại :50051 và PresenceService tự động chọn :50054

2025/11/10 23:48:48 ✅ Đã kết nối PostgreSQL thành công
2025/11/10 23:48:48 ✅ Migrate các bảng User và Message thành công
redis: 2025/11/10 23:48:48 redis.go:478: auto mode fallback: maintnotifications disabled due to handshake error: ERR unknown subcommand 'maint_notifications'. Try CLIENT HELP.
2025/11/10 23:48:48 ✅ [Redis] Kết nối thành công
2025/11/10 23:48:48 💾 Presence 'server-50051' lưu tại server 'online'
2025/11/10 23:48:48 ✅ [PresenceService] gRPC chạy tại cổng :50054
2025/11/10 23:48:48 ✅ [PresenceService] Đang chạy tại :50054
2025/11/10 23:48:48 [NATS] ✅ Đã kết nối tới: nats://localhost:4222
2025/11/10 23:48:48 [NATS] ✅ Subscribed room: chat.room1  
2025/11/10 23:48:48 [NATS] ✅ Subscribed room: room1       
2025/11/10 23:48:48 [Server server-50051] Running on port 50051
2025/11/10 23:48:48 [ChatServer] gRPC started on :50051    

🟢 Danh sách user/server đang online:
 - presence:server-50051 → online
 - presence:server-50052 → online


```

## 📝 GHI CHÚ

- Port mặc định: **50052**
- Redis TTL mặc định: 10s (heartbeat mỗi 5s)
- Có thể thay đổi trong file `.env` hoặc config
- Khi thay đổi .proto, chạy lệnh:
```bash
protoc --go_out=. --go-grpc_out=. proto/*.proto
```