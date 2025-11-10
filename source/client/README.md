# MODULE CLIENT

> 📘 *Sinh viên mô tả phần **client** tại đây. Điền đầy đủ theo framework và bài toán của nhóm.*

---

## 🎯 MỤC TIÊU

Client là thành phần giao tiếp trực tiếp với người dùng, chịu trách nhiệm:
-- Kết nối tới ChatServer qua gRPC stream hai chiều.
-- Gửi và nhận tin nhắn realtime.
-- Hiển thị giao diện terminal (CLI hoặc TUI).
-- Hỗ trợ đa phòng chat, cập nhật trạng thái người dùng.
-- Quản lý lệnh người dùng (/join, /leave).

---

## ⚙️ CÔNG NGHỆ SỬ DỤNG

| Thành phần | Công nghệ | Ghi chú |
|------------|-----------|---------|
| Ngôn ngữ | Go 1.25+ | Dễ tích hợp gRPC, hiệu năng cao |
| RPC Framework | google.golang.org/grpc | Kết nối bidirectional stream |
| UI Framework | github.com/rivo/tview + github.com/gdamore/tcell/v2 | Tạo giao diện TUI terminal |
| Logging | rs/zerolog | Ghi log client actions |
| Config | spf13/viper | Quản lý file cấu hình |
| Container (optional) | Docker | Dễ test cùng hệ thống |

---

## 🚀 HƯỚNG DẪN CHẠY

### Cài đặt
```bash
cd source/client
go mod tidy

### Chạy chương trình sau chi chạy sever/main.go
```bash
cd source
go run client/main.go

```

### Cấu hình (nếu cần)
- cấu hình trong file .env
GRPC_SERVER_ADDR=localhost:50052
CLIENT_TIMEOUT_SECONDS=5
DEFAULT_ROOM_ID=room1

---

## 📦 CẤU TRÚC
```
├── client/
│   ├── main.go                   # entrypoint cho client
│   ├── chat/
│   │   └── chat_client.go        # xử lý kết nối gRPC và stream
|   |      
│   ├── ui/                       # giao diện CLI hoặc GUI 
│   │   ├──command.go
|   |   ├──layout.go
|   |   ├──messages.go
|   |   ├──notify.go
|   |   └──run.go
│   ├── config/
│   │   └── config.go             # load cấu hình client
│   └── proto/
|       ├── chat_grpc.pb.go
|       ├── chat.pb.go
│       └── chat.proto            # import để build stub client   

```

---

## 💡 SỬ DỤNG
```
```bash
cd source
go run client/main.go
 
LOG HOẠT ĐỘNG MẪU 
2025/11/11 00:30:01 [✅] Config loaded: &{GRPCServerAddr:localhost:50052 ClientTimeoutSecond:5 DefaultRoomID:room1}    
Nhập user ID: helo
Nhập room ID (Enter để dùng mặc định: room1):
2025/11/11 00:30:07 [✅] Connected to gRPC server at localhost:50052
2025/11/11 00:30:07 [✅] Chat stream started
2025/11/11 00:30:11 [✅] Connection closed
```
---
## 📝 GHI CHÚ
```
- Đảm bảo server gRPC đang hoạt động trước khi khởi động client.
- Mặc định kết nối đến `localhost:8080`
- Khi thay đổi .proto, chạy lại: 
```bash 
protoc --go_out=. --go-grpc_out=. proto/*.proto

