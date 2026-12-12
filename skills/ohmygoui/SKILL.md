---
name: ohmygoui
description: "OhMyGoUi 设计基础层：MyGo GUI 的间距、Row/Column、Spacer、排版、圆角、SVG 图标和页面骨架；控件使用原生 MyGo 控件或其他控件库。Build MyGo desktop GUI apps with the OhMyGoUi design foundation; controls come from native MyGo or another widget library."
---

# OhMyGoUi

`github.com/shuiping233/ohmygoui` 是 MyGo GUI 应用的**设计基础层**，提供间距、布局、排版、圆角、SVG 图标和页面骨架。它**不提供控件**。

## 先做选择

| 需要 | 使用 |
| --- | --- |
| 按钮、卡片、表单、菜单、对话框、tabs、表格、toast | 原生 MyGo 控件或其他控件库 |
| 间距、Row/Column、Spacer、Divider、滚动容器 | `github.com/shuiping233/ohmygoui/layout` |
| 标题、正文、Muted/Meta、链接、时间 | `github.com/shuiping233/ohmygoui/text` |
| 圆角 token | `github.com/shuiping233/ohmygoui/style` |
| SVG 图标和解析 | `github.com/shuiping233/ohmygoui/svg` |
| 页面骨架、页面标题、区块 | `github.com/shuiping233/ohmygoui/page` |
| app 专属的行和卡片 | app，不属于本库 |

不要发明 `ohmygoui.Button`、`ohmygoui.Card`、`ohmygoui.Dialog`、`ohmygoui.Input` 之类的 API。它们不存在。

## 安装

```sh
go get github.com/shuiping233/ohmygoui@latest
```

控件库按项目实际选择；本库不绑定任何控件库。

## 主题

本库不接收 `*ui.Context`，也不安装主题。

- 颜色用 `s.Palette`，跟随当前主题。
- 间距、字号和圆角由 helper 从当前主题派生；不要自己缓存 theme，也不要调用 `c.SetTheme`。

## 布局

间距是函数，不是常量。布局属性用 `s` 设置：

```go
import s "github.com/egoist/mygo/style"

layout.Row().Style(s.Gap(layout.GapDefault())).Children(func() {
    text.Bold("Title")
    layout.Spacer()
    ui.Button("Save")
})
```

- L1 松紧：`GapFlush()`、`GapHair()`、`GapTight()`、`GapCompact()`、`GapDefault()`、`GapLoose()`。
- L2 角色：`GapControl()`、`GapListRow()`、`GapMenu()`、`GapCard()`、`GapSection()`、`GapPage()`。

容器：

- `layout.Row()` / `layout.Column()` 默认使用 `GapDefault()`。
- `RowTight()`、`RowLoose()`、`RowGap()`、`WrapRow()`。
- `ColumnTight()`、`ColumnLoose()`、`ColumnGap()`。
- `FlexRow()`、`FlexColumn()`、`FillRow()`、`FillColumn()`、`ScrollFill()`、`Divider()`。

对齐默认值很重要：

- `ui.Row()` 默认 `s.Align(s.Center)`。
- `ui.Column()` 默认 `s.Align(s.Stretch)`。
- 需要子元素保持内容宽度时，用 `ui.Column().Style(s.Align(s.Start))`。
- `s.AlignSelf(...)` 可以只覆盖某一个子元素。

### Spacer

`layout.Spacer()` 是一个吸收主轴剩余空间的空元素。

```go
layout.Row().Children(func() {
    text.Heading("Notifications")
    layout.Spacer()
    ui.Button("Mark all read")
})
```

```go
layout.Column().Style(s.Height(s.Fill)).Children(func() {
    header()
    layout.Spacer()
    footer()
})
```

使用规则：

- 只有一个空位需要弹性：`Spacer()`。
- 所有子元素之间都要均分空余：`.Style(s.Justify(s.SpaceBetween))`。
- 中间有内容且内容要占满：中间元素 `.Style(s.Grow(1), s.MinWidth(0))`。
- 固定间距：`Gap*`。

