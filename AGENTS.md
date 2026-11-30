# OhMyGoUi 开发规则

OhMyGoUi 是 MyGo GUI 应用的共享设计基础层。它不是控件库；边界、包结构、主题和 API 约定见 [DESIGN.md](DESIGN.md)。

## 文档

- 每次修改代码、API 或行为，必须同步跟进相关 Markdown：
  - `README.md` / `DESIGN.md`
  - 对应包的 `README.md`
  - `docs/`
  - `skills/ohmygoui/SKILL.md` 和 `skills/ohmygoui/references/`
- 尤其是 skills：API 或布局规则变化时，必须更新 `SKILL.md` 和 references，不能让 agent 继续按旧 API 生成代码。
- 文档写职责边界、约定、非显而易见的坑和决策；不写行号，不复制大段代码。
- 设计规则变更先和开发者确认，再改文档和代码。

## 测试

- 每个包都有 UI tester 测试；新增 helper 至少覆盖默认值和渲染。
- 在本仓库执行 `go test ./...`。
- 截图只用于人工核对，核对完删除，不提交。

## 版本

- 用 tag 发版，不用 `v1/` 目录。
- 开发期 `v0.x`；API 稳定后发 `v1.0.0`。
- 破坏性变更优先用新的 module path `/v2` 或独立仓库，不同时维护两套。
- module path 必须保持全小写 `github.com/shuiping233/ohmygoui`。
