package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Spacer 是吸收 Row 或 Column 主轴剩余空间的空元素。
//
// 用它把一组控件留在起点、另一组推到终点：
//
//	layout.Row().Children(func() {
//		text.Heading("Notifications")
//		layout.Spacer()
//		ui.Button("全部已读")
//	})
//
// 在 Column 里它把后面的内容推到底部：
//
//	layout.Column().Style(s.Height(s.Fill)).Children(func() {
//		header()
//		layout.Spacer()
//		footer()
//	})
//
// 它是不画内容的空 Box + Grow(1)，空间不足时会缩到 0。需要所有间距均分时用
// Justify(SpaceBetween)；中间内容要占满时给中间元素 Grow(1)。
func Spacer() ui.Element {
	return ui.Box().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
}
