package ui

import "fmt"

// NotifyUserJoin hiển thị thông báo khi user vào phòng
func (ui *ChatUI) NotifyUserJoin(username string) {
	msg := fmt.Sprintf("%s has joined the room.", username)
	ui.AddMessage("System", msg)

	// Thêm vào danh sách UserList nếu chưa có
	found := false
	

	itemCount := ui.UserList.GetItemCount()
	for index := 0; index < itemCount; index++ {
		
		// SỬA Ở ĐÂY: Dùng GetItemText và chỉ lấy mainText
		mainText, _ := ui.UserList.GetItemText(index)

		if mainText == "User: "+username {
			found = true
			break 
		}
	}
	if !found {
		ui.UserList.AddItem("User: "+username, "", 0, nil)
	}
}

// NotifyUserLeave hiển thị thông báo khi user rời phòng
func (ui *ChatUI) NotifyUserLeave(username string) {
	msg := fmt.Sprintf("%s has left the room.", username)
	ui.AddMessage("System", msg)

	// Xóa user khỏi danh sách
	var remaining []struct {
		main, secondary string
	}
// Lấy tổng số mục trong danh sách
    itemCount := ui.UserList.GetItemCount()

    // Dùng vòng lặp for tiêu chuẩn để duyệt
    for index := 0; index < itemCount; index++ {
        
        // SỬA Ở ĐÂY: Dùng GetItemText và nhận 2 giá trị trả về
        mainText, secondaryText := ui.UserList.GetItemText(index)

        // Logic của bạn giữ nguyên
        if mainText != "User: "+username {
            remaining = append(remaining, struct {
                main, secondary string
            }{mainText, secondaryText})
        }
    }
	ui.UserList.Clear()
	for _, item := range remaining {
		ui.UserList.AddItem(item.main, item.secondary, 0, nil)
	}
}
