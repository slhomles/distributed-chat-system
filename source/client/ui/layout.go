package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	pb "source/server/proto"
)

// ChatUI đại diện cho toàn bộ giao diện TUI
type ChatUI struct {
	App          *tview.Application
	ChatView     *tview.TextView
	Input        *tview.InputField
	UserList     *tview.List
	Layout       *tview.Flex
	CurrentRoom  string
	Username     string
	Stream       pb.ChatService_ChatStreamClient
}

// NewChatUI khởi tạo bố cục giao diện TUI cơ bản
func NewChatUI() *ChatUI {
	app := tview.NewApplication()

	// Chat box
	chatView := tview.NewTextView().
        SetDynamicColors(true).
        SetRegions(true).
        SetScrollable(true)
        // SetChangedFunc(func() {
        //     app.Draw()
        // })

		
    // 2. Gọi các hàm của Box (SetBorder, SetTitle) riêng rẽ
    // Đừng gán kết quả trả về của chúng
    chatView.SetBorder(true)
    chatView.SetTitle(" Chat ")

	// Input bar
	input := tview.NewInputField().
		SetLabel("You: ").
		SetFieldBackgroundColor(tcell.ColorBlack).
		SetFieldTextColor(tcell.ColorWhite)

	// User/room list
	userList := tview.NewList().
		ShowSecondaryText(false)
	userList.SetBorder(true)
	userList.SetTitle(" Users / Rooms ")

	// Layout chính
	mainLayout := tview.NewFlex().
		AddItem(chatView, 0, 3, false).
		AddItem(userList, 25, 1, false)

	layout := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(mainLayout, 0, 1, false).
		AddItem(input, 3, 0, true)

	return &ChatUI{
		App:         app,
		ChatView:    chatView,
		Input:       input,
		UserList:    userList,
		Layout:      layout,
		CurrentRoom: "general",
		Username:    "You",
	}
}
// SetStream gán stream gRPC cho UI
func (ui *ChatUI) SetStream(stream pb.ChatService_ChatStreamClient) {
	ui.Stream = stream
}

// SetUsername gán tên người dùng cho UI
func (ui *ChatUI) SetUsername(username string) {
	ui.Username = username
}

// SetCurrentRoom gán phòng hiện tại
func (ui *ChatUI) SetCurrentRoom(room string) {
	ui.CurrentRoom = room
}