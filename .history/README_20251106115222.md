# BÀI TẬP LỚN: LẬP TRÌNH MẠNG  

## Hệ thống Chat Realtime – Nhóm 10

> 📘 Dự án chat realtime sử dụng gRPC, NATS, Redis, Postgres. Client CLI/TUI kết nối nhiều server qua gRPC stream.  

---

## 🧑‍💻 THÔNG TIN NHÓM

| STT | Họ và Tên | MSSV | Email | Đóng góp |
|-----|-----------|------|-------|----------|
| 1 | Nguyễn Duy Thành | 20IT001 | thanh@example.com | Client gRPC, NATS integration |
| 2 | Lê Trung Phúc | 20IT002 | phuc@example.com | Server gRPC, Stream Handler |
| 3 | Lò Văn Quyền | 20IT003 | quyen@example.com | Database, Redis Presence Service |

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

![System Diagram](./statics/diagram.png)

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

## 🚀 HƯỚNG DẪN CHẠY DỰ ÁN

### 1. Clone repository
```bash
git clone https://github.com/jnp2018/mid-project-627794674.git
cd mid-project-627794674
```

### 2. Chạy server
```bash
cd source/server
go run main.go

# Các lệnh để khởi động server
```

### 3. Chạy client
```bash
cd source/client
go run main.go

# Các lệnh để khởi động client
```

### 4. Kiểm thử nhanh
```bash
Mở 2 client, nhập user khác nhau, cùng room → kiểm tra tin nhắn realtime
Thử gửi tin nhắn, rời phòng, /quit → kiểm tra presence update
# Các lệnh test
```

---

## 🔗 GIAO TIẾP (GIAO THỨC SỬ DỤNG)

| Thành phần | Protocol | Chức năng | Input | Output |
|----------|----------|--------|-------|--------|
| `/ChatServer` |  gRPC | GET | Bidirectional stream | `ChatRequest {user_id, room_id, content}` |`ChatResponse {user_id, room_id, content, timestamp}` |
| `/compPresenceServiceute` | gRPC | Query user online status | `{"task":"sum","payload":[1,2,3]}` | `{"result":6}` |

---

## 📊 KẾT QUẢ THỰC NGHIỆM

> Đưa ảnh chụp kết quả hoặc mô tả log chạy thử.

![Demo Result](./statics/result.png)

---

## 🧩 CẤU TRÚC DỰ ÁN
```
mid-project-627794674/
├── README.md
├── statics/
│   ├── diagram.png
│   └── result.png
├── source/
│   ├── client/
│   │   ├── main.go
│   │   ├── chat_client.go
│   │   ├── config/
│   │   │   └── config.go
│   │   └── proto/chat.proto
│   ├── server/
│   │   ├── main.go
│   │   ├── chat/
│   │   ├── broker/
│   │   ├── presence/
│   │   ├── db/
│   │   ├── config/
│   │   └── proto/
│   └── common/
├── deployments/
│   ├── docker-compose.yml
│   └── configs/
└── go.mod

```

---

## 🧩 HƯỚNG PHÁT TRIỂN THÊM

> Nêu ý tưởng mở rộng hoặc cải tiến hệ thống.

- [ ] Cải thiện giao diện người dùng
- [ ] Thêm tính năng xác thực và phân quyền
- [ ] Tối ưu hóa hiệu suất
- [ ] Triển khai trên cloud

---

## 📝 GHI CHÚ

- Repo tuân thủ đúng cấu trúc đã hướng dẫn trong `INSTRUCTION.md`.
- Đảm bảo test kỹ trước khi submit.

---

## 📚 TÀI LIỆU THAM KHẢO

> (Nếu có) Liệt kê các tài liệu, API docs, hoặc nguồn tham khảo đã sử dụng.