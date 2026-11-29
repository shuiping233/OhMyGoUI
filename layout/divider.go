package layout

import "github.com/egoist/mygo/ui"

// Divider 是 1 像素高、填满宽度的分割线，使用主题边框色。
func Divider(c *ui.Context) ui.Element {
	return ui.Box(c).Height(1).FillWidth().Background(c.Theme().Border)
}
