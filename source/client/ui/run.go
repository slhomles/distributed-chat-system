package ui

import (
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
)

// Run khởi chạy giao diện và bắt sự kiện nhập
func (ui *ChatUI) Run() error {
	ui.Input.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			text := strings.TrimSpace(ui.Input.GetText())
			if text == "" {
				return
			}

			// Nếu là lệnh (/)
			if strings.HasPrefix(text, "/") {
				ui.HandleCommand(text)
			} else {
				// Tin nhắn thường
				if ui.CurrentRoom == "" {
					ui.AddMessage("System", "You are not in any room. Use /join <room> first.")
				} else {
					ui.AddMessage(ui.Username, "["+ui.CurrentRoom+"] "+text)
				}
			}
			ui.Input.SetText("")
		}
	})

	// === Giữ nguyên Tab navigation ===
	ui.App.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		currentFocus := ui.App.GetFocus()
		if event.Key() == tcell.KeyTab {
			if currentFocus == ui.Input {
				ui.App.SetFocus(ui.ChatView)
			} else if currentFocus == ui.ChatView {
				ui.App.SetFocus(ui.UserList)
			} else {
				ui.App.SetFocus(ui.Input)
			}
			return nil
		}
		if event.Key() == tcell.KeyBacktab {
			if currentFocus == ui.Input {
				ui.App.SetFocus(ui.UserList)
			} else if currentFocus == ui.UserList {
				ui.App.SetFocus(ui.ChatView)
			} else {
				ui.App.SetFocus(ui.Input)
			}
			return nil
		}
		return event
	})

	// Tin nhắn mẫu
	ui.AddMessage("System", "Welcome to Distributed Chat!")
	ui.AddMessage("System", "Use /join <room>, /leave, /msg <user> <message>")

	// Mô phỏng user join/leave
	go func() {
	time.Sleep(3 * time.Second)
	ui.NotifyUserJoin("Charlie")

	time.Sleep(3 * time.Second)
	ui.NotifyUserJoin("Daisy")

	time.Sleep(4 * time.Second)
	ui.NotifyUserLeave("Alice")
				}()
	return ui.App.SetRoot(ui.Layout, true).Run()
}
