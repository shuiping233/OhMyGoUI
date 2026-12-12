# 布局模板

以下示例假设已经引入：

```go
import (
    s "github.com/egoist/mygo/style"
    "github.com/egoist/mygo/ui"

    "github.com/shuiping233/ohmygoui/layout"
    "github.com/shuiping233/ohmygoui/page"
    "github.com/shuiping233/ohmygoui/style"
    "github.com/shuiping233/ohmygoui/svg"
    "github.com/shuiping233/ohmygoui/text"
)
```

控件使用原生 MyGo 控件或其他控件库。如果控件库也有 `layout` 包（常见于窗口壳），同时 import 时用别名区分，例如 `shell`。

## 页面骨架

主题由宿主或控件库安装；本库不安装主题。

```go
func (m *Model) View() {
    page.Page(func() {
        page.PageHeader("Settings", "Manage appearance and downloads", nil)

        page.Section("Appearance", "Theme and density", func() {
            // 原生 MyGo 控件或其他控件库控件
        })

        page.Section("Downloads", "Concurrent transfers and folder", func() {
            // 原生 MyGo 控件或其他控件库控件
        })
    })
}
```

- `page.Page` 可滚动，内容最大宽度是 `page.BigPagesMaxWidthPx`（1240）。
- `page.PageFill` 填满剩余高度，不滚动。
- 不要自己重新拼 `ScrollView`、`Padding` 和 `MaxWidth`。

## 卡片 header：左右两组

`layout.Spacer` 就是那个弹性空位。它吸收固定子元素之后剩下的空间。

```go
func cardHeader() {
    layout.Row().Children(func() {
        text.Heading("Repository")
        layout.Spacer()
        ui.Button("Refresh")
    })
}
```

Row 默认的 `GapDefault` 仍然作用在 spacer 两侧。如果想让 spacer 提供唯一间隔：

```go
layout.RowGap(layout.GapFlush()).Children(func() {
    text.Heading("Repository")
    layout.Spacer()
    ui.Button("Refresh")
})
```

## 卡片 header：中间内容占满

中间是搜索框或其他需要占满的控件时，让中间内容自己 grow，不要插入空 spacer：

```go
layout.Row().Children(func() {
    text.Bold("Search")
    ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
        // 原生 MyGo 控件或其他控件库的表单控件
    })
    ui.Button("Go")
})
```

`s.MinWidth(0)` 让中间区域可以收缩，不会反过来把 Row 撑得比父级还宽。

## 工具栏：两组内容

所有间距都要均分时，用 `s.Justify(s.SpaceBetween)`，不要用 spacer：

```go
layout.Row().Style(s.Justify(s.SpaceBetween)).Children(func() {
    layout.RowTight().Children(func() {
        text.Bold("Issues")
        ui.Badge("12")
    })
    layout.RowTight().Children(func() {
        ui.Button("Filter")
        ui.Button("New issue")
    })
})
```

只有两个子元素时，`SpaceBetween` 会把它们分别推到两端。子元素更多时，它会在每两个相邻元素之间分配空余空间。

## 卡片 footer

```go
layout.Row().Children(func() {
    text.Meta("Updated 2 hours ago")
    layout.Spacer()
    ui.Button("Cancel")
    ui.Button("Save")
})
```

左侧 meta 保持靠左，右侧按钮保持成组靠右。

## Column：顶部和底部内容

```go
layout.Column().Style(s.Height(s.Fill)).Children(func() {
    header()

    layout.Spacer()

    layout.Row().Children(func() {
        text.Meta("Connected")
        layout.Spacer()
        ui.Button("Disconnect")
    })
})
```

`s.Height(s.Fill)` 很关键。没有确定高度时，Column 会先收缩到内容高度，spacer 就没有空间可吸。

## 通知行

这个模板同时处理内容宽度、弹性推开和“标题只创建一次”。

```go
func notificationRow(repository, number, title string, unread bool) ui.Element {
    row := ui.Row().Style(
        s.Width(s.Fill), s.Align(s.Start), s.Gap(layout.GapListRow()),
    )
    row.Children(func() {
        ui.Icon(svg.Issue).Style(s.FontSize(16), s.NoShrink(true))

        ui.Column().Style(
            s.MinWidth(0), s.Align(s.Start), s.Gap(layout.GapTight()),
        ).Children(func() {
            layout.WrapRow(layout.GapCompact()).Style(s.Align(s.Center)).Children(func() {
                text.Meta(repository).Style(s.SingleLine(true), s.MaxWidth(180))
                text.Meta(number).Style(s.SingleLine(true))
            })

            var titleEl ui.Element
            if unread {
                titleEl = text.Bold(title)
            } else {
                titleEl = text.Muted(title)
            }
            titleEl.Style(s.SingleLine(true)).Tooltip(title)
        })

        layout.Spacer()
        text.Meta("2h")
    })
    return row
}
```

- Column 上的 `s.Align(s.Start)` 阻止标题被拉伸到 metadata 行的宽度。tooltip 会锚定在文字上，而不是后面的空白。
- `ui.Text` 一调用就挂节点。不要先创建 `text.Bold` 再替换成 `text.Muted`，那样两个都会留在树里；会变化的标题用 `ui.Show` 或信号绑定。
- `layout.Spacer()` 把时间推到右边。

## Spacer、Justify 和 Grow

| 需求 | 使用 | 结果 |
| --- | --- | --- |
| 一个空位需要弹性 | `layout.Spacer()` | 只有这个位置吸收空间 |
| 所有间距均分 | `.Style(s.Justify(s.SpaceBetween))` | 所有子元素之间平均分配 |
| 中间内容占满 | 子元素 `.Style(s.Grow(1), s.MinWidth(0))` | 内容自己 grow，不插入空节点 |
| 固定最小间距 | `layout.Gap*` / `s.Gap(...)` | 间距固定，不参与弹性分配 |

## 对齐默认值

- `ui.Row()` 默认 `s.Align(s.Center)`。
- `ui.Column()` 默认 `s.Align(s.Stretch)`。
- 让 Column 的子元素保持内容宽度：
  ```go
  ui.Column().Style(s.Align(s.Start))
  ```
- 只覆盖一个子元素：
  ```go
  ui.Text("Label").Style(s.AlignSelf(s.Start))
  ```
- `s.Start` / `s.End` 跟随交叉轴：Row 里是上/下，Column 里是左/右。

## 圆角和图标

```go
row.Style(s.Radius(style.DefaultRadius()))
panel.Style(s.Radius(style.OverlayRadius()))
image.Style(s.Radius(style.MediaRadius()))
badge.Style(s.Radius(style.PillRadius()))

ui.Icon(svg.Search).Style(s.FontSize(16))
ui.Icon(svg.Close).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
```

不要用裸像素圆角，也不要用 `Space` 充当圆角。
