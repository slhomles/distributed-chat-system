package ui

import (
	"fmt"
	"strings"
)

// HandleCommand xử lý các lệnh như /join, /leave, /msg
func (ui *ChatUI) HandleCommand(input string) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return
	}

	cmd := parts[0]
	switch cmd {
	case "/join":
		if len(parts) < 2 {
			ui.AddMessage("System", "Usage: /join <room>")
			return
		}
		room := parts[1]
		ui.CurrentRoom = room
		ui.AddMessage("System", fmt.Sprintf("You joined room #%s", room))

		// Cập nhật danh sách room/user
		ui.UserList.Clear()
		ui.UserList.AddItem(fmt.Sprintf("Room: #%s", room), "", 0, nil)
		ui.UserList.AddItem("User: Alice", "", 0, nil)
		ui.UserList.AddItem("User: Bob", "", 0, nil)

	case "/leave":
		if ui.CurrentRoom == "" {
			ui.AddMessage("System", "You are not in any room.")
			return
		}
		ui.AddMessage("System", fmt.Sprintf("You left room #%s", ui.CurrentRoom))
		ui.CurrentRoom = ""
		ui.UserList.Clear()
		ui.UserList.AddItem("No active room", "", 0, nil)

	case "/msg":
		if len(parts) < 3 {
			ui.AddMessage("System", "Usage: /msg <user> <message>")
			return
		}
		target := parts[1]
		msg := strings.Join(parts[2:], " ")
		ui.AddMessage(ui.Username, fmt.Sprintf("[private to %s] %s", target, msg))

	default:
		ui.AddMessage("System", fmt.Sprintf("Unknown command: %s", cmd))
	}
}
