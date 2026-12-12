# page

页面骨架和区块组合。它只负责页面级布局，不包含业务控件；按钮、卡片、表单等仍用原生 MyGo 控件或其他控件库。

```go
import "github.com/shuiping233/ohmygoui/page"
```

| 函数 | 说明 |
| --- | --- |
| `Page(body)` | 可滚动页面，内容最大宽度 `BigPagesMaxWidthPx` |
| `PageWidth(maxWidth, body)` | 可滚动页面，指定最大宽度 |
| `PageFill(body)` | 填满剩余高度、不滚动的页面 |
| `PageFillWidth(maxWidth, body)` | 填满高度、限宽居中的页面 |
| `PageHeader(title, subtitle, actions)` | 页面标题、副标题和右侧动作 |
| `Section(title, subtitle, body)` | 页面区块标题、说明和内容 |

`PageHeader` / `Section` 返回 `ui.Element`，可以继续 `.Style(...)`，也可以直接当语句调用。

默认密度：

- 页面 padding：上下 4、左右 8 个 `Space` 单位
- 页面大区块之间：`GapPage`
- `PageFillWidth` 内部：`GapLoose`
- `PageHeader`：标题与副标题 `GapTight`，动作区 `GapDefault`

`BigPagesMaxWidthPx` 是默认内容宽度，当前为 1240 px。需要更窄的阅读页时用 `PageWidth` / `PageFillWidth`。

```go
page.PageFill(func() {
    page.PageHeader("Settings", "Manage the app", nil)
    page.Section("Appearance", "Theme and density", func() {
        // controls
    })
})
```
