# OhMyGoUi

MyGo GUI 应用的轻量设计基础层：间距、排版、圆角 token、SVG 图标和页面骨架。

模块：`github.com/shuiping233/ohmygoui`

OhMyGoUi **不是控件库**。按钮、卡片、表单、浮层、表格等控件使用原生 MyGo 控件或其他控件库。本库只负责每个 MyGo app 都需要、但控件库不一定提供的设计基础能力。

## 包

| 包 | 内容 |
| --- | --- |
| `layout` | 间距预设、Row/Column、Spacer、Divider、滚动容器 |
| `text` | 字号层级、标题、Muted/Meta、链接、时间 |
| `style` | 从当前主题派生的圆角 token |
| `svg` | 共享 SVG 图标集和解析辅助函数 |
| `page` | 页面骨架、页面标题和区块组合 |

## 使用

```go
import (
    s "github.com/egoist/mygo/style"
    "github.com/egoist/mygo/ui"

    "github.com/shuiping233/ohmygoui/layout"
    "github.com/shuiping233/ohmygoui/page"
    "github.com/shuiping233/ohmygoui/style"
    "github.com/shuiping233/ohmygoui/svg"
    "github.com/shuiping233/ohmygoui/text"
)
```

所有 helper 都不接收 `*ui.Context`。颜色使用 `s.Palette`；间距、字号和圆角由 helper 从当前主题派生。本库自己不安装主题。

```go
layout.Row().Style(s.Gap(layout.GapDefault())).Children(func() {
    text.Bold("Title")
    layout.Spacer()
    ui.Button("Save")
})
```

## 文案和时区

OhMyGoUi 不注册 i18n，也不内置可见文案；页面文字由调用方用自己的 i18n catalog 提供。

`text.Time` 的 tooltip 默认使用 `time.Local`；需要固定或切换时区时用 `text.FormatDateTimeZoneIn(at, loc)` 生成文本，再配合自己的文本/提示控件。

## Agent Skills

把 OhMyGoUi 指南安装到编码 agent：

```sh
npx skills add shuiping233/ohmygoui
```

非交互安装：

```sh
npx skills add shuiping233/ohmygoui --skill ohmygoui -y
```

Skill 覆盖设计基础层、布局模板，以及和原生 MyGo 控件/其他控件库的边界。正文为中文，方便审计；`description` 保留英文关键词，方便检索。

## 链接

- [DESIGN.md](DESIGN.md)：间距、排版、圆角和图标规则。
- [AGENTS.md](AGENTS.md)：开发、测试和版本规则。
- [docs/component-map.md](docs/component-map.md)：本库、控件层和 app 各自负责什么。
