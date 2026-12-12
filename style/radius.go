package style

import "github.com/egoist/mygo/ui"

func theme() *ui.Theme {
	return ui.Untrack(func() *ui.Theme { return ui.Current().Theme() })
}

// DefaultRadius 是控件、列表行和卡片的默认圆角。
func DefaultRadius() float32 {
	return theme().Radius
}

// OverlayRadius 是 dialog、hover card、flyout 等浮层的圆角。
func OverlayRadius() float32 {
	return theme().Radius + 6
}

// MediaRadius 是图片、视频和媒体小控件的圆角。
func MediaRadius() float32 {
	return theme().Radius - 2
}

// PillRadius 是胶囊、圆点和圆形徽标的圆角。
func PillRadius() float32 {
	return 999
}
