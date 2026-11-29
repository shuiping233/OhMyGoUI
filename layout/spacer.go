package layout

import "github.com/egoist/mygo/ui"

// Spacer 是吸收 Row 或 Column 主轴剩余空间的空元素。
//
// 用它把一组控件留在起点、另一组推到终点：
//
//	layout.Row(c).Children(func() {
//		text.Heading(c, "Notifications")
//		layout.Spacer(c)
//		ui.Button(c, "全部已读")
//	})
//
// 在 Column 里它把后面的内容推到底部：
//
//	layout.Column(c).FillHeight().Children(func() {
//		header()
//		layout.Spacer(c)
//		footer()
//	})
//
// 它是不画内容的空 Box + Grow(1)，空间不足时会缩到 0。需要所有间距均分时用
// Justify(SpaceBetween)；中间内容要占满时给中间元素 Grow(1)。
func Spacer(c *ui.Context) ui.Element {
	return ui.Box(c).Grow(1).MinWidth(0).MinHeight(0)
}
