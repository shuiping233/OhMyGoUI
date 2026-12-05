# text

统一文本层级和常用文本样式。字号函数返回 `float32`，其余函数返回 `ui.Element`。

外部 UI 层优先使用这些封装，不要重复拼 `FontSize` / `Bold` / `TextMuted`。

正文默认用 `Default`；`Description` / `Meta` 只用于辅助说明、时间、计数，不要用它们承载整段正文。

页面标题统一用本包；不要和控件库的排版标题层级混用，两套比例会打架。

| 函数 | 说明 |
| --- | --- |
| `Tiny(c)` | 极小字号：0.75rem |
| `Small(c)` | 小字号：0.85rem |
| `Medium(c)` | 默认字号：1rem |
| `Large(c)` | 大字号：1.3rem |
| `Huge(c)` | 大标题字号：1.6rem |
| `PageTitle(c, value)` | 页面级标题：1.8rem + bold |
| `Title(c, value)` | 大标题：1.6rem + bold |
| `Subheading(c, value)` | 次级标题：1.3rem + bold |
| `Heading(c, value)` | 小标题：1.1rem + bold |
| `Bold(c, value)` | 默认字号 + bold，用于普通内容里的强调 |
| `Default(c, value)` | 默认字号：1rem |
| `Muted(c, value)` | 默认字号 + 次要文本色，用于普通说明文字 |
| `Description(c, value)` | 描述文本：0.85rem + 次要文本色 |
| `Meta(c, value)` | 元信息文本：0.8rem + 次要文本色，用于时间、计数、提示等 |
| `MetaSize(c)` | 元信息字号：0.8rem |
| `Compact(c, value)` | 紧凑文本：0.9rem |
| `TinyText(c, value)` | 极小文本：0.75rem |
| `Link(c, label, url)` | 带链接样式的文本，点击后由 mygo 打开 URL |
| `LinkAction(c, label, onClick)` | 带强调色链接样式的文本，点击走应用内回调 |
| `LinkPlain(c, label, onClick)` | 普通文字色链接：hover 下划线 + 手型光标，点击走应用内回调 |
| `Time(c, at)` | 相对时间，tooltip 显示带时区的完整时间 |
| `TimeMuted(c, at)` | 时间文本的次要色版本 |
| `HumanizeTime(at)` | 相对时间字符串 |
| `FormatDateTimeZone(at)` | 本地时区下带偏移和时区名的完整时间 |
| `FormatDateTimeZoneIn(at, loc)` | 指定时区下带偏移和时区名的完整时间 |

`Time` 的 tooltip 默认使用 `time.Local`；需要指定时区时用 `FormatDateTimeZoneIn`。本库不注册 i18n，可见文案由调用方传入。

```go
text.PageTitle(c, i18n.T("settingsTitle"))
text.Title(c, issue.Title)
text.Subheading(c, "Section")
text.Meta(c, fmt.Sprintf("#%d", issue.Number))
text.TimeMuted(c, item.UpdatedAt)
text.Link(c, "Open", item.HTMLURL)
```
