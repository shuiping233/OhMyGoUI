---
name: ohmygoui
description: Build MyGo desktop GUI apps with the OhMyGoUi design foundation, including spacing, Row/Column layout, Spacer, typography, radius tokens, SVG icons and page scaffolding. Use mygoui for widgets.
---

# OhMyGoUi

`github.com/shuiping233/ohmygoui` is a **design foundation** for MyGo GUI apps. It provides spacing, layout, typography, radius tokens, SVG icons and page scaffolding. It does **not** provide widgets.

## First decision

| Need | Use |
| --- | --- |
| Button, card, form, menu, dialog, tabs, table, toast | `github.com/Cyenoch/mygoui` |
| Gap, Row/Column, Spacer, Divider, scroll helpers | `github.com/shuiping233/ohmygoui/layout` |
| Heading, body, muted/meta text, links, time | `github.com/shuiping233/ohmygoui/text` |
| Radius tokens | `github.com/shuiping233/ohmygoui/style` |
| SVG icons and parsing | `github.com/shuiping233/ohmygoui/svg` |
| Page shell, header, section | `github.com/shuiping233/ohmygoui/page` |
| App-specific rows and cards | the app, not this module |

Do not invent `ohmygoui.Button`, `ohmygoui.Card`, `ohmygoui.Dialog`, `ohmygoui.Input`, or similar. They do not exist.

## Install

```sh
go get github.com/shuiping233/ohmygoui@latest
go get github.com/Cyenoch/mygoui@latest   # when you need widgets
```

## Theme

Every helper reads `c.Theme()`. If the app uses mygoui, call `theme.Apply(c)` at the view root before building children:

```go
func (m *Model) View(c *ui.Context) {
    theme.Apply(c)
    page.Page(c, func() {
        // ...
    })
}
```

Without mygoui, MyGo's default theme works unchanged.

## Layout

Gaps are functions, not constants:

```go
layout.Row(c).Gap(layout.GapDefault(c))
```

- L1 tightness: `GapFlush`, `GapHair`, `GapTight`, `GapCompact`, `GapDefault`, `GapLoose`.
- L2 roles: `GapControl`, `GapListRow`, `GapMenu`, `GapCard`, `GapSection`, `GapPage`.

Containers:

- `layout.Row` and `layout.Column` default to `GapDefault`.
- `RowTight`, `RowLoose`, `RowGap`, `WrapRow`.
- `ColumnTight`, `ColumnLoose`, `ColumnGap`.
- `FlexRow`, `FlexColumn`, `FillRow`, `FillColumn`, `ScrollFill`, `Divider`.

Important alignment defaults:

- `ui.Row` defaults to `AlignItems(ui.Center)`.
- `ui.Column` defaults to `AlignItems(ui.Stretch)`.
- Use `ui.Column(c).AlignItems(ui.Start)` when each child should be content-sized.
- `AlignSelf` overrides the container for one child.

### Spacer

`layout.Spacer(c)` is an empty element that absorbs free space on the main axis.

```go
layout.Row(c).Children(func() {
    text.Heading(c, "Notifications")
    layout.Spacer(c)
    ui.Button(c, "Mark all read")
})
```

```go
layout.Column(c).FillHeight().Children(func() {
    header()
    layout.Spacer(c)
    footer()
})
```

Use:

- `Spacer` for one flexible gap;
- `.Justify(ui.SpaceBetween)` when every gap should share the free space;
- `.Grow(1).MinWidth(0)` on a content child when the content itself should fill;
- `Gap*` for fixed spacing.

Do not write `ui.Box(c).Grow(1)` for a spacer; use `layout.Spacer(c)`.

## Text

```go
text.PageTitle(c, "Settings")
text.Heading(c, "Appearance")
text.Default(c, body)
text.Muted(c, description)
text.Meta(c, "12 comments")
text.TimeMuted(c, updatedAt)
```

Scale: `Tiny` 0.75rem, `Small` 0.85rem, `Meta` 0.8rem, `Default` 1rem, `Heading` 1.1rem, `Subheading` 1.3rem, `Title` 1.6rem, `PageTitle` 1.8rem.

Do not mix `ohmygoui/text` headings with `mygoui.Typography` headings on the same page; choose one type scale.

## Radius

```go
row.Radius(style.DefaultRadius(c))
panel.Radius(style.OverlayRadius(c))
image.Radius(style.MediaRadius(c))
badge.Radius(style.PillRadius(c))
```

Do not hardcode `Radius(12)` or `Radius(999)`.

## Icons

`svg` exports shared `*ui.SVG` values and helpers:

```go
ui.Icon(c, svg.Search).FontSize(c.Theme().Space(4))
ui.Icon(c, svg.Close).FontSize(c.Theme().Space(3.5)).TextColor(c.Theme().TextMuted)
```

- `svg.Parse(shapes)` builds a 24x24 Lucide-style icon.
- `svg.RawSvgParse(source)` parses a full SVG string.
- For generic icons beyond the shared set, use `mygoicons`, the Lucide set used by mygoui.
- The app's own icon sizing helpers are app-specific; do not assume they exist in this module.

## Pages

```go
page.Page(c, func() {
    page.PageHeader(c, "Settings", "Manage the app", nil)
    page.Section(c, "Appearance", "Theme and density", func() {
        // controls from mygoui
    })
})
```

- `page.Page` and `page.PageWidth`: scrolling page, default max width 1240.
- `page.PageFill` and `page.PageFillWidth`: non-scrolling page.
- `page.PageHeader`: title, subtitle, actions; returns `ui.Element`.
- `page.Section`: section title, description, body; returns `ui.Element`.
- Page padding is 4 units vertical and 8 units horizontal.

## Common pitfalls

1. Do not add widgets to `ohmygoui`; use mygoui.
2. `ui.Text` creates and appends a node immediately. Do not create both branches of a title: choose `text.Bold` or `text.Muted` with `if`/`else`.
3. `Column` stretches children horizontally by default. Use `AlignItems(ui.Start)` when a child should keep its content width.
4. Do not hardcode colors, radii, font sizes or spacing. Use `c.Theme()`, `text.*`, `style.*` and `layout.Gap*`.
5. `layout` and `mygoui/layout` both exist. Alias mygoui's package as `shell` when importing both.
6. Do not use `Justify(ui.SpaceBetween)` when only one gap should flex; use `layout.Spacer(c)`.
7. Do not assume every icon exists in `ohmygoui/svg`; fall back to `mygoicons`.

## References

- [API reference](references/api.md)
- [Layout patterns](references/layout-patterns.md)
- [Design rules](https://github.com/shuiping233/ohmygoui/blob/main/DESIGN.md)
- [Package boundaries](https://github.com/shuiping233/ohmygoui/blob/main/docs/component-map.md)
