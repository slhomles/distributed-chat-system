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
cd deployments
docker-compose up -d

### Khởi động server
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


---

## 📦 CẤU TRÚC
```
├── server/
│   ├── main.go                   # entrypoint cho chat server
│   ├── chat/
│   │   ├── server.go             # gRPC server chính
│   │   ├── stream.go     
│   │   ├── message_handler.go    # xử lý tin nhắn gửi/nhận
│   │   └── storage.go            # lưu lịch sử chat
│   ├── presence/
│   │   └── redis_store.go        # kết nối Redis
│   ├── broker/
│   │   └── nats_client.go        # publish/subscribe NATS
│   ├── db/
│   │   └── postgres.go           
│   ├── config/
│   │   └── config.go             # đọc .env và cấu hình
│   ├── proto/
│   │   ├── chat.proto
│   │   └── presence.proto
│   └── logger/
│       └── logger.go            


```

## 🧪 TEST
truy cập tới server
```
cd server
```
Mở hai Terminal 
```
Terminal 1
go run main.go
```


```
Terminal 2
go run main.go 

```

## 📝 GHI CHÚ

- Port mặc định: **50052**
- Redis TTL mặc định: 10s (heartbeat mỗi 5s)


