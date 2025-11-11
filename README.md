# BÀI TẬP LỚN: LẬP TRÌNH MẠNG  

## Hệ thống Chat Realtime – Nhóm 10

> 📘 Dự án chat realtime sử dụng gRPC, NATS, Redis, Postgres. Client CLI/TUI kết nối nhiều server qua gRPC stream.  

---

## 🧑‍💻 THÔNG TIN NHÓM

| STT | Họ và Tên | MSSV | Email | Đóng góp |
|-----|-----------|------|-------|----------|
| 1 | Nguyễn Duy Thành | B22DCCN794 | thanhnd.b22cn794@stu.ptit.edu.vn | Client gRPC, NATS integration |
| 2 | Lê Trung Phúc | B22DCCN627 | phuclt.b22cn627@stu.ptit.edu.vn | Server gRPC, Stream Handler |
| 3 | Lò Văn Quyền | B22DCCN674 | quyenlv.b22cn674@stu.ptit.edu.vn | Database, Redis Presence Service |

**Tên nhóm:** Nhóm 10 – Lập trình mạng  
**Chủ đề đã đăng ký:** Hệ thống chat realtime đa server  

---

## 🧠 MÔ TẢ HỆ THỐNG

Hệ thống chat realtime được thiết kế với kiến trúc **Client – Server – Message Broker – Database – Presence Service**:  

- **Client:** CLI/TUI, kết nối gRPC bidirectional stream. Gửi/nhận tin nhắn realtime.  
- **Server:** gRPC ChatServer, quản lý kết nối client, broadcast tin nhắn, tích hợp NATS.  
- **Message Broker:** NATS, cho phép các server chia sẻ tin nhắn đa phòng.  
- **Presence Service:** Redis, theo dõi trạng thái online/offline của người dùng.  
- **Database:** Postgres, lưu lịch sử chat, danh sách phòng, thông tin user.  


**Cấu trúc logic tổng quát:**
```
Client CLI/TUI <--> gRPC ChatServer <--> (NATS / Redis / Postgres)
```


**Sơ đồ hệ thống:**
```

                    ┌──────────────────────────────┐
                    │          Client(s)           │
                    │         (TUI / CLI)          │
                    └──────────────┬───────────────┘
                                   │ gRPC (stream)
                                   ▼
         ┌─────────────────────────┬──────────────────────────┐
         │                                                    │
┌─────────────────────┐                           ┌─────────────────────┐
│   Chat Server A     │                           │   Chat Server B     │
│ (gRPC + NATS client)│                           │ (gRPC + NATS client)│
│                     │◀── message via NATS ───▶ │                     │
└────────┬────────────┘                           └────────┬────────────┘
         │                                                 │
         ▼                                                 ▼
 ┌─────────────────┐                               ┌─────────────────┐
 │ PresenceService │   ◀── Redis heartbeat ───▶   │ Redis Database  │
 │ (Online status) │                               └─────────────────┘
 └─────────────────┘
         │
         ▼
 ┌────────────────────┐
 │ PostgreSQL Database│
 │ (Lưu lịch sử chat) │
 └────────────────────┘
 ```

---

## ⚙️ CÔNG NGHỆ SỬ DỤNG

| Thành phần | Công nghệ | Ghi chú |
|------------|-----------|---------|
| gRPC Servers | Go + gRPC | Bidirectional stream cho client |
| Client | Go CLI/TUI | Giao diện terminal, hỗ trợ nhiều phòng |
| Message Broker | NATS | Publish/Subscribe, đồng bộ tin nhắn giữa server |
| Presence Service | Redis + go-redis/v9 | Quản lý user online/offline |
| Database | PostgreSQL + GORM | Lưu lịch sử chat, thông tin người dùng |
| Config & Logging | Viper / zerolog | Quản lý cấu hình và log có cấu trúc |
| Containerization | Docker + Docker Compose | Chạy full system local |
| Monitoring (tùy chọn) | Prometheus + Grafana | Theo dõi throughput, active users |

---

