package text

import "github.com/egoist/mygo/ui"

// Link 是带链接样式的文本，点击后由 mygo 打开 URL。
func Link(c *ui.Context, label string, url string) ui.Element {
	return ui.Link(c, label, url)
}
