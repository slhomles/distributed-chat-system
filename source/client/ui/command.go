package ui

import (
	"fmt"
	pb "source/server/proto" // 👈 Đảm bảo bạn đã import proto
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
		if room == ui.CurrentRoom {
			ui.AddMessage("System", fmt.Sprintf("You are already in room #%s", room))
			return
		}

		// 1. Cập nhật trạng thái local
		ui.CurrentRoom = room
		ui.UserList.Clear() // Xóa danh sách user/room cũ
		ui.UserList.AddItem(fmt.Sprintf("Room: #%s", room), "", 0, nil)
		// (Bạn sẽ cần logic để load user list mới)

		// 2. XÓA CHAT VIEW CŨ
		ui.ChatView.Clear()
		ui.AddMessage("System", fmt.Sprintf("Joining room #%s... Loading history...", room))

		// 3. GỬI TIN NHẮN "JOIN" TỚI SERVER
		// Đây là bước quan trọng để server biết bạn đổi phòng
		joinReq := &pb.ChatRequest{
			UserId:  ui.Username,
			RoomId:  room, // Phòng MỚI
			Content: fmt.Sprintf("%s has joined #%s", ui.Username, room),
		}

		if err := ui.Stream.Send(joinReq); err != nil {
			ui.AddMessage("System", fmt.Sprintf("Error joining room: %v", err))
		}
		// Server (stream.go mới) sẽ nhận tin này,
		// thấy RoomId mới và gửi lại lịch sử chat.

	case "/leave":
		if ui.CurrentRoom == "" {
			ui.AddMessage("System", "You are not in any room.")
			return
		}

		// 1. GỬI TIN NHẮN "LEAVE" LÊN SERVER
		// (Sử dụng logic tương tự như /join và main.go)
		leaveContent := fmt.Sprintf("%s has left #%s", ui.Username, ui.CurrentRoom)

		leaveReq := &pb.ChatRequest{
			UserId:  ui.Username,    // Gửi với tên user của bạn
			RoomId:  ui.CurrentRoom, // Phòng bạn vừa rời
			Content: leaveContent,
		}

		if err := ui.Stream.Send(leaveReq); err != nil {
			ui.AddMessage("System", fmt.Sprintf("Error sending leave notification: %v", err))
		}

		// 2. Dọn dẹp UI (code cũ của bạn)
		ui.AddMessage("System", fmt.Sprintf("You left room #%s", ui.CurrentRoom))
		ui.CurrentRoom = ""
		ui.UserList.Clear()                               //
		ui.ChatView.Clear()                               //
		ui.UserList.AddItem("No active room", "", 0, nil) //

	case "/msg":
		if len(parts) < 3 {
			ui.AddMessage("System", "Usage: /msg <user> <message>")
			return
		}
		target := parts[1]
		msg := strings.Join(parts[2:], " ")

		// TODO: Logic gửi tin nhắn riêng
		// Hiện tại, nó chỉ gửi tin nhắn vào phòng chung
		ui.AddMessage(ui.Username, fmt.Sprintf("[private to %s] %s", target, msg))

	default:
		ui.AddMessage("System", fmt.Sprintf("Unknown command: %s", cmd))
	}
}
