# OhMyGoUi 开发规则

OhMyGoUi 是 MyGo GUI 应用的共享设计基础层，module 为 `github.com/shuiping233/ohmygoui`。它提供 `layout`、`text`、`style`、`svg`、`page`；控件使用 [mygoui](https://github.com/Cyenoch/mygoui)。

## 边界

- 只放跨 app 复用的设计基础代码：间距、排版、圆角、图标。
- 不新增控件。按钮、卡片、表单、浮层、表格、导航等一律用 mygoui。
- 不 import mygoui，也不 import 任何 app 代码。
- 只依赖 `github.com/egoist/mygo/ui` 和必要的纯工具库（如 `go-humanize`）。
- 不访问网络、磁盘或应用状态，不启动 goroutine。
- 不把 GitHub 业务组件、OAuth 流程、下载任务等放进本库。

## 包

```text
layout/   gap、Row/Column、Spacer、Divider、滚动容器
text/     字号层级、标题、Muted/Meta、链接、时间
style/    圆角等语义 token
svg/      共享图标集和解析 helper
page/     页面骨架、标题和区块组合
docs/     设计规则和归属说明
examples/ 用法示例和截图
```

`page` 是唯一允许同时 import `layout` 和 `text` 的组合包；其他包保持底层、单一职责。新增包前先和开发者确认；默认只扩展这五个包。

## 主题

- 所有尺寸、颜色、间距从 `c.Theme()` 读取，不写死。
- 不缓存 theme，不调用 `c.SetTheme`，不维护第二套全局主题。
- 兼容 mygoui：如果宿主调用 `theme.Apply(c)`，`c.Theme()` 会带上 mygoui 的 spacing、radius、颜色和字号，本库自动跟随。
- `style` 只是 `c.Theme()` 的语义门面，不重复 mygoui 的 `theme` 角色。

## API

- 函数第一个参数是 `*ui.Context`，返回 `ui.Element` 或 `float32`。
- 导出 API 必须有 Go doc 注释。内部实现不写解释性注释，除非是代码无法表达的坑点或外置条件。
- 不引入包级可变状态。
- 不手动调用 `Key()`；列表身份由调用方用 `ui.ListState.Key` 管理。
- 图标参数用 `*ui.SVG`，调用方必须能覆盖默认值。
- 不新增 IO、网络或磁盘访问。
- 不在库里打印日志。

## 测试

- 每个包都有 UI tester 测试；新增 helper 至少覆盖默认值和渲染。
- 在本目录执行 `go test ./...`。
- 根项目 `go test ./...` 不会覆盖嵌套 module；CI 或任务脚本要单独跑本目录。
- 截图只用于人工核对，核对完删除，不提交。

## 版本

- 用 tag 发版，不用 `v1/` 目录。
- 开发期 `v0.x`；API 稳定后发 `v1.0.0`。
- 破坏性变更优先用新的 module path `/v2` 或独立仓库，不同时维护两套。
- GitHub 仓库名可以是 `OhMyGoUI`，module path 必须保持全小写 `github.com/shuiping233/ohmygoui`。

## Skills

- `skills/ohmygoui/SKILL.md` is the agent entry point.
- When a package API changes, update the skill and `skills/ohmygoui/references/`.
- The skill must state that widgets come from mygoui and that OhMyGoUi is not a widget library.

## 文档

- 修改 API 时同步 `README.md`、`DESIGN.md` 和 `docs/`。
- 设计规则变更先和开发者确认。
- 文档写职责边界、约定、非显而易见的坑和决策，不写行号，不复制大段代码。
