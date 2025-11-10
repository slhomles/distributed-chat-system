package ui

import (
	"fmt"
	"time"
)

// AddMessage hiển thị tin nhắn vào khung chat (có màu, timestamp)
func (ui *ChatUI) AddMessage(sender, message string) {
	timestamp := time.Now().Format("15:04:05")

	var color string
	var formattedSender string // Biến chứa "[name]:"

	switch sender {
	case ui.Username:
		color = "green" // Tin nhắn của bạn
		// ❗️ LỖI CỦA BẠN CÓ THỂ Ở ĐÂY ❗️
		formattedSender = fmt.Sprintf("[%s]:", sender) // 👈 Đảm bảo dòng này đúng
	
	case "System":
		color = "yellow" // Tin nhắn hệ thống
		formattedSender = fmt.Sprintf("[%s]", sender) // Không có dấu hai chấm
	
	default:
		color = "cyan" // Tin nhắn người khác
		formattedSender = fmt.Sprintf("[%s]:", sender) // 👈 Lịch sử đã chạy đúng
	}

	// Chuỗi format
	fmt.Fprintf(ui.ChatView, "[grey]%s [%s]%s[white] %s\n",
		timestamp,
		color,           // Màu (green, yellow, cyan)
		formattedSender, // Tên đã format
		message)         // Nội dung tin nhắn
		
	ui.ChatView.ScrollToEnd()
}