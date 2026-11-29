package layout

import "github.com/egoist/mygo/ui"

// L1 间距等级：只描述松紧，不绑定具体场景。
func GapFlush(*ui.Context) float32     { return 0 }
func GapHair(c *ui.Context) float32    { return c.Theme().Space(0.5) }
func GapTight(c *ui.Context) float32   { return c.Theme().Space(1) }
func GapCompact(c *ui.Context) float32 { return c.Theme().Space(1.5) }
func GapDefault(c *ui.Context) float32 { return c.Theme().Space(2) }
func GapLoose(c *ui.Context) float32   { return c.Theme().Space(3) }

// L2 间距角色：优先给具体 UI 场景使用；特殊值直接取 c.Theme().Space。
func GapSection(c *ui.Context) float32 { return c.Theme().Space(4) }
func GapPage(c *ui.Context) float32    { return c.Theme().Space(6) }

func GapControl(c *ui.Context) float32 { return GapDefault(c) }
func GapListRow(c *ui.Context) float32 { return GapLoose(c) }
func GapMenu(c *ui.Context) float32    { return GapDefault(c) }
func GapCard(c *ui.Context) float32    { return GapSection(c) }

// Row 是常规横向布局：GapDefault，交叉轴居中。
func Row(c *ui.Context) ui.Element {
	return RowGap(c, GapDefault(c))
}

// RowTight 是紧凑横向布局：GapTight，交叉轴居中。
func RowTight(c *ui.Context) ui.Element {
	return RowGap(c, GapTight(c))
}

// RowLoose 是宽松横向布局：GapLoose，交叉轴居中。
func RowLoose(c *ui.Context) ui.Element {
	return RowGap(c, GapLoose(c))
}

// RowGap 是横向布局：使用指定 gap。mygo 的 Row 默认交叉轴居中。
func RowGap(c *ui.Context, gap float32) ui.Element {
	return ui.Row(c).Gap(gap)
}

// WrapRow 是允许换行的横向布局：使用指定 gap。
func WrapRow(c *ui.Context, gap float32) ui.Element {
	return ui.Row(c).Wrap().Gap(gap)
}

// Column 是常规纵向布局：GapDefault。
func Column(c *ui.Context) ui.Element {
	return ColumnGap(c, GapDefault(c))
}

// ColumnTight 是紧凑纵向布局：GapTight。
func ColumnTight(c *ui.Context) ui.Element {
	return ColumnGap(c, GapTight(c))
}

// ColumnLoose 是宽松纵向布局：GapLoose。
func ColumnLoose(c *ui.Context) ui.Element {
	return ColumnGap(c, GapLoose(c))
}

// ColumnGap 是纵向布局：使用指定 gap。
func ColumnGap(c *ui.Context, gap float32) ui.Element {
	return ui.Column(c).Gap(gap)
}

// FlexRow 是参与父级剩余空间分配的横向布局，并允许在窄空间里收缩。
func FlexRow(c *ui.Context, gap float32) ui.Element {
	return RowGap(c, gap).Grow(1).MinWidth(0).MinHeight(0)
}

// FlexColumn 是参与父级剩余空间分配的纵向布局，并允许在窄空间里收缩。
func FlexColumn(c *ui.Context, gap float32) ui.Element {
	return ColumnGap(c, gap).Grow(1).MinWidth(0).MinHeight(0)
}

// FillRow 是填满父级宽度的横向布局。
func FillRow(c *ui.Context, gap float32) ui.Element {
	return RowGap(c, gap).FillWidth()
}

// FillColumn 是填满父级宽度的纵向布局。
func FillColumn(c *ui.Context, gap float32) ui.Element {
	return ColumnGap(c, gap).FillWidth()
}

// ScrollFill 是填满剩余空间的滚动容器，并允许在窄空间里收缩。
func ScrollFill(c *ui.Context) ui.Element {
	return ui.Scroll(c).Grow(1).MinWidth(0).MinHeight(0)
}
