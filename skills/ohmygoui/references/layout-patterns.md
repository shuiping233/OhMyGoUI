# 布局模板

以下示例假设已经引入：

```go
import (
    "github.com/egoist/mygo/ui"

    "github.com/Cyenoch/mygoui"
    "github.com/Cyenoch/mygoui/theme"

    "github.com/shuiping233/ohmygoui/layout"
    "github.com/shuiping233/ohmygoui/page"
    "github.com/shuiping233/ohmygoui/style"
    "github.com/shuiping233/ohmygoui/svg"
    "github.com/shuiping233/ohmygoui/text"
)
```

控件使用 `github.com/Cyenoch/mygoui`（以及它的 `form`、`overlay`、`navigation` 等包）。两个 layout 包同时出现时，把 mygoui 的包命名为 `shell`：

```go
import (
    "github.com/shuiping233/ohmygoui/layout"
    shell "github.com/Cyenoch/mygoui/layout"
)
```

## 页面骨架

app 使用 mygoui 时，在 view root 调用 `theme.Apply(c)`。它安装的主题会被 `c.Theme()` 和所有 OhMyGoUi helper 读取。

```go
func (m *Model) View(c *ui.Context) {
    theme.Apply(c)

    page.Page(c, func() {
        page.PageHeader(c, "Settings", "Manage appearance and downloads", nil)

        page.Section(c, "Appearance", "Theme and density", func() {
            // mygoui 控件
        })

        page.Section(c, "Downloads", "Concurrent transfers and folder", func() {
            // mygoui 控件
        })
    })
}
```

- `page.Page` 可滚动，内容最大宽度是 `page.BigPagesMaxWidthPx`（1240）。
- `page.PageFill` 填满剩余高度，不滚动。
- 不要自己重新拼 `Scroll`、`Padding` 和 `MaxWidth`。

## 卡片 header：左右两组

`layout.Spacer` 就是那个弹性空位。它吸收固定子元素之后剩下的空间。

```go
func cardHeader(c *ui.Context) {
    layout.Row(c).Children(func() {
        text.Heading(c, "Repository")
        layout.Spacer(c)
        mygoui.Button(c, mygoui.ButtonOptions{Label: "Refresh"})
    })
}
```

Row 默认的 `GapDefault` 仍然作用在 spacer 两侧。如果想让 spacer 提供唯一间隔：

```go
layout.RowGap(c, layout.GapFlush(c)).Children(func() {
    text.Heading(c, "Repository")
    layout.Spacer(c)
    mygoui.Button(c, mygoui.ButtonOptions{Label: "Refresh"})
})
```

## 卡片 header：中间内容占满

中间是搜索框或其他需要占满的控件时，让中间内容自己 grow，不要插入空 spacer：

```go
layout.Row(c).Children(func() {
    text.Bold(c, "Search")
    ui.Column(c).Grow(1).MinWidth(0).Children(func() {
        // mygoui 表单控件
    })
    mygoui.Button(c, mygoui.ButtonOptions{Label: "Go"})
})
```

`MinWidth(0)` 让中间区域可以收缩，不会反过来把 Row 撑得比父级还宽。

## 工具栏：两组内容

所有间距都要均分时，用 `Justify(ui.SpaceBetween)`，不要用 spacer：

```go
layout.Row(c).Justify(ui.SpaceBetween).Children(func() {
    layout.RowTight(c).Children(func() {
        text.Bold(c, "Issues")
        ui.Badge(c, "12")
    })
    layout.RowTight(c).Children(func() {
        mygoui.Button(c, mygoui.ButtonOptions{Label: "Filter"})
        mygoui.Button(c, mygoui.ButtonOptions{Label: "New issue"})
    })
})
```

只有两个子元素时，`SpaceBetween` 会把它们分别推到两端。子元素更多时，它会在每两个相邻元素之间分配空余空间。

## 卡片 footer

