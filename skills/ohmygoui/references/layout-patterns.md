# Layout patterns

These examples assume:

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

For widgets, use `github.com/Cyenoch/mygoui` (and its `form`, `overlay` and `navigation` packages). Import mygoui's window layout as `shell` when both layout packages are present:

```go
import (
    "github.com/shuiping233/ohmygoui/layout"
    shell "github.com/Cyenoch/mygoui/layout"
)
```

## Page skeleton

Call `theme.Apply(c)` at the view root when the app uses mygoui. It installs the theme that `c.Theme()` and all OhMyGoUi helpers read.

```go
func (m *Model) View(c *ui.Context) {
    theme.Apply(c)

    page.Page(c, func() {
        page.PageHeader(c, "Settings", "Manage appearance and downloads", nil)

        page.Section(c, "Appearance", "Theme and density", func() {
            // mygoui controls
        })

        page.Section(c, "Downloads", "Concurrent transfers and folder", func() {
            // mygoui controls
        })
    })
}
```

- `page.Page` scrolls and limits content to `page.BigPagesMaxWidthPx` (1240).
- `page.PageFill` fills the remaining height and does not scroll.
- Do not rebuild the page's `Scroll`, `Padding` and `MaxWidth` by hand.

## Card header with left and right groups

`layout.Spacer` is the flexible gap. It absorbs whatever space is left after the fixed children.

```go
func cardHeader(c *ui.Context) {
    layout.Row(c).Children(func() {
        text.Heading(c, "Repository")
        layout.Spacer(c)
        mygoui.Button(c, mygoui.ButtonOptions{Label: "Refresh"})
    })
}
```

The row keeps `GapDefault` around the spacer. If the spacer should be the only gap:

```go
layout.RowGap(c, layout.GapFlush(c)).Children(func() {
    text.Heading(c, "Repository")
    layout.Spacer(c)
    mygoui.Button(c, mygoui.ButtonOptions{Label: "Refresh"})
})
```

## Card header with a growing middle

When the middle contains a search field or another control that should fill the row, grow that content instead of inserting an empty spacer:

```go
layout.Row(c).Children(func() {
    text.Bold(c, "Search")
    ui.Column(c).Grow(1).MinWidth(0).Children(func() {
        // mygoui form field
    })
    mygoui.Button(c, mygoui.ButtonOptions{Label: "Go"})
})
```

`MinWidth(0)` lets the middle shrink instead of forcing the row wider than its parent.

## Toolbar with two groups

When every gap should share the free space, use `Justify(ui.SpaceBetween)` instead of a spacer:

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

With two children, `SpaceBetween` puts one at each edge. With more children, it distributes free space between every pair.

## Card footer

```go
layout.Row(c).Children(func() {
    text.Meta(c, "Updated 2 hours ago")
    layout.Spacer(c)
    mygoui.Button(c, mygoui.ButtonOptions{Label: "Cancel"})
    mygoui.Button(c, mygoui.ButtonOptions{Label: "Save"})
})
```

The meta text stays left, the buttons stay together on the right.

## Column with top and bottom content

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

`FillHeight` matters. Without a bounded height, the column shrinks to its content and the spacer has no free space to absorb.

## Notification row

This pattern combines content-sized text, a flexible push and a single title node.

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

- `AlignItems(ui.Start)` on the column stops the title from stretching to the metadata row's width. The tooltip then anchors to the text, not to the empty trailing space.
- `ui.Text` appends immediately. Do not create `text.Bold` and then replace it with `text.Muted`; that leaves both in the tree.
- `layout.Spacer` pushes the time to the right.

## Spacer, Justify and Grow

| Need | Use | Result |
| --- | --- | --- |
| One flexible gap | `layout.Spacer(c)` | Only that position grows |
| Every gap shares free space | `.Justify(ui.SpaceBetween)` | Equal distribution between all children |
| A content area should fill | child `.Grow(1).MinWidth(0)` | The content grows, no empty node |
| Minimum fixed separation | `layout.Gap*` / `.Gap(...)` | Constant spacing, no flexible growth |

## Alignment defaults

- `ui.Row` defaults to `AlignItems(ui.Center)`.
- `ui.Column` defaults to `AlignItems(ui.Stretch)`.
- To keep a column's children at their content width:
  ```go
  ui.Column(c).AlignItems(ui.Start)
  ```
- To override one child only:
  ```go
  ui.Text(c, "Label").AlignSelf(ui.Start)
  ```
- `Start`/`End` follow the cross axis: top/bottom in a row, left/right in a column.

## Radius and icons

```go
row.Radius(style.DefaultRadius(c))
panel.Radius(style.OverlayRadius(c))
image.Radius(style.MediaRadius(c))
badge.Radius(style.PillRadius(c))

ui.Icon(c, svg.Search).FontSize(c.Theme().Space(4))
ui.Icon(c, svg.Close).FontSize(c.Theme().Space(3.5)).TextColor(c.Theme().TextMuted)
```

Do not use bare pixel radii or `t.Space(n)` for corners.
