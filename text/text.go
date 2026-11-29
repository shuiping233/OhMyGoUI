package text

import "github.com/egoist/mygo/ui"

// Tiny 返回极小字号：0.75rem。
func Tiny(c *ui.Context) float32 { return c.Theme().Rem(0.75) }

// Small 返回小字号：0.85rem。
func Small(c *ui.Context) float32 { return c.Theme().Rem(0.85) }

// Medium 返回默认字号：1rem。
func Medium(c *ui.Context) float32 { return c.Theme().Rem(1) }

// Large 返回大字号：1.3rem。
func Large(c *ui.Context) float32 { return c.Theme().Rem(1.3) }

// Huge 返回大标题字号：1.6rem。
func Huge(c *ui.Context) float32 { return c.Theme().Rem(1.6) }

// PageTitle 是页面级标题：1.8rem + bold。
func PageTitle(c *ui.Context, value string) ui.Element {
	return ui.Text(c, value).FontSize(c.Theme().Rem(1.8)).Bold()
}

// Title 是大标题：1.6rem + bold。
func Title(c *ui.Context, value string) ui.Element {
	return ui.Text(c, value).FontSize(Huge(c)).Bold()
}

// Subheading 是次级标题：1.3rem + bold。
func Subheading(c *ui.Context, value string) ui.Element {
	return ui.Text(c, value).FontSize(Large(c)).Bold()
}

// Heading 是小标题：1.1rem + bold。
func Heading(c *ui.Context, value string) ui.Element {
	return ui.Text(c, value).FontSize(c.Theme().Rem(1.1)).Bold()
}

// Bold 是默认字号 + bold，用于普通内容里的强调。
func Bold(c *ui.Context, value string) ui.Element {
	return ui.Text(c, value).Bold()
}

// Default 是默认字号 1 rem
func Default(c *ui.Context, value string) ui.Element {
	return ui.Text(c, value).FontSize(Medium(c))
}

// Muted 是默认字号 + 次要文本色，用于普通说明文字。
func Muted(c *ui.Context, value string) ui.Element {
	return ui.Text(c, value).TextColor(c.Theme().TextMuted)
}

// Description 是描述文本：0.85rem + 次要文本色。
func Description(c *ui.Context, value string) ui.Element {
	return ui.Text(c, value).FontSize(Small(c)).TextColor(c.Theme().TextMuted)
}

// Meta 是元信息文本：0.8rem + 次要文本色，用于时间、计数、提示等。
func Meta(c *ui.Context, value string) ui.Element {
	return ui.Text(c, value).FontSize(MetaSize(c)).TextColor(c.Theme().TextMuted)
}

// MetaSize 返回元信息字号：0.8rem。
func MetaSize(c *ui.Context) float32 { return c.Theme().Rem(0.8) }

// Compact 是紧凑文本：0.9rem。
func Compact(c *ui.Context, value string) ui.Element {
	return ui.Text(c, value).FontSize(c.Theme().Rem(0.9))
}

// TinyText 是极小文本：0.75rem。
func TinyText(c *ui.Context, value string) ui.Element {
	return ui.Text(c, value).FontSize(Tiny(c))
}
