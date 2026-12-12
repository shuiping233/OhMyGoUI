package text

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func theme() *ui.Theme {
	return ui.Untrack(func() *ui.Theme { return ui.Current().Theme() })
}

// Tiny 返回极小字号：0.75rem。
func Tiny() float32 { return theme().Rem(0.75) }

// Small 返回小字号：0.85rem。
func Small() float32 { return theme().Rem(0.85) }

// Medium 返回默认字号：1rem。
func Medium() float32 { return theme().Rem(1) }

// Large 返回大字号：1.3rem。
func Large() float32 { return theme().Rem(1.3) }

// Huge 返回大标题字号：1.6rem。
func Huge() float32 { return theme().Rem(1.6) }

// PageTitle 是页面级标题：1.8rem + bold。
func PageTitle(value string) ui.Element {
	return ui.Text(value).Style(s.FontSize(theme().Rem(1.8)), s.FontWeight(s.Bold))
}

// Title 是大标题：1.6rem + bold。
func Title(value string) ui.Element {
	return ui.Text(value).Style(s.FontSize(Huge()), s.FontWeight(s.Bold))
}

// Subheading 是次级标题：1.3rem + bold。
func Subheading(value string) ui.Element {
	return ui.Text(value).Style(s.FontSize(Large()), s.FontWeight(s.Bold))
}

// Heading 是小标题：1.1rem + bold。
func Heading(value string) ui.Element {
	return ui.Text(value).Style(s.FontSize(theme().Rem(1.1)), s.FontWeight(s.Bold))
}

// Bold 是默认字号 + bold，用于普通内容里的强调。
func Bold(value string) ui.Element {
	return ui.Text(value).Style(s.FontWeight(s.Bold))
}

// Default 是默认字号 1 rem
func Default(value string) ui.Element {
	return ui.Text(value).Style(s.FontSize(Medium()))
}

// Muted 是默认字号 + 次要文本色，用于普通说明文字。
func Muted(value string) ui.Element {
	return ui.Text(value).Style(s.TextColor(s.Palette.TextMuted))
}

// Description 是描述文本：0.85rem + 次要文本色。
func Description(value string) ui.Element {
	return ui.Text(value).Style(s.FontSize(Small()), s.TextColor(s.Palette.TextMuted))
}

// Meta 是元信息文本：0.8rem + 次要文本色，用于时间、计数、提示等。
func Meta(value string) ui.Element {
	return ui.Text(value).Style(s.FontSize(MetaSize()), s.TextColor(s.Palette.TextMuted))
}

// MetaSize 返回元信息字号：0.8rem。
func MetaSize() float32 { return theme().Rem(0.8) }

// Compact 是紧凑文本：0.9rem。
func Compact(value string) ui.Element {
	return ui.Text(value).Style(s.FontSize(theme().Rem(0.9)))
}

// TinyText 是极小文本：0.75rem。
func TinyText(value string) ui.Element {
	return ui.Text(value).Style(s.FontSize(Tiny()))
}
