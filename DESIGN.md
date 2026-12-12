# OhMyGoUi Design

OhMyGoUi 是设计基础层，不是控件库。它统一“间距、排版、圆角、图标”四件事；按钮、卡片、表单、浮层等控件由原生 MyGo 控件或其他控件库提供。

默认视觉是宽松、安静、信息密度中等：留白优先于分割线，层级优先于颜色，一个区域只保留一个主要动作。

## 边界

- 只放跨 app 复用的设计基础代码：间距、排版、圆角、图标、页面骨架。
- 不新增控件。按钮、卡片、表单、浮层、表格、导航等一律用原生 MyGo 控件或其他控件库。
- 不 import 任何控件库，也不 import 任何 app 代码。
- 只依赖 `github.com/egoist/mygo/ui`、`github.com/egoist/mygo/style` 和必要的纯工具库（如 `go-humanize`）。
- 不访问网络、磁盘或应用状态，不启动 goroutine。
- 不把 GitHub 业务组件、OAuth 流程、下载任务等放进本库。

## 包与依赖

| 包 | 内容 |
| --- | --- |
| `layout` | gap、Row/Column、Spacer、Divider、滚动容器 |
| `text` | 字号层级、标题、Muted/Meta、链接、时间 |
| `style` | 圆角等语义 token |
| `svg` | 共享图标集和解析 helper |
| `page` | 页面骨架、标题和区块组合 |
| `docs` | 设计规则和归属说明 |
| `examples` | 用法示例和截图 |

`page` 是唯一允许同时 import `layout` 和 `text` 的组合包；其他包保持底层、单一职责。新增包前先和开发者确认；默认只扩展这五个包。

## 间距

一切间距用 `layout` 的预设取值，不写裸数字。需要特殊值时从当前主题的 `Space` 派生。

L1 紧密度：

| 函数 | 单位 | 用途 |
| --- | --- | --- |
| `GapFlush()` | 0 | 贴边、无缝拼接 |
| `GapHair()` | 0.5 | 图标与角标 |
| `GapTight()` | 1 | 同一语义组内部 |
| `GapCompact()` | 1.5 | 紧凑控件内部 |
| `GapDefault()` | 2 | Row / Column 默认 |
| `GapLoose()` | 3 | 列表行、卡片内部块 |

L2 角色：

| 函数 | 默认值 | 用途 |
| --- | --- | --- |
| `GapControl()` | `GapDefault()` | 控件之间 |
| `GapListRow()` | `GapLoose()` | 列表行之间 |
| `GapMenu()` | `GapDefault()` | 菜单项之间 |
| `GapCard()` | `GapSection()` | 卡片内容块之间 |
| `GapSection()` | 4 | 页面区块之间 |
| `GapPage()` | 6 | 页面大区块之间 |

`GapTight()` / `GapCompact()` 只用于同一语义组内部，不要作为页面或列表的默认间距。L2 优先引用 L1；确实独特的角色才直接从当前主题的 `Space` 取值。

间距属性统一通过 `s.Gap(...)`、`s.Padding(...)` 设置，不再使用链式 `.Gap(...)` / `.Padding(...)`。

## 排版

| 角色 | 字号 | 用法 |
| --- | --- | --- |
| `text.TinyText` | 0.75rem | 角标、极小辅助 |
| `text.Meta` | 0.8rem | 时间、计数、次要信息 |
| `text.Description` | 0.85rem | 说明文字 |
| `text.Default` | 1rem | 正文 |
| `text.Heading` | 1.1rem | 卡片 / 区块标题 |
| `text.Subheading` | 1.3rem | 次级页面标题 |
| `text.Title` | 1.6rem | 页面大标题 |
| `text.PageTitle` | 1.8rem | 一级页面标题，每页最多一个 |

- 正文用 `text.Default`；次要文字用 `text.Muted` / `text.Meta`。
- 标题层级一次只跳一级；不要用字号代替布局分区。
- 链接用 `text.Link` / `text.LinkAction`，不要手写 underline + color。
- 页面标题统一用 `text`。不要在同一页混用控件库的排版标题层级，两套比例会打架。

## 文案和时区

- 本库不注册 i18n，不内置可见文案；调用方用自己的 i18n catalog 决定语言和文案。
- `text.Time` 的 tooltip 默认使用 `time.Local`；指定时区时用 `text.FormatDateTimeZoneIn(at, loc)`。

## 页面配方

