package style

import "github.com/egoist/mygo/ui"

// DefaultRadius 是控件、列表行和卡片的默认圆角。
func DefaultRadius(c *ui.Context) float32 {
	return c.Theme().Radius
}

// OverlayRadius 是 dialog、hover card、flyout 等浮层的圆角。
func OverlayRadius(c *ui.Context) float32 {
	return c.Theme().Radius + 6
}

// MediaRadius 是图片、视频和媒体小控件的圆角。
func MediaRadius(c *ui.Context) float32 {
	return c.Theme().Radius - 2
}

// PillRadius 是胶囊、圆点和圆形徽标的圆角。
func PillRadius(c *ui.Context) float32 {
	return 999
}
