package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type ChatUI struct {
	App      *tview.Application
	ChatView *tview.TextView
	Input    *tview.InputField
	UserList *tview.List
	Layout   *tview.Flex
}

// NewChatUI khởi tạo bố cục giao diện TUI cơ bản
func NewChatUI() *ChatUI {
	app := tview.NewApplication()

	// Khung hiển thị tin nhắn
	chatView := tview.NewTextView().
		SetDynamicColors(true).
		SetRegions(true).
		SetChangedFunc(func() {
			app.Draw()
		})
	chatView.SetBorder(true).SetTitle(" Chat ")

	// Thanh input nhập tin nhắn
	input := tview.NewInputField().
		SetLabel("You: ").
		SetFieldBackgroundColor(tcell.ColorBlack).
		SetFieldTextColor(tcell.ColorWhite)

	// --- PHẦN ĐÃ SỬA LỖI ---
	
	// 1. Khởi tạo 'users' là *tview.List
	users := tview.NewList().
		ShowSecondaryText(false) // Phương thức này trả về *tview.List

	// 2. Gọi các phương thức của Box (được nhúng)
	// Các lệnh này không trả về *tview.List nên phải gọi riêng rẽ.
	users.SetBorder(true)
	users.SetTitle(" Users / Rooms ")

	// --- KẾT THÚC PHẦN SỬA ---

	// Bố cục chính: Chat + UserList
	mainLayout := tview.NewFlex().
		AddItem(chatView, 0, 3, false).
		AddItem(users, 25, 1, false) // Giờ 'users' đã là *tview.List

	// Tổng layout: mainLayout + input bar ở dưới
	layout := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(mainLayout, 0, 1, false).
		AddItem(input, 3, 0, true)

	return &ChatUI{
		App:      app,
		ChatView: chatView,
		Input:    input,
		UserList: users, // Gán *tview.List cho *tview.List (Đúng)
		Layout:   layout,
	}
}

// Run khởi chạy giao diện và xử lý input cơ bản
func (ui *ChatUI) Run() error {
	ui.Input.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			text := ui.Input.GetText()
			if text != "" {
				ui.ChatView.Write([]byte("[green]You:[white] " + text + "\n"))
				ui.Input.SetText("")
			}
		}
	})

	return ui.App.SetRoot(ui.Layout, true).Run()
}