package text

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LinkPlain 是应用内跳转用的普通文本色链接：默认文字色，hover 下划线 + 手型光标。
func LinkPlain(label string, onClick func()) ui.Element {
	link := ui.Text(label).
		Style(s.Cursor(s.CursorPointer), s.Hover(s.Underline(true))).
		Focusable().Role(ui.RoleLink)
	if onClick != nil {
		link.OnClick(onClick)
	}
	return link
}

// LinkAction 是应用内跳转用的链接样式文本：外观为强调色，点击走回调而不是打开 URL。
func LinkAction(label string, onClick func()) ui.Element {
	return LinkPlain(label, onClick).Style(s.TextColor(s.Palette.Accent))
}
