package ui

import (
	"fmt"
	"time"
)

// AddMessage hiển thị tin nhắn vào khung chat (có màu, timestamp)
func (ui *ChatUI) AddMessage(sender, message string) {
	timestamp := time.Now().Format("15:04:05")

	var color string
	var formattedSender string // 👈 THAY ĐỔI 1: Biến mới

	switch sender {
	case ui.Username:
		color = "green" // Tin nhắn của bạn
		formattedSender = fmt.Sprintf("[%s]:", sender)
	case "System":
		color = "yellow" // Tin nhắn hệ thống
		formattedSender = fmt.Sprintf("[%s]", sender) // 👈 Không có dấu hai chấm
	default:
		color = "cyan" // Tin nhắn người khác
		formattedSender = fmt.Sprintf("[%s]:", sender)
	}

	// 👈 THAY ĐỔI 2: Cập nhật chuỗi format
	// Chúng ta đưa "color" ra ngoài để nó bao cả sender
	fmt.Fprintf(ui.ChatView, "[grey]%s [%s]%s[white] %s\n",
		timestamp,
		color,           // Màu (green, yellow, cyan)
		formattedSender, // Tên đã format, ví dụ "[chi]:" hoặc "[System]"
		message)         // Nội dung tin nhắn
		
	ui.ChatView.ScrollToEnd()
}