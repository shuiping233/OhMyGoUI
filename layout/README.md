# layout

统一常用布局的间距等级和伸缩容器。间距分两级：

- **L1**：只描述松紧，不绑定场景，数量少且稳定
- **L2**：描述通用 UI 角色，优先在页面和组件里使用；特殊值可以直接取 `c.Theme().Space(...)`

两者都是函数，返回当前主题下的实际间距：

```go
layout.Row(c).Gap(layout.GapDefault(c))
```

不要再在调用点写 `t.Space(layout.GapX)`，也不要把 gap 当裸数字传递。

本包的 `layout` 是流式布局。mygoui 也有一个 `layout` 包（Scaffold/TitleBar/SplitView）；同时引用时把 mygoui 的包命名为 `shell`。页面骨架不在本包，用 `ohmygoui/page`。

## 默认密度

先按宽松的一侧起步，再按语义收紧：

- 独立行、区块之间：`Row` / `Column`（默认 `GapDefault(c)`）
- 同一语义组内部（图标+文字、标题+meta、badge 组）：`GapTight(c)` / `GapCompact(c)`
- 列表行、卡片行：由组件自身负责 padding，行内用 `GapListRow(c)`
- 状态 tab / 紧凑控件：由控件自身负责 padding
- 菜单项：由菜单组件负责 padding，行内用 `GapMenu(c)`
- 小卡片 / 区块：由卡片组件负责 padding，内容用 `GapCard(c)`

`GapTight(c)` 不是默认值：多个 row 叠起来、list / select 类内容，使用 `GapDefault(c)` 或 `GapCompact(c)`；只有元素之间确实属于同一语义组时才用 tight。

## L1：松紧等级

| 函数 | 值 | 用途 |
| --- | ---: | --- |
| `GapFlush(c)` | 0 | 无间距 |
| `GapHair(c)` | 0.5 | 图标与文字等极紧间距 |
| `GapTight(c)` | 1 | 同一语义组内部，如图标+文字 |
| `GapCompact(c)` | 1.5 | 同一语义组内稍宽，或紧凑列表行内部 |
| `GapDefault(c)` | 2 | 默认 |
| `GapLoose(c)` | 3 | 宽松 |

## L2：通用 UI 角色

| 函数 | 当前值 | 用途 |
| --- | ---: | --- |
| `GapControl(c)` | `GapDefault(c)` | 一组控件内部 |
| `GapListRow(c)` | `GapLoose(c)` | 列表行内部 |
| `GapMenu(c)` | `GapDefault(c)` | 菜单项内部 |
| `GapCard(c)` | `GapSection(c)` | 卡片内容之间 |
| `GapSection(c)` | 4 | 区块之间 |
| `GapPage(c)` | 6 | 页面级大间距 |

L2 初期可以引用 L1；如果某个角色需要独立值，直接在函数里写 `c.Theme().Space(...)`，不要为了“统一”强行映射到 L1。

`8 / 10 / 12` 等更大的间距只用于弹层、toast、dialog 等组件内部，不进入通用 layout。

## 基础容器

| 函数 | 说明 |
| --- | --- |
| `Row(c)` | 常规横向布局：`GapDefault(c)` |
| `RowTight(c)` | 紧凑横向布局：`GapTight(c)` |
| `RowLoose(c)` | 宽松横向布局：`GapLoose(c)` |
| `RowGap(c, gap)` | 使用指定 gap 的横向布局 |
| `WrapRow(c, gap)` | 使用指定 gap、允许换行的横向布局 |
| `Column(c)` | 常规纵向布局：`GapDefault(c)` |
| `ColumnTight(c)` | 紧凑纵向布局：`GapTight(c)` |
| `ColumnLoose(c)` | 宽松纵向布局：`GapLoose(c)` |
| `ColumnGap(c, gap)` | 使用指定 gap 的纵向布局 |
| `Divider(c)` | 1 像素高、填满宽度的分割线，使用主题边框色 |

```go
layout.Row(c).Children(func() {
    text.Bold(c, title)
    text.Meta(c, description)
})

layout.ColumnGap(c, layout.GapSection(c)).Children(func() {
    overview(c)
    activity(c)
})
```

## 伸缩与填充

| 函数 | 说明 |
| --- | --- |
| `FlexRow(c, gap)` | 参与父级剩余空间分配、允许窄空间收缩的横向布局 |
| `FlexColumn(c, gap)` | 参与父级剩余空间分配、允许窄空间收缩的纵向布局 |
| `FillRow(c, gap)` | 填满父级宽度的横向布局 |
| `FillColumn(c, gap)` | 填满父级宽度的纵向布局 |
| `ScrollFill(c)` | 填满剩余空间、允许收缩的滚动容器 |

```go
layout.FlexRow(c, layout.GapDefault(c)).Children(...)
layout.ScrollFill(c).Children(...)
```

## Spacer

`Spacer(c)` 是一个空的弹性元素：它不画内容，只吸收 Row / Column 主轴上的剩余空间。可以理解成布局里的“海绵”。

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
layout.Row(c).Children(func() {
    text.Heading(c, "Notifications")
    layout.Spacer(c)
    ui.Button(c, "全部已读")
})
```

左边的标题保持靠左，右边的按钮被推到最右；中间有多少空余就吸多少。

### 上下两端

卡片内容 + footer、页面顶部 + 底部操作：

```go
layout.Column(c).FillHeight().Children(func() {
    header()
    layout.Spacer(c)
    footer()
})
```

`Spacer` 在 Column 里吸的是纵向空间；没有 `FillHeight` 或父级高度约束时，Column 可能先按内容收缩，海绵就没有空间可吸。

### 多个 Spacer

```go
layout.Row(c).Children(func() {
    left()
    layout.Spacer(c)
    center()
    layout.Spacer(c)
    right()
})
```

两个 Spacer 会平分空余空间。注意这不等于“center 永远精确居中”：只有左右两组宽度接近时，center 才大致在中间；要严格居中请用绝对定位或固定宽度布局。

### 和 Justify / Grow / Gap 的分工

| 需求 | 用 |
| --- | --- |
| 左边一组、右边一组 | `Spacer` |
| 所有相邻子元素之间平均分空余 | `.Justify(ui.SpaceBetween)` |
| 中间有内容，且内容要占满剩余宽度 | 中间元素 `.Grow(1).MinWidth(0)` |
| 固定间距 | `Gap*` |

- `Row` 里吸横向，`Column` 里吸纵向。
- 只在父容器有剩余空间时生效；空间不足时缩到 0，不会把布局撑破。
- `Gap` 仍然生效：`Spacer` 两侧也会保留 `Gap`。如果只想让 `Spacer` 提供唯一间隔，用 `RowGap(c, GapFlush(c))` / `ColumnGap(c, GapFlush(c))`。
- 不要用 `Spacer` 代替有内容的中间区域；那种情况让中间元素自己 `Grow(1)`。

## Padding

`layout` 不再提供 `Pad*` 预设和 `Apply`。padding 由控件或业务组件自己负责：

```go
row.Padding(t.Space(2), t.Space(3))
tab.Padding(t.Space(0.5), t.Space(2))
```

原因：`Padding` 预设需要同时表达上下/左右两个值，Go 没有参数展开，只能写成 `Apply(c, element)` 这类非链式 API；它会打断 mygo 的 fluent 风格，也让调用方无法自然继续链式设置。

页面里确实需要一次性 padding 时，直接使用 `t.Space(...)`，不要写裸数字；重复出现的组合应回到对应组件内部封装，而不是重新造一个通用 Apply。