不要用 `ui.Box().Style(s.Grow(1))` 充当 spacer；用 `layout.Spacer()`。

## 排版

```go
text.PageTitle("Settings")
text.Heading("Appearance")
text.Default(body)
text.Muted(description)
text.Meta("12 comments")
text.TimeMuted(updatedAt)
```

字号档位：`Tiny` 0.75rem，`Small` 0.85rem，`Meta` 0.8rem，`Default` 1rem，`Heading` 1.1rem，`Subheading` 1.3rem，`Title` 1.6rem，`PageTitle` 1.8rem。

不要在同一页混用 `ohmygoui/text` 的标题和控件库的排版标题；只选一套字号体系。

## 文案和时区

本库不注册 i18n，也不内置可见文案；所有文字由调用方传入，用自己的 i18n catalog 处理语言。

`text.Time` 的 tooltip 默认使用 `time.Local`；需要指定时区时用 `text.FormatDateTimeZoneIn(at, loc)` 生成文本，再配合自己的文本/提示控件。

## 圆角

```go
row.Style(s.Radius(style.DefaultRadius()))
panel.Style(s.Radius(style.OverlayRadius()))
image.Style(s.Radius(style.MediaRadius()))
badge.Style(s.Radius(style.PillRadius()))
```

不要硬编码 `s.Radius(12)` 或 `s.Radius(999)`。

## 图标

`svg` 导出共享的 `*ui.SVG` 和解析 helper：

```go
ui.Icon(svg.Search).Style(s.FontSize(16))
ui.Icon(svg.Close).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
```

- `svg.Parse(shapes)` 构造 24x24 Lucide 风格的图标。
- `svg.RawSvgParse(source)` 解析完整 SVG 字符串。
- 共享图标集之外的通用图标可以用原生 `ui.SVG`、项目已有的图标库，或 `svg.RawSvgParse`。
- app 自己的 icon 尺寸 helper 是 app 专属的，不要假设本库里有。

## 页面

```go
page.Page(func() {
    page.PageHeader("Settings", "Manage the app", nil)
    page.Section("Appearance", "Theme and density", func() {
        // 这里放原生 MyGo 控件或其他控件库控件
    })
})
```

- `page.Page` / `page.PageWidth`：可滚动页面，默认最大宽度 1240。
- `page.PageFill` / `page.PageFillWidth`：填满剩余高度、不滚动。
- `page.PageHeader`：标题、副标题、动作区；返回 `ui.Element`。
- `page.Section`：区块标题、说明、内容；返回 `ui.Element`。
- 页面 padding：上下 4 个 Space 单位，左右 8 个。

## 常见坑

1. 不要往 `ohmygoui` 里加控件；控件用原生 MyGo 控件或其他控件库。
2. `ui.Text` 一调用就创建并挂到父节点。不要同时创建标题的两个分支；静态分支用 `if`/`else` 只创建 `text.Bold` 或 `text.Muted` 其中一个，会变化的分支用 `ui.Show`。
3. `Column` 默认横向拉伸子元素。需要子元素保持内容宽度时，用 `.Style(s.Align(s.Start))`。
4. 不要硬编码颜色、圆角、字号或间距；用 `s.Palette`、`text.*`、`style.*`、`layout.Gap*`。
5. 如果控件库也有 `layout` 包（常见于窗口壳），同时 import 时用别名区分，例如 `shell`。
6. 只有一个空位需要弹性时，不要用 `s.Justify(s.SpaceBetween)`；用 `layout.Spacer()`。
7. 不要假设 `ohmygoui/svg` 有所有图标；缺图标时用原生 `ui.SVG`、项目已有图标库或 `svg.RawSvgParse`。

## 参考

- [API 参考](references/api.md)
- [布局模板](references/layout-patterns.md)
- [设计规则](https://github.com/shuiping233/ohmygoui/blob/main/DESIGN.md)
- [包边界](https://github.com/shuiping233/ohmygoui/blob/main/docs/component-map.md)
