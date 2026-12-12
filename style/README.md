# style

视觉 token 和样式预设。当前只收拢圆角，后续如需集中 gap、padding 等密度值，也放在这里，避免和 `layout` 的结构组合混在一起。

圆角函数不接收 `*ui.Context`，内部读取当前主题的 `Radius`。

## 圆角

```go
import s "github.com/egoist/mygo/style"

row.Style(s.Radius(style.DefaultRadius()))
panel.Style(s.Radius(style.OverlayRadius()))
image.Style(s.Radius(style.MediaRadius()))
badge.Style(s.Radius(style.PillRadius()))
```

| 函数 | 取值 | 用途 |
| --- | --- | --- |
| `DefaultRadius()` | 当前主题的 `Radius` | 控件、列表行、卡片、toast 等默认表面 |
| `OverlayRadius()` | `Radius + 6` | dialog、hover card、flyout 等浮层 |
| `MediaRadius()` | `Radius - 2` | 图片、视频、媒体缩略图和媒体小控件 |
| `PillRadius()` | `999` | 胶囊、圆点、圆形徽标 |

具体数值由宿主主题决定；例如圆角基数为 10 时，对应档位是 10 / 16 / 8 / 999。不要在业务代码里写死这些数值。

`DefaultRadius`、`OverlayRadius`、`MediaRadius` 都由 `ui.Theme.Radius` 派生；`PillRadius` 是固定值。需要默认半径的加减时直接写表达式，例如：

```go
card.Style(s.Radius(style.DefaultRadius() + 2))
menuRow.Style(s.Radius(style.DefaultRadius() - 2))
```

不要在业务代码里直接写 `6`、`8`、`10`、`12`、`999`，也不要用 `t.Space(...)` 充当圆角；确实不需要圆角时就不要设置 `s.Radius`。
