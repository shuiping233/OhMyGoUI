# style

视觉 token 和样式预设。当前只收拢圆角，后续如需集中 gap、padding 等密度值，也放在这里，避免和 `layout` 的结构组合混在一起。

## 圆角

```go
row.Radius(style.DefaultRadius(c))
panel.Radius(style.OverlayRadius(c))
image.Radius(style.MediaRadius(c))
badge.Radius(style.PillRadius(c))
```

| 函数 | 取值 | 用途 |
| --- | --- | --- |
| `DefaultRadius(c)` | `c.Theme().Radius` | 控件、列表行、卡片、toast 等默认表面 |
| `OverlayRadius(c)` | `c.Theme().Radius + 6` | dialog、hover card、flyout 等浮层 |
| `MediaRadius(c)` | `c.Theme().Radius - 2` | 图片、视频、媒体缩略图和媒体小控件 |
| `PillRadius(c)` | `999` | 胶囊、圆点、圆形徽标 |

具体数值由宿主主题决定；mygoui 默认圆角基数是 10，因此对应档位是 10 / 16 / 8 / 999。换主题后自动跟随，不要把当前数值写死。

`DefaultRadius`、`OverlayRadius`、`MediaRadius` 都由 `ui.Theme.Radius` 派生；`PillRadius` 是固定值。需要默认半径的加减时直接写表达式，例如：

```go
card.Radius(style.DefaultRadius(c) + 2)
menuRow.Radius(style.DefaultRadius(c) - 2)
```

不要在业务代码里直接写 `6`、`8`、`10`、`12`、`999`，也不要用 `t.Space(...)` 充当圆角；确实不需要圆角时就不要调用 `.Radius`。
