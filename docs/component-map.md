# 职责边界

OhMyGoUi 只放跨 app 复用的设计基础层。控件由 mygoui 提供，业务组件留在 app。

```text
app / feature
    │
    ├─ OhMyGoUi   layout / text / style / svg
    ├─ mygoui     button / card / form / overlay / navigation / table / ...
    └─ app        业务组件、路由、数据模型、壳组合
```

## 归属表

| 内容 | 归属 | 说明 |
| --- | --- | --- |
| Gap L1/L2、Row/Column、Divider、滚动容器 | `ohmygoui/layout` | 本项目已迁移 |
| 字号层级、标题、Muted/Meta、链接、时间 | `ohmygoui/text` | 本项目已迁移 |
| 圆角、尺寸等语义 token | `ohmygoui/style` | 本项目已迁移 |
| SVG 图标、解析 helper | `ohmygoui/svg` | 本项目已迁移；app logo 留在 app |
| 页面骨架、标题和区块 | `ohmygoui/page` | 本项目已迁移 |
| 按钮、卡片、表单、菜单、对话框、Toast | `mygoui` | 不重复实现 |
| Tabs、DocumentTabs、Pagination、Sidebar | `mygoui/navigation`、`mygoui` | 不重复实现 |
| Table、Tree、ListBox | `mygoui/data`、`mygoui/list` | 不重复实现 |
| Markdown、Diff、JSON、Log 查看器 | `mygoui/content` | 不重复实现 |
| ImageViewer、Sheet、Drawer、Popover | `mygoui/overlay` | 不重复实现 |
| 窗口壳 Scaffold/TitleBar/SplitView | `mygoui/layout` | import 时用 `shell` 别名，和本库 `layout` 区分 |
| 主题 token、locale | `mygoui/theme`、`mygoui/locale` | 本库只读 `c.Theme()` |
| GitHub issue/PR/repo/commit 行 | app `src/component` | 业务组件，不进基础库 |
| OAuth、secret、下载任务、GitHub 筛选 | app | 业务逻辑 |
| Markdown 编辑器、上传、草稿 | app | 业务逻辑 |
| 标题栏、侧栏、文档 tab、下载面板的组合 | app | 用 mygoui 原语组合 |
| 路由、页面模型、查询缓存 | app | 不属于 UI 基础层 |

## 规则

1. **不往 OhMyGoUi 加控件。** 需要按钮、卡片、表单、浮层时先用 mygoui。
2. **不 import mygoui。** 本库只读 `c.Theme()`；宿主调用 `theme.Apply(c)` 后自动跟随。
3. **通用控件缺失时**：优先给 mygoui 提 issue/PR；在 upstream 接受前，可以临时留在 app，不要复制到本库。
4. **业务组件留在 app。** GitHub 行、认证、上传、下载、筛选都不进本库。
5. **图标分两层。** 通用图标用 `mygoicons`（和 mygoui 一致）；项目通用/GitHub 图标放 `ohmygoui/svg`；app logo 留在 app。
6. **文字层级只选一套。** 页面标题用 `ohmygoui/text`；不要和 mygoui 的 `Typography` 标题混用。
7. **版本锁定。** 采用 mygoui 时锁精确版本，不跟 `main`；它目前是 v0.3.x、单人维护，必要时 fork/patch。

## import 约定

```go
import (
    "github.com/shuiping233/ohmygoui/layout"
    "github.com/shuiping233/ohmygoui/page"
    "github.com/shuiping233/ohmygoui/style"
    "github.com/shuiping233/ohmygoui/svg"
    "github.com/shuiping233/ohmygoui/text"

    "github.com/Cyenoch/mygoui"
    shell "github.com/Cyenoch/mygoui/layout"
)
```

- `layout`：本库的流式布局。
- `shell`：mygoui 的窗口壳。
- 其他 mygoui 包按需 import，不要再包一层 `ohmygoui/button` 之类的别名。
