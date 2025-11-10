package ui

import (
	"strings"
	// "time"
	"fmt"

	"github.com/gdamore/tcell/v2"
	pb "source/server/proto"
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
				ui.HandleCommand(text) // (Bạn sẽ cần triển khai HandleCommand để nó cũng dùng ui.Stream)
			} else {
				// Tin nhắn thường
				if ui.CurrentRoom == "" {
					ui.AddMessage("System", "You are not in any room. Use /join <room> first.")
				} else {
					// ⬇️ === THAY ĐỔI CỐT LÕI === ⬇️
					
					// 1. Tạo request gRPC
					req := &pb.ChatRequest{
						UserId:  ui.Username,
						RoomId:  ui.CurrentRoom,
						Content: text,
					}

					// 2. Gửi qua stream
					if err := ui.Stream.Send(req); err != nil {
						// Hiển thị lỗi ngay trên UI
						ui.AddMessage("System", fmt.Sprintf("Lỗi gửi tin nhắn: %v", err))
					}
					
					// 3. XÓA DÒNG NÀY ĐI:
					// ui.AddMessage(ui.Username, "["+ui.CurrentRoom+"] "+text)
					// Lý do: Chúng ta sẽ chờ server gửi lại tin nhắn (echo)
					// cho tất cả mọi người, bao gồm cả chúng ta.
					// Điều này đảm bảo tin nhắn đã được nhận.
					// ⬆️ === KẾT THÚC THAY ĐỔI === ⬆️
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
	// go func() {
	// time.Sleep(3 * time.Second)
	// ui.NotifyUserJoin("Charlie")

	// time.Sleep(3 * time.Second)
	// ui.NotifyUserJoin("Daisy")

	// time.Sleep(4 * time.Second)
	// ui.NotifyUserLeave("Alice")
	// 			}()
	return ui.App.SetRoot(ui.Layout, true).Run()
}
