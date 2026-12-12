# 职责边界

OhMyGoUi 只放跨 app 复用的设计基础层。控件由原生 MyGo 控件或其他控件库提供，业务组件留在 app。

```text
app / feature
    │
    ├─ OhMyGoUi    layout / text / style / svg / page
    ├─ 控件层      原生 MyGo 控件或其他控件库
    └─ app         业务组件、路由、数据模型、壳组合
```

## 归属表

| 内容 | 归属 | 说明 |
| --- | --- | --- |
| Gap L1/L2、Row/Column、Divider、Spacer、滚动容器 | `ohmygoui/layout` | 本项目已迁移 |
| 字号层级、标题、Muted/Meta、链接、时间 | `ohmygoui/text` | 本项目已迁移 |
| 圆角、尺寸等语义 token | `ohmygoui/style` | 本项目已迁移 |
| SVG 图标、解析 helper | `ohmygoui/svg` | 本项目已迁移；app logo 留在 app |
| 页面骨架、标题和区块 | `ohmygoui/page` | 本项目已迁移 |
| 按钮、卡片、表单、菜单、对话框、Toast | 原生 MyGo 控件或其他控件库 | 不重复实现 |
| Tabs、Pagination、Sidebar | 原生 MyGo 控件或其他控件库 | 不重复实现 |
| Table、Tree、ListBox | 原生 MyGo 控件或其他控件库 | 不重复实现 |
| Markdown、Diff、JSON、Log 查看器 | 控件库或 app | 不重复实现 |
| ImageViewer、Sheet、Drawer、Popover | 原生 MyGo 控件或其他控件库 | 不重复实现 |
| 窗口壳 Scaffold/TitleBar/SplitView | 原生 MyGo 控件或其他控件库 | 同时 import 时用别名区分 |
| 主题 token、locale | 宿主或控件库 | 本库颜色用 `s.Palette`，间距/字号/圆角从当前主题派生 |
| GitHub issue/PR/repo/commit 行 | app `src/component` | 业务组件，不进基础库 |
| OAuth、secret、下载任务、GitHub 筛选 | app | 业务逻辑 |
| Markdown 编辑器、上传、草稿 | app | 业务逻辑 |
| 标题栏、侧栏、文档 tab、下载面板的组合 | app | 用控件原语组合 |
| 路由、页面模型、查询缓存 | app | 不属于 UI 基础层 |

## 规则

1. **不往 OhMyGoUi 加控件。** 需要按钮、卡片、表单、浮层时先用原生 MyGo 控件或其他控件库。
2. **不 import 任何控件库。** 本库颜色用 `s.Palette`，间距/字号/圆角从当前主题派生；宿主或控件库安装主题后自动跟随。
3. **通用控件缺失时**：优先在所用的控件库里补，或临时留在 app，不要复制到本库。
4. **业务组件留在 app。** GitHub 行、认证、上传、下载、筛选都不进本库。
5. **图标分两层。** 项目通用/GitHub 图标放 `ohmygoui/svg`；其他图标用原生 `ui.SVG`、项目已有图标库或 `svg.RawSvgParse`；app logo 留在 app。
6. **文字层级只选一套。** 页面标题用 `ohmygoui/text`；不要和控件库的排版标题混用。
7. **版本锁定。** 使用第三方控件库时锁精确版本，不跟 `main`；必要时 fork/patch。

## import 约定

```go
import (
    "github.com/shuiping233/ohmygoui/layout"
    "github.com/shuiping233/ohmygoui/page"
    "github.com/shuiping233/ohmygoui/style"
    "github.com/shuiping233/ohmygoui/svg"
    "github.com/shuiping233/ohmygoui/text"
)
```

- 控件库的 import 由项目决定；本库不提供也不绑定任何控件库。
- `layout`：本库的流式布局。如果控件库也有 `layout` 包（常见于窗口壳），同时 import 时用别名区分，例如 `shell`。
- 不要在 `ohmygoui` 上再包一层 `ohmygoui/button`、`ohmygoui/card` 之类的别名。
