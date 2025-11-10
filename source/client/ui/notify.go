package ui

// NotifyUserJoin chỉ cập nhật UserList, KHÔNG in ra chat
func (ui *ChatUI) NotifyUserJoin(username string) {
	// ⬇️ === XÓA 2 DÒNG NÀY === ⬇️
	// msg := fmt.Sprintf("%s has joined the room.", username)
	// ui.AddMessage("System", msg)
	// ⬆️ === KẾT THÚC XÓA === ⬆️

	// Thêm vào danh sách UserList nếu chưa có (Giữ nguyên logic này)
	found := false

	itemCount := ui.UserList.GetItemCount()
	for index := 0; index < itemCount; index++ {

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

// NotifyUserLeave chỉ cập nhật UserList, KHÔNG in ra chat
func (ui *ChatUI) NotifyUserLeave(username string) {
	// ⬇️ === XÓA 2 DÒNG NÀY === ⬇️
	// msg := fmt.Sprintf("%s has left the room.", username)
	// ui.AddMessage("System", msg)
	// ⬆️ === KẾT THÚC XÓA === ⬆️

	// Xóa user khỏi danh sách (Giữ nguyên logic này)
	var remaining []struct {
		main, secondary string
	}
	itemCount := ui.UserList.GetItemCount()

	for index := 0; index < itemCount; index++ {

		mainText, secondaryText := ui.UserList.GetItemText(index)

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
