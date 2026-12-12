# OhMyGoUi API 参考

所有函数都不接收 `*ui.Context`。颜色用 `s.Palette`；间距、字号和圆角由 helper 从当前主题派生。本库不安装主题；宿主或控件库安装主题后自动跟随。

## layout

### 间距预设

```go
func GapFlush() float32     // 0
func GapHair() float32      // 0.5 个 Space 单位
func GapTight() float32     // 1
func GapCompact() float32   // 1.5
func GapDefault() float32   // 2
func GapLoose() float32     // 3
```

角色预设：

```go
func GapSection() float32   // 4
func GapPage() float32      // 6
func GapControl() float32   // GapDefault
func GapListRow() float32   // GapLoose
func GapMenu() float32      // GapDefault
func GapCard() float32      // GapSection
```

### 容器

```go
func Row() ui.Element
func RowTight() ui.Element
func RowLoose() ui.Element
func RowGap(gap float32) ui.Element
func WrapRow(gap float32) ui.Element

func Column() ui.Element
func ColumnTight() ui.Element
func ColumnLoose() ui.Element
func ColumnGap(gap float32) ui.Element

func FlexRow(gap float32) ui.Element
func FlexColumn(gap float32) ui.Element
func FillRow(gap float32) ui.Element
func FillColumn(gap float32) ui.Element
func ScrollFill() ui.Element

func Divider() ui.Element
func Spacer() ui.Element
```

`Spacer` 是空的 Box，内部是 `s.Grow(1), s.MinWidth(0), s.MinHeight(0)`。一个空位需要弹性时用它；所有间距都要均分时用 `.Style(s.Justify(s.SpaceBetween))`；中间有内容且内容要占满时，给中间元素 `.Style(s.Grow(1), s.MinWidth(0))`。

## text

### 字号

```go
func Tiny() float32     // 0.75rem
func Small() float32    // 0.85rem
func Medium() float32   // 1rem
func Large() float32    // 1.3rem
func Huge() float32     // 1.6rem
func MetaSize() float32 // 0.8rem
```

### 文本元素

```go
func PageTitle(value string) ui.Element
func Title(value string) ui.Element
func Subheading(value string) ui.Element
func Heading(value string) ui.Element
func Bold(value string) ui.Element
func Default(value string) ui.Element
func Muted(value string) ui.Element
func Description(value string) ui.Element
func Meta(value string) ui.Element
func Compact(value string) ui.Element
func TinyText(value string) ui.Element
```

### 链接和时间

```go
func Link(label string, url string) ui.Element
func LinkPlain(label string, onClick func()) ui.Element
func LinkAction(label string, onClick func()) ui.Element

func Time(at time.Time) ui.Element
func TimeMuted(at time.Time) ui.Element
func HumanizeTime(at time.Time) string
func FormatDateTimeZone(at time.Time) string
func FormatDateTimeZoneIn(at time.Time, loc *time.Location) string
```

`Time` 的 tooltip 默认使用 `time.Local`；指定时区用 `FormatDateTimeZoneIn`。本库不注册 i18n，文案由调用方自己的 i18n catalog 提供。

## style

```go
func DefaultRadius() float32 // 当前主题的 Radius
func OverlayRadius() float32 // Radius + 6
func MediaRadius() float32   // Radius - 2
func PillRadius() float32    // 999
```

```go
row.Style(s.Radius(style.DefaultRadius()))
```

## svg

```go
func Parse(shapes string) *ui.SVG
func RawSvgParse(svg string) *ui.SVG
```

`svg` 还导出一批共享图标，例如 `Search`、`Close`、`ChevronDown`、`ChevronLeft`、`ChevronRight`、`ExternalLink`、`Info`、`Warning`、`Error`、`Success`、`Copy`、`Download`、`Play`、`Pause`、`Volume`、`Fullscreen`、`Issue`、`PullRequest`、`Repo`、`Commit`、`Branch`、`Tag`、`Comment`、`Github`。完整集合见 `svg/svg.go`。

用 MyGo 直接设置图标尺寸：

```go
ui.Icon(svg.Search).Style(s.FontSize(16))
```

## page

```go
const BigPagesMaxWidthPx = 1240

func Page(body func()) ui.Element
func PageWidth(maxWidth float32, body func()) ui.Element
func PageFill(body func()) ui.Element
func PageFillWidth(maxWidth float32, body func()) ui.Element
func PageHeader(title, subtitle string, actions func()) ui.Element
func Section(title, subtitle string, body func()) ui.Element
```

`Page` / `PageWidth` 可滚动；`PageFill` / `PageFillWidth` 填满剩余高度。页面默认上下 4 个 Space 单位、左右 8 个；`PageFillWidth` 用 `s.Margin(0, s.AutoMargin)` 居中内容。

## 主题与对齐

- `ui.Row()` 默认 `s.Align(s.Center)`。
- `ui.Column()` 默认 `s.Align(s.Stretch)`。
- `s.AlignSelf(...)` 只覆盖一个子元素；容器的 `s.Align(...)` 影响所有子元素。
- `s.Stretch` 填满交叉轴；`s.Baseline` 在 Row 里按首行文本基线对齐，在 Column 里等同 `s.Start`。
- `s.Start` / `s.Center` / `s.End` 跟随交叉轴：Row 里是上/中/下，Column 里是左/中/右。
- `s.SpaceBetween` / `s.SpaceAround` / `s.SpaceEvenly` 属于 `s.Justify` 和 `s.AlignContent`，不要用在 `s.Align` / `s.AlignSelf`。
- 想让首尾贴边，Row 和 Column 都可以用 `.Style(s.Justify(s.SpaceBetween))`。