```go
layout.Row(c).Children(func() {
    text.Meta(c, "Updated 2 hours ago")
    layout.Spacer(c)
    mygoui.Button(c, mygoui.ButtonOptions{Label: "Cancel"})
    mygoui.Button(c, mygoui.ButtonOptions{Label: "Save"})
})
```

左侧 meta 保持靠左，右侧按钮保持成组靠右。

## Column：顶部和底部内容

```go
layout.Column(c).FillHeight().Children(func() {
    header()

    layout.Spacer(c)

    layout.Row(c).Children(func() {
        text.Meta(c, "Connected")
        layout.Spacer(c)
        mygoui.Button(c, mygoui.ButtonOptions{Label: "Disconnect"})
    })
})
```

`FillHeight` 很关键。没有确定高度时，Column 会先收缩到内容高度，spacer 就没有空间可吸。

## 通知行

这个模板同时处理内容宽度、弹性推开和“标题只创建一次”。

```go
func notificationRow(c *ui.Context, repository, number, title string, unread bool) ui.Element {
    row := ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(layout.GapListRow(c))
    row.Children(func() {
        ui.Icon(c, svg.Issue).FontSize(c.Theme().Space(4)).Shrink(0)

        ui.Column(c).MinWidth(0).AlignItems(ui.Start).Gap(layout.GapTight(c)).Children(func() {
            layout.WrapRow(c, layout.GapCompact(c)).AlignItems(ui.Center).Children(func() {
                text.Meta(c, repository).SingleLine().MaxWidth(c.Theme().Space(45))
                text.Meta(c, number).SingleLine()
            })

            var titleEl ui.Element
            if unread {
                titleEl = text.Bold(c, title)
            } else {
                titleEl = text.Muted(c, title)
            }
            titleEl.SingleLine().Tooltip(title)
        })

        layout.Spacer(c)
        text.Meta(c, "2h")
    })
    return row
}
```

- Column 上的 `AlignItems(ui.Start)` 阻止标题被拉伸到 metadata 行的宽度。tooltip 会锚定在文字上，而不是后面的空白。
- `ui.Text` 一调用就挂节点。不要先创建 `text.Bold` 再替换成 `text.Muted`，那样两个都会留在树里。
- `layout.Spacer` 把时间推到右边。

## Spacer、Justify 和 Grow

| 需求 | 使用 | 结果 |
| --- | --- | --- |
| 一个空位需要弹性 | `layout.Spacer(c)` | 只有这个位置吸收空间 |
| 所有间距均分 | `.Justify(ui.SpaceBetween)` | 所有子元素之间平均分配 |
| 中间内容占满 | 子元素 `.Grow(1).MinWidth(0)` | 内容自己 grow，不插入空节点 |
| 固定最小间距 | `layout.Gap*` / `.Gap(...)` | 间距固定，不参与弹性分配 |

## 对齐默认值

- `ui.Row` 默认 `AlignItems(ui.Center)`。
- `ui.Column` 默认 `AlignItems(ui.Stretch)`。
- 让 Column 的子元素保持内容宽度：
  ```go
  ui.Column(c).AlignItems(ui.Start)
  ```
- 只覆盖一个子元素：
  ```go
  ui.Text(c, "Label").AlignSelf(ui.Start)
  ```
- `Start` / `End` 跟随交叉轴：Row 里是上/下，Column 里是左/右。

## 圆角和图标

```go
row.Radius(style.DefaultRadius(c))
panel.Radius(style.OverlayRadius(c))
image.Radius(style.MediaRadius(c))
badge.Radius(style.PillRadius(c))

ui.Icon(c, svg.Search).FontSize(c.Theme().Space(4))
ui.Icon(c, svg.Close).FontSize(c.Theme().Space(3.5)).TextColor(c.Theme().TextMuted)
```

不要用裸像素圆角，也不要用 `t.Space(n)` 充当圆角。
