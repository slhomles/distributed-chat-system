package ui

import (
	"fmt"
	"strings"
	"time"
)

// AddMessage hiển thị tin nhắn vào khung chat (có màu, timestamp)
func (ui *ChatUI) AddMessage(sender, message string) {
	sender = strings.TrimSpace(sender)
	timestamp := time.Now().Format("15:04:05")
	
	// ⬇️ === SỬA LỖI V4: DÙNG KÝ TỰ KHÔNG XUNG ĐỘT (<>) === ⬇️
	var formattedSender string 

	switch sender {
	case ui.Username:
		// Dùng < > thay vì [ ]
		formattedSender = fmt.Sprintf("[green]<%s>:[-]", sender) 
	case "System":
		// Dùng < > thay vì [ ]
		formattedSender = fmt.Sprintf("[yellow]<%s>[-]", sender)
	default:
		// Dùng < > thay vì [ ]
		formattedSender = fmt.Sprintf("[cyan]<%s>:[-]", sender)
	}
	// ⬆️ === KẾT THÚC SỬA LỖI === ⬆️


	// Chúng ta không cần biến "color" nữa
	fmt.Fprintf(ui.ChatView, "[grey]%s %s[white] %s\n",
		timestamp,
		formattedSender, // Biến này BÂY GIỜ đã chứa cả màu và tên
		message)         

	ui.ChatView.ScrollToEnd()
}