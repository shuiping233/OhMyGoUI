# OhMyGoUi API reference

All functions take the current build's `*ui.Context`. Spacing, type and radius values come from `c.Theme()`; when mygoui is in use, call `theme.Apply(c)` at the view root first.

## layout

### Gap presets

```go
func GapFlush(*ui.Context) float32     // 0
func GapHair(c *ui.Context) float32    // 0.5 Space units
func GapTight(c *ui.Context) float32   // 1
func GapCompact(c *ui.Context) float32 // 1.5
func GapDefault(c *ui.Context) float32 // 2
func GapLoose(c *ui.Context) float32   // 3
```

Role presets:

```go
func GapSection(c *ui.Context) float32 // 4
func GapPage(c *ui.Context) float32    // 6
func GapControl(c *ui.Context) float32 // GapDefault
func GapListRow(c *ui.Context) float32 // GapLoose
func GapMenu(c *ui.Context) float32    // GapDefault
func GapCard(c *ui.Context) float32    // GapSection
```

### Containers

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

`Spacer` is an empty Box with `Grow(1).MinWidth(0).MinHeight(0)`. Use it for one flexible gap; use `.Justify(ui.SpaceBetween)` when every gap should share free space; use `.Grow(1).MinWidth(0)` on a content child when the content itself should grow.

## text

### Scale

```go
func Tiny(c *ui.Context) float32    // 0.75rem
func Small(c *ui.Context) float32   // 0.85rem
func Medium(c *ui.Context) float32  // 1rem
func Large(c *ui.Context) float32   // 1.3rem
func Huge(c *ui.Context) float32    // 1.6rem
func MetaSize(c *ui.Context) float32 // 0.8rem
```

### Elements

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

### Links and time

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

`svg` also exports shared icon values such as `Search`, `Close`, `ChevronDown`, `ChevronLeft`, `ChevronRight`, `ExternalLink`, `Info`, `Warning`, `Error`, `Success`, `Copy`, `Download`, `Play`, `Pause`, `Volume`, `Fullscreen`, `Issue`, `PullRequest`, `Repo`, `Commit`, `Branch`, `Tag`, `Comment`, and `Github`. Read `svg/svg.go` for the complete set.

Size icons with MyGo directly:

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

`Page` and `PageWidth` scroll; `PageFill` and `PageFillWidth` fill the remaining height. Pages use 4 Space units of vertical padding and 8 of horizontal padding. `PageFillWidth` centers the content with `Margin(0, ui.Auto)`.

## Theme and alignment

- `ui.Row` defaults to `AlignItems(ui.Center)`.
- `ui.Column` defaults to `AlignItems(ui.Stretch)`.
- `AlignSelf` defaults to `alignAuto`, which inherits the container's `AlignItems`.
- `AlignItems` affects all children; `AlignSelf` overrides one child.
- `Stretch` fills the cross axis. `Baseline` aligns the first text lines in a row and behaves like `Start` in a column.
- `Start`, `Center` and `End` follow the cross axis: top/bottom in a row, left/right in a column.
- `SpaceBetween`, `SpaceAround` and `SpaceEvenly` belong to `Justify` and `AlignContent`, not `AlignItems` or `AlignSelf`.
- Use `.Justify(ui.SpaceBetween)` on either a row or a column to push the first and last child to the edges.
