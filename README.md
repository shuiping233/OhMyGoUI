# OhMyGoUi

A small design foundation for MyGo GUI apps: spacing, typography, radius tokens and SVG icons.

Module: `github.com/shuiping233/ohmygoui`

OhMyGoUi is **not** a widget library. Use [mygoui](https://github.com/Cyenoch/mygoui) for buttons, cards, forms, overlays, tables and other controls. This module only owns the pieces every MyGo app needs but mygoui does not provide.

## Packages

| Package | Contents |
| --- | --- |
| `layout` | Gap presets, Row/Column helpers, Spacer, Divider, scroll helpers |
| `text` | Type scale, headings, muted/meta text, links, time |
| `style` | Radius tokens derived from `c.Theme()` |
| `svg` | Shared SVG icon set and parse helpers |
| `page` | Page scaffolding, headers and section composition |

## Use

```go
import (
    "github.com/shuiping233/ohmygoui/layout"
    "github.com/shuiping233/ohmygoui/page"
    "github.com/shuiping233/ohmygoui/style"
    "github.com/shuiping233/ohmygoui/svg"
    "github.com/shuiping233/ohmygoui/text"
)
```

Every helper reads `c.Theme()`, so it follows whatever theme the host installs. If the app calls `theme.Apply(c)` from mygoui, spacing, radius, colors and font size follow mygoui automatically.

## Agent skills

Install the OhMyGoUi guide into your coding agent:

```sh
npx skills add shuiping233/ohmygoui
```

Non-interactive:

```sh
npx skills add shuiping233/ohmygoui --skill ohmygoui -y
```

The skill covers the design foundation, layout recipes and the boundary against mygoui. Its body is written in Chinese for auditability; the description keeps English keywords for retrieval.

## Links

- [DESIGN.md](DESIGN.md): spacing, typography, radius and icon rules.
- [AGENTS.md](AGENTS.md): development, test and version rules.
- [docs/component-map.md](docs/component-map.md): what belongs here, what belongs to mygoui, and what stays in the app.
