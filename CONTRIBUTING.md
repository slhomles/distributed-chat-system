🧩 File: CONTRIBUTING.md
# Hướng dẫn đóng góp cho dự án

Cảm ơn bạn đã quan tâm và muốn đóng góp cho dự án này 💪  
Tài liệu này mô tả **quy tắc chung khi làm việc nhóm**, bao gồm cách **tạo commit**, **đặt tên nhánh**.
---

## 🧱 1. Quy tắc commit (Commit Message Convention)

Chúng ta tuân theo chuẩn **[Conventional Commits](https://www.conventionalcommits.org)** để giúp việc theo dõi lịch sử và tự động tạo changelog dễ dàng hơn.

### 📌 Cấu trúc chung:

\<type\> (\<scope\>): \<mô tả ngắn gọn\>

### 🔧 Ví dụ:


- feat(proto): định nghĩa ChatService và Message types
- fix(server): xử lý lỗi mất kết nối khi client đóng
- docs(readme): cập nhật hướng dẫn cài đặt cho Windows
- refactor(client): đơn giản hóa hàm gửi tin nhắn
- test: thêm test cho ChatService stream


### 🧩 Các loại commit (`type`) được chấp nhận:
| Loại | Mô tả |
|------|--------|
| **feat** | Tính năng mới |
| **fix** | Sửa lỗi |
| **docs** | Thay đổi tài liệu |
| **style** | Thay đổi định dạng, không ảnh hưởng logic (indent, space, format) |
| **refactor** | Cải tổ code, không thêm tính năng mới |
| **test** | Thêm hoặc chỉnh sửa test |
| **chore** | Cấu hình, build, hoặc tác vụ phụ trợ (không ảnh hưởng mã nguồn chính) |
| **perf** | Cải thiện hiệu năng |
| **ci** | Cấu hình CI/CD, pipeline |
| **build** | Thay đổi trong build system hoặc dependency |

### ✅ Quy tắc:
- Viết mô tả bằng **chữ thường**, **ngắn gọn**, **không dấu chấm ở cuối**.
- Nếu commit có nhiều thay đổi lớn, nên chia nhỏ thành nhiều commit nhỏ.
- Nếu commit **phá vỡ tương thích (breaking change)**, thêm dòng:


BREAKING CHANGE: <mô tả chi tiết>


---

## 🌿 2. Quy tắc đặt tên nhánh (Branch Naming)

Mỗi tính năng hoặc bugfix nên được thực hiện trên **một nhánh riêng**.

### 📘 Cấu trúc:


<type>/<mô-tả-ngắn>


### 📌 Ví dụ:
| Loại nhánh | Ví dụ |
|-------------|--------|
| Tính năng | `feat/chat-service` |
| Sửa lỗi | `fix/client-disconnect` |
| Tài liệu | `docs/update-readme` |
| Cấu hình | `chore/docker-compose` |