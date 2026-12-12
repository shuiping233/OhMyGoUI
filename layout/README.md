# layout

统一常用布局的间距等级和伸缩容器。间距分两级：

- **L1**：只描述松紧，不绑定场景，数量少且稳定
- **L2**：描述通用 UI 角色，优先在页面和组件里使用；特殊值可以直接从当前主题取 `Space`

两者都是函数，返回当前主题下的实际间距：

```go
layout.Row().Children(func() {
    // children
})
```

不要自己把 `GapDefault()` 换成裸数字。间距、伸缩和换行都用 `s` 的属性表达。

本包的 `layout` 是流式布局。如果项目使用的控件库也有自己的 `layout` 包（常见于窗口壳），同时引用时用别名区分，例如 `shell`。页面骨架不在本包，用 `ohmygoui/page`。

## 默认密度

先按宽松的一侧起步，再按语义收紧：

- 独立行、区块之间：`Row` / `Column`（默认 `GapDefault()`）
- 同一语义组内部（图标+文字、标题+meta、badge 组）：`GapTight()` / `GapCompact()`
- 列表行、卡片行：由组件自身负责 padding，行内用 `GapListRow()`
- 状态 tab / 紧凑控件：由控件自身负责 padding
- 菜单项：由菜单组件负责 padding，行内用 `GapMenu()`
- 小卡片 / 区块：由卡片组件负责 padding，内容用 `GapCard()`

`GapTight()` 不是默认值：多个 row 叠起来、list / select 类内容，使用 `GapDefault()` 或 `GapCompact()`；只有元素之间确实属于同一语义组时才用 tight。

## L1：松紧等级

| 函数 | 值 | 用途 |
| --- | ---: | --- |
| `GapFlush()` | 0 | 无间距 |
| `GapHair()` | 0.5 | 图标与文字等极紧间距 |
| `GapTight()` | 1 | 同一语义组内部，如图标+文字 |
| `GapCompact()` | 1.5 | 同一语义组内稍宽，或紧凑列表行内部 |
| `GapDefault()` | 2 | 默认 |
| `GapLoose()` | 3 | 宽松 |

## L2：通用 UI 角色

| 函数 | 当前值 | 用途 |
| --- | ---: | --- |
| `GapControl()` | `GapDefault()` | 一组控件内部 |
| `GapListRow()` | `GapLoose()` | 列表行内部 |
| `GapMenu()` | `GapDefault()` | 菜单项内部 |
| `GapCard()` | `GapSection()` | 卡片内容之间 |
| `GapSection()` | 4 | 区块之间 |
| `GapPage()` | 6 | 页面级大间距 |

L2 初期可以引用 L1；如果某个角色需要独立值，直接在函数里从当前主题取 `Space`，不要为了“统一”强行映射到 L1。

`8 / 10 / 12` 等更大的间距只用于弹层、toast、dialog 等组件内部，不进入通用 layout。

## 基础容器

| 函数 | 说明 |
| --- | --- |
| `Row()` | 常规横向布局：`GapDefault()` |
| `RowTight()` | 紧凑横向布局：`GapTight()` |
| `RowLoose()` | 宽松横向布局：`GapLoose()` |
| `RowGap(gap)` | 使用指定 gap 的横向布局 |
| `WrapRow(gap)` | 使用指定 gap、允许换行的横向布局 |
| `Column()` | 常规纵向布局：`GapDefault()` |
| `ColumnTight()` | 紧凑纵向布局：`GapTight()` |
| `ColumnLoose()` | 宽松纵向布局：`GapLoose()` |
| `ColumnGap(gap)` | 使用指定 gap 的纵向布局 |
| `Divider()` | 1 像素高、填满宽度的分割线，使用主题边框色 |

```go
layout.Row().Children(func() {
    text.Bold(title)
    text.Meta(description)
})

layout.ColumnGap(layout.GapSection()).Children(func() {
    overview()
    activity()
})
```

## 伸缩与填充

| 函数 | 说明 |
| --- | --- |
| `FlexRow(gap)` | 参与父级剩余空间分配、允许窄空间收缩的横向布局 |
| `FlexColumn(gap)` | 参与父级剩余空间分配、允许窄空间收缩的纵向布局 |
| `FillRow(gap)` | 填满父级宽度的横向布局 |
| `FillColumn(gap)` | 填满父级宽度的纵向布局 |
| `ScrollFill()` | 填满剩余空间、允许收缩的滚动容器 |

```go
layout.FlexRow(layout.GapDefault()).Children(...)
layout.ScrollFill().Children(...)
```

## Spacer

`Spacer()` 是一个空的弹性元素：它不画内容，只吸收 Row / Column 主轴上的剩余空间。可以理解成布局里的“海绵”。

```text
左右推开：[ 左组 ][        Spacer        ][ 右组 ]

上下推开：
┌──────────────┐
│ header       │
│              │
│   Spacer     │
│              │
│ footer       │
└──────────────┘
```

### 左右两端

卡片 header、工具栏、列表行最常见：

```go
layout.Row().Children(func() {
    text.Heading("Notifications")
    layout.Spacer()
    ui.Button("全部已读")
})
```

左边的标题保持靠左，右边的按钮被推到最右；中间有多少空余就吸多少。

### 上下两端

卡片内容 + footer、页面顶部 + 底部操作：

```go
layout.Column().Style(s.Height(s.Fill)).Children(func() {
    header()
    layout.Spacer()
    footer()
})
```

`Spacer` 在 Column 里吸的是纵向空间；没有 `s.Height(s.Fill)` 或父级高度约束时，Column 可能先按内容收缩，海绵就没有空间可吸。

### 多个 Spacer

```go
layout.Row().Children(func() {
    left()
    layout.Spacer()
    center()
    layout.Spacer()
    right()
})
```

两个 Spacer 会平分空余空间。注意这不等于“center 永远精确居中”：只有左右两组宽度接近时，center 才大致在中间；要严格居中请用固定宽度布局。

### 和 Justify / Grow / Gap 的分工

| 需求 | 用 |
| --- | --- |
| 左边一组、右边一组 | `Spacer()` |
| 所有相邻子元素之间平均分空余 | `s.Justify(s.SpaceBetween)` |
| 中间有内容，且内容要占满剩余宽度 | 中间元素 `.Style(s.Grow(1), s.MinWidth(0))` |
| 固定间距 | `Gap*` |

- `Row` 里吸横向，`Column` 里吸纵向。
- 只在父容器有剩余空间时生效；空间不足时缩到 0，不会把布局撑破。
- `Gap` 仍然生效：`Spacer` 两侧也会保留 `Gap`。如果只想让 `Spacer` 提供唯一间隔，用 `RowGap(GapFlush())` / `ColumnGap(GapFlush())`。
- 不要用 `Spacer` 代替有内容的中间区域；那种情况让中间元素自己 `s.Grow(1)`。

## Padding

`layout` 不再提供 `Pad*` 预设和 `Apply`。padding 由控件或业务组件自己负责：`Padding` 预设需要同时表达上下/左右两个值，Go 没有参数展开，只能写成 `Apply(element)` 这类非链式 API；它会打断 mygo 的样式组合，也让调用方无法自然继续设置。

页面里确实需要一次性 padding 时，从当前主题取 `Space`，不要写裸数字：

```go
func space(n float32) float32 {
    return ui.Untrack(func() *ui.Theme { return ui.Current().Theme() }).Space(n)
}

row.Style(s.Padding(space(2), space(3)))
tab.Style(s.Padding(space(0.5), space(2)))
```

重复出现的组合应回到对应组件内部封装，而不是重新造一个通用 Apply。
