package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func theme() *ui.Theme {
	return ui.Untrack(func() *ui.Theme { return ui.Current().Theme() })
}

// L1 间距等级：只描述松紧，不绑定具体场景。
func GapFlush() float32   { return 0 }
func GapHair() float32    { return theme().Space(0.5) }
func GapTight() float32   { return theme().Space(1) }
func GapCompact() float32 { return theme().Space(1.5) }
func GapDefault() float32 { return theme().Space(2) }
func GapLoose() float32   { return theme().Space(3) }

// L2 间距角色：优先给具体 UI 场景使用；特殊值直接取 theme().Space。
func GapSection() float32 { return theme().Space(4) }
func GapPage() float32    { return theme().Space(6) }

func GapControl() float32 { return GapDefault() }
func GapListRow() float32 { return GapLoose() }
func GapMenu() float32    { return GapDefault() }
func GapCard() float32    { return GapSection() }

// Row 是常规横向布局：GapDefault，交叉轴居中。
func Row() ui.Element {
	return RowGap(GapDefault())
}

// RowTight 是紧凑横向布局：GapTight，交叉轴居中。
func RowTight() ui.Element {
	return RowGap(GapTight())
}

// RowLoose 是宽松横向布局：GapLoose，交叉轴居中。
func RowLoose() ui.Element {
	return RowGap(GapLoose())
}

// RowGap 是横向布局：使用指定 gap。mygo 的 Row 默认交叉轴居中。
func RowGap(gap float32) ui.Element {
	return ui.Row().Style(s.Gap(gap))
}

// WrapRow 是允许换行的横向布局：使用指定 gap。
func WrapRow(gap float32) ui.Element {
	return ui.Row().Style(s.Wrap(true), s.Gap(gap))
}

// Column 是常规纵向布局：GapDefault。
func Column() ui.Element {
	return ColumnGap(GapDefault())
}

// ColumnTight 是紧凑纵向布局：GapTight。
func ColumnTight() ui.Element {
	return ColumnGap(GapTight())
}

// ColumnLoose 是宽松纵向布局：GapLoose。
func ColumnLoose() ui.Element {
	return ColumnGap(GapLoose())
}

// ColumnGap 是纵向布局：使用指定 gap。
func ColumnGap(gap float32) ui.Element {
	return ui.Column().Style(s.Gap(gap))
}

// FlexRow 是参与父级剩余空间分配的横向布局，并允许在窄空间里收缩。
func FlexRow(gap float32) ui.Element {
	return RowGap(gap).Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
}

// FlexColumn 是参与父级剩余空间分配的纵向布局，并允许在窄空间里收缩。
func FlexColumn(gap float32) ui.Element {
	return ColumnGap(gap).Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
}

// FillRow 是填满父级宽度的横向布局。
func FillRow(gap float32) ui.Element {
	return RowGap(gap).Style(s.Width(s.Fill))
}

// FillColumn 是填满父级宽度的纵向布局。
func FillColumn(gap float32) ui.Element {
	return ColumnGap(gap).Style(s.Width(s.Fill))
}

// ScrollFill 是填满剩余空间的滚动容器，并允许在窄空间里收缩。
func ScrollFill() ui.Element {
	return ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
}