- 可滚动页面用 `page.Page` / `page.PageWidth`；填满高度的页面用 `page.PageFill` / `page.PageFillWidth`。
- 页面默认 padding 上下 4、左右 8 个 `Space` 单位；内容最大宽度 `page.BigPagesMaxWidthPx`（1240 px）。
- 页面标题用 `page.PageHeader`；页面区块用 `page.Section`。
- 页面内部再按 `layout.Row` / `layout.Column` 组织；控件用原生 MyGo 控件或其他控件库。
- 不要自己拼 ScrollView + Padding + MaxWidth；需要不同宽度时用 `PageWidth` / `PageFillWidth`。

## 圆角

| 函数 | 取值 | 用途 |
| --- | --- | --- |
| `DefaultRadius()` | 当前主题的 `Radius` | 控件、列表行、卡片 |
| `OverlayRadius()` | `Radius + 6` | dialog、hover card、flyout |
| `MediaRadius()` | `Radius - 2` | 图片、视频、媒体小控件 |
| `PillRadius()` | `999` | 标签、圆点、胶囊 |

不写 `s.Radius(12)`、`s.Radius(999)`，也不要用 `Space` 充当圆角。

## 图标

`svg` 包提供共享 SVG 和 `Parse` / `RawSvgParse`。

尺寸用 `ui.Icon(icon).Style(s.FontSize(...))`：

| n | 默认 DIP | 用途 |
| --- | ---: | --- |
| 3 | 12 | 极小 |
| 3.5 | 14 | 小 |
| 4 | 16 | 默认 |
| 5 | 20 | 大 |
| 6 | 24 | 特大 |

- 通用图标可以用原生 MyGo 的 `ui.SVG`、项目已有的图标库，或本库的 `svg`；如果使用外部图标库，保持尺寸和描边与控件库一致。
- `ohmygoui/svg` 保留项目通用图标和 GitHub 业务图标；传给控件库的图标参数时，必须显式覆盖默认图标。
- 不要手写 SVG 字符串；用 `Parse` 或 `RawSvgParse`。
- app 自己的 icon helper 不进本库。

## 主题

- 颜色用 `s.Palette`，不写死。
- 间距、字号和圆角由 helper 从当前主题派生；不要缓存 theme，不调用 `c.SetTheme`，不维护第二套全局主题。
- 宿主或控件库没有安装主题时：跟随 MyGo 默认主题。
- `style` 只是语义门面。如果控件库的圆角档位变化，优先调整 `style` 的偏移，不要在调用点写死。

## 组合规则

- 页面骨架：`page.Page` / `page.PageFill` / `page.PageHeader` / `page.Section`。
- 页面内部布局：`layout.Row` / `layout.Column` + `Gap*`。
- 两端对齐：`layout.Row().Style(s.Justify(s.SpaceBetween))` / `layout.Column().Style(s.Justify(s.SpaceBetween))`。
- 单点弹性空位：`layout.Spacer()`。
- 中间内容占满：中间元素 `.Style(s.Grow(1), s.MinWidth(0))`，不要用空 Box 代替。
- 控件：原生 MyGo 控件或其他控件库的 `Button`、`Card`、`Form`、`Overlay`、`Navigation`。
- 页面标题与正文：`text`。
- 圆角与图标：`style` / `svg`。
- 业务组件：留在 app，不进本库。

## API 约定

- 函数不接收 `*ui.Context`，返回 `ui.Element` 或 `float32`。
- 导出 API 必须有 Go doc 注释。内部实现不写解释性注释，除非是代码无法表达的坑点或外置条件。
- 不引入包级可变状态。
- 不手动调用 `Key()`；列表身份由调用方用 `ui.List` / `ui.For` 的 key 管理。
- 图标参数用 `*ui.SVG`，调用方必须能覆盖默认值。
- 不新增 IO、网络或磁盘访问。
- 不在库里打印日志。

## AI 检查清单

1. 页面骨架是否用 `page.*`，而不是自己拼 ScrollView + Padding + MaxWidth？
2. 间距是不是取自 `layout.Gap*`，而不是手写数字？
3. 字号是否来自 `text.*`，页面是否只有一个 `PageTitle`？
4. 圆角是否来自 `style.*`，没有裸写 `Radius`？
5. 图标尺寸是否用 `ui.Icon` + `s.FontSize`，和当前控件库是否一致？
6. 是否误把控件加进了 `ohmygoui`？
7. 是否在库里 import 了控件库或 app 代码？
8. 是否写死了颜色、圆角、字号或间距？
