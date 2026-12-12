package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Divider 是 1 像素高、填满宽度的分割线，使用主题边框色。
func Divider() ui.Element {
	return ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(s.Palette.Border))
}