---
## 📝 YÊU CẦU 
Trước khi bắt đầu, hãy đảm bảo bạn đã cài đặt:
- [Go](https://go.dev/) (phiên bản 1.25.3)
- [Docker](https://www.docker.com/get-started/)
---

## 🚀 HƯỚNG DẪN CHẠY DỰ ÁN

### 1. Clone repository
```bash
git clone https://github.com/jnp2018/mid-project-627794674.git
cd mid-project-627794674
```
### 2. Khởi chạy các dịch vụ

```bash
docker-compose up
```
### 3. Chạy server

```bash
cd source/server
go run main.go
```

### 4. Chạy client
```bash
cd source/client
go run main.go
```

### 5. Kiểm thử nhanh
```bash
Mở 2 client, nhập user khác nhau, cùng room → kiểm tra tin nhắn realtime
Thử gửi tin nhắn, rời phòng, /leave → kiểm tra presence update
```

---

## 🔗 GIAO TIẾP (GIAO THỨC SỬ DỤNG)

| Thành phần | Protocol | Chức năng | Input | Output |
|----------|----------|--------|-------|--------|
| `/ChatServer` |  gRPC | GET | Bidirectional stream | `ChatRequest {user_id, room_id, content}` |`ChatResponse {user_id, room_id, content, timestamp}` |
| `/compPresenceServiceute` | gRPC | Query user online status | `{"task":"sum","payload":[1,2,3]}` | `{"result":6}` |
| `/NATS Broker` | NATS (Pub/Sub) | Broadcast tin nhắn đến tất cả các server đang subscribe phòng đó. | PUBLISH("chat.<roomID>", message) | SUBSCRIBE("chat.<roomID>") (Nhận message qua callback) |
| `/Redis` | RESP (Redis Protocol)  | Lưu trữ trạng thái online (presence) của server và user với TTL (Time-To-Live). | SET(key, val, TTL), EXPIRE(key, TTL) | GET(key) (Trả về Server ID) |
| `/PostgreSQL` | Postgres Wire Protocol  | Lưu trữ và truy vấn lịch sử tin nhắn. | INSERT INTO messages... (Lưu tin nhắn) | SELECT * FROM messages... (Tải lịch sử)) |

---

## 📊 KẾT QUẢ THỰC NGHIỆM

### Server

![Demo Result server](./statics/server.png)



###  Client

![Demo Result client](./statics/chatView.png)


---

## 🧩 CẤU TRÚC DỰ ÁN
```
mid-project-627794674/
                │   CONTRIBUTING.md
                │   INSTRUCTION.md
                │   README.md
                │
                ├───source
                │   │   .gitignore
                │   │   go.mod
                │   │   go.sum
                │   │
                │   ├───client
                │   │   │   .env
                │   │   │   main.go
                │   │   │   README.md
                │   │   │
                │   │   ├───chat
                │   │   │       chat_client.go
                │   │   │
                │   │   ├───config
                │   │   │       config.go
                │   │   │
                │   │   ├───proto
                │   │   │       chat.pb.go
                │   │   │       chat.proto
                │   │   │       chat_grpc.pb.go
                │   │   │
                │   │   ├───source
                │   │   │   └───server
                │   │   │       └───proto
                │   │   └───ui
                │   │           command.go
                │   │           layout.go
                │   │           message.go
                │   │           notify.go
                │   │           run.go
                │   │
                │   ├───common
                │   │   ├───models
                │   │   │       message.go
                │   │   │
                │   │   ├───proto
                │   │   │       build.sh
                │   │   │
                │   │   └───utils
                │   │           helper.go
                │   │
                │   ├───deployments
                │   │   │   docker-compose.yml
                │   │   │   Dockerfile.client
                │   │   │   Dockerfile.server
                │   │   │
                │   │   └───configs
                │   │           nats.conf
                │   │           postgres-init.sql
                │   │
                │   └───server
                │       │   main.go
                │       │   README.md
                │       │
                │       ├───broker
                │       │       nats_client.go
                │       │
                │       ├───chat
                │       │       message_handler.go
                │       │       server.go
                │       │       storage.go
                │       │       stream.go
                │       │
                │       ├───config
                │       │       config.go
                │       │
                │       ├───db
                │       │       postgres.go
                │       │
                │       ├───presence
                │       │       redis_store.go
                │       │
                │       ├───proto
                │       │       chat.pb.go
                │       │       chat.proto
                │       │       chat_grpc.pb.go
                │       │       presence.pb.go
                │       │       presence.proto
                │       │       presence_grpc.pb.go
                │       │
                │       └───source
                │           └───server
                │               └───proto
                └───statics
                        chatView.png
                        server.png

```

---

## 🧩 HƯỚNG PHÁT TRIỂN THÊM

- Thêm Load Balancer để phân phối kết nối client giữa nhiều server
- Thêm tính năng xác thực và phân quyền với người dùng
- Chia sẻ File & Media 
- Thêm Dynamic service discovery để tự động thêm/bớt ChatServer
- Thêm health-check và auto-retry để phát hiện server down, chuyển tiếp client

---

## 📝 GHI CHÚ

- Repo tuân thủ đúng cấu trúc đã hướng dẫn trong `INSTRUCTION.md`.
- Đảm bảo test kỹ trước khi submit.

---

## 📚 TÀI LIỆU THAM KHẢO

> [Introduction to gRPC](https://grpc.io/docs/what-is-grpc/introduction/)

> [A basic tutorial introduction to gRPC in Go](https://grpc.io/docs/languages/go/basics/)

> [Protocol Buffers](https://protobuf.dev/overview/?fbclid=IwY2xjawN-dhFleHRuA2FlbQIxMQBicmlkETF4bkY3TnhyOTBBT0c3bmc1c3J0YwZhcHBfaWQBMAABHnyChF_y3ycpYQOf7N5VNco8gWWZ0XvhXxC-uW1HzFzTtpOdnCA_cItL48cA_aem_kU7stt4tCUMW-G1Na3o4Fw)