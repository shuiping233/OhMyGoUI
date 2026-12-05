# OhMyGoUi API 参考

所有函数都接收当前 build 的 `*ui.Context`。间距、字号和圆角都来自 `c.Theme()`。本库不安装主题；宿主或控件库把主题写进 `c.Theme()` 后，本库自动跟随。

## layout

### 间距预设

```go
func GapFlush(*ui.Context) float32     // 0
func GapHair(c *ui.Context) float32    // 0.5 个 Space 单位
func GapTight(c *ui.Context) float32   // 1
func GapCompact(c *ui.Context) float32 // 1.5
func GapDefault(c *ui.Context) float32 // 2
func GapLoose(c *ui.Context) float32   // 3
```

角色预设：

```go
func GapSection(c *ui.Context) float32 // 4
func GapPage(c *ui.Context) float32    // 6
func GapControl(c *ui.Context) float32 // GapDefault
func GapListRow(c *ui.Context) float32 // GapLoose
func GapMenu(c *ui.Context) float32    // GapDefault
func GapCard(c *ui.Context) float32    // GapSection
```

### 容器

```go
func Row(c *ui.Context) ui.Element
func RowTight(c *ui.Context) ui.Element
func RowLoose(c *ui.Context) ui.Element
func RowGap(c *ui.Context, gap float32) ui.Element
func WrapRow(c *ui.Context, gap float32) ui.Element

func Column(c *ui.Context) ui.Element
func ColumnTight(c *ui.Context) ui.Element
func ColumnLoose(c *ui.Context) ui.Element
func ColumnGap(c *ui.Context, gap float32) ui.Element

func FlexRow(c *ui.Context, gap float32) ui.Element
func FlexColumn(c *ui.Context, gap float32) ui.Element
func FillRow(c *ui.Context, gap float32) ui.Element
func FillColumn(c *ui.Context, gap float32) ui.Element
func ScrollFill(c *ui.Context) ui.Element

func Divider(c *ui.Context) ui.Element
func Spacer(c *ui.Context) ui.Element
```

`Spacer` 是空的 Box，内部是 `Grow(1).MinWidth(0).MinHeight(0)`。一个空位需要弹性时用它；所有间距都要均分时用 `.Justify(ui.SpaceBetween)`；中间有内容且内容要占满时，给中间元素 `.Grow(1).MinWidth(0)`。

## text

### 字号

```go
func Tiny(c *ui.Context) float32     // 0.75rem
func Small(c *ui.Context) float32    // 0.85rem
func Medium(c *ui.Context) float32   // 1rem
func Large(c *ui.Context) float32    // 1.3rem
func Huge(c *ui.Context) float32     // 1.6rem
func MetaSize(c *ui.Context) float32 // 0.8rem
```

### 文本元素

```go
func PageTitle(c *ui.Context, value string) ui.Element
func Title(c *ui.Context, value string) ui.Element
func Subheading(c *ui.Context, value string) ui.Element
func Heading(c *ui.Context, value string) ui.Element
func Bold(c *ui.Context, value string) ui.Element
func Default(c *ui.Context, value string) ui.Element
func Muted(c *ui.Context, value string) ui.Element
func Description(c *ui.Context, value string) ui.Element
func Meta(c *ui.Context, value string) ui.Element
func Compact(c *ui.Context, value string) ui.Element
func TinyText(c *ui.Context, value string) ui.Element
```

### 链接和时间

```go
func Link(c *ui.Context, label string, url string) ui.Element
func LinkPlain(c *ui.Context, label string, onClick func()) ui.Element
func LinkAction(c *ui.Context, label string, onClick func()) ui.Element

func Time(c *ui.Context, at time.Time) ui.Element
func TimeMuted(c *ui.Context, at time.Time) ui.Element
func HumanizeTime(at time.Time) string
func FormatDateTimeZone(at time.Time) string
func FormatDateTimeZoneIn(at time.Time, loc *time.Location) string
```

`Time` 的 tooltip 默认使用 `time.Local`；指定时区用 `FormatDateTimeZoneIn`。本库不注册 i18n，文案由调用方自己的 i18n catalog 提供。

## style

```go
func DefaultRadius(c *ui.Context) float32 // c.Theme().Radius
func OverlayRadius(c *ui.Context) float32 // c.Theme().Radius + 6
func MediaRadius(c *ui.Context) float32   // c.Theme().Radius - 2
func PillRadius(c *ui.Context) float32    // 999
```

## svg

```go
func Parse(shapes string) *ui.SVG
func RawSvgParse(svg string) *ui.SVG
```

`svg` 还导出一批共享图标，例如 `Search`、`Close`、`ChevronDown`、`ChevronLeft`、`ChevronRight`、`ExternalLink`、`Info`、`Warning`、`Error`、`Success`、`Copy`、`Download`、`Play`、`Pause`、`Volume`、`Fullscreen`、`Issue`、`PullRequest`、`Repo`、`Commit`、`Branch`、`Tag`、`Comment`、`Github`。完整集合见 `svg/svg.go`。

用 MyGo 直接设置图标尺寸：

```go
ui.Icon(c, svg.Search).FontSize(c.Theme().Space(4))
```

## page

```go
const BigPagesMaxWidthPx = 1240

func Page(c *ui.Context, body func()) ui.Element
func PageWidth(c *ui.Context, maxWidth float32, body func()) ui.Element
func PageFill(c *ui.Context, body func()) ui.Element
func PageFillWidth(c *ui.Context, maxWidth float32, body func()) ui.Element
func PageHeader(c *ui.Context, title, subtitle string, actions func()) ui.Element
func Section(c *ui.Context, title, subtitle string, body func()) ui.Element
```

`Page` / `PageWidth` 可滚动；`PageFill` / `PageFillWidth` 填满剩余高度。页面默认上下 4 个 Space 单位、左右 8 个；`PageFillWidth` 用 `Margin(0, ui.Auto)` 居中内容。

## 主题与对齐

- `ui.Row` 默认 `AlignItems(ui.Center)`。
- `ui.Column` 默认 `AlignItems(ui.Stretch)`。
- `AlignSelf` 默认 `alignAuto`，继承容器的 `AlignItems`。
- `AlignItems` 影响所有子元素；`AlignSelf` 只覆盖一个子元素。
- `Stretch` 填满交叉轴；`Baseline` 在 Row 里按首行文本基线对齐，在 Column 里等同 `Start`。
- `Start` / `Center` / `End` 跟随交叉轴：Row 里是上/中/下，Column 里是左/中/右。
- `SpaceBetween` / `SpaceAround` / `SpaceEvenly` 属于 `Justify` 和 `AlignContent`，不要用在 `AlignItems` / `AlignSelf`。
- 想让首尾贴边，Row 和 Column 都可以用 `.Justify(ui.SpaceBetween)`。
