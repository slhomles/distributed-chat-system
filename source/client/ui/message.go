package ui

import (
	"fmt"
	"time"
)

// AddMessage hiển thị tin nhắn vào khung chat (có màu, timestamp)
func (ui *ChatUI) AddMessage(sender, message string) {
	timestamp := time.Now().Format("15:04:05")

	var color string
	switch sender {
	case ui.Username:
		color = "green"
	case "System":
		color = "yellow"
	default:
		color = "cyan"
	}

	fmt.Fprintf(ui.ChatView, "[grey]%s [%s][%s][white] %s\n",
		timestamp, color, sender, message)
	ui.ChatView.ScrollToEnd()
}
