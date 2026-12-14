# MOD-22 tokenfmt 详细设计

- Status: Proposed

## 职责

由设计 token 生成各种 token 输出格式的主题文件（FR-015，TERM-032）。每种格式一个子包，在 `registry.go` 中登记一行；新增格式只加子包与登记行（EXT-05，NFR-010）。

## 接口

### IF-056 TokenFormat
- Module: MOD-22
- Covers: FR-015, NFR-010

```go
// IF-056
type TokenFormat interface {
	Name() string   // 如 css、tailwind
	Output() string // 生成文件的仓库相对路径，如 design/tokens.css
	// Generate 生成文件内容；相同输入的输出逐字节相同。
	Generate(t *design.Tokens) ([]byte, error)
}

// Register 登记输出格式，名称或输出路径重复时 panic。
func Register(f TokenFormat)

// All 返回全部输出格式，按 Name 排序。
func All() []TokenFormat

// Build 用全部输出格式生成文件，返回输出路径到内容的映射。
func Build(t *design.Tokens) (map[string][]byte, error)
```

## 内置输出格式

| 名称 | 输出 | 内容 |
|---|---|---|
| css | `design/tokens.css` | `:root { --<路径以 - 连接>: <值>; }`，如 `--color-primary: #0a84ff;` |
| tailwind | `design/tailwind.theme.js` | `module.exports = { colors: {...}, spacing: {...}, ... }`，供 Tailwind 配置的 `theme.extend` 引用 |

- 两种格式都写解析别名后的值（AC-015-1/B2），文件首行注明由 harness ui build 生成、不要手改。
- Tailwind 的主题键按 token 类型与顶层组名确定：color → colors，shadow → boxShadow，fontFamily → fontFamily，fontWeight → fontWeight；dimension 按顶层组名 spacing → spacing、radius → borderRadius、font-size → fontSize，其他顶层组的 dimension 不写入 Tailwind 主题（ADR-029）。
- css 格式先实现并确定 IF-056；tailwind 格式作为 NFR-010 的示例扩展，提交只涉及 tailwind 子包与 tokenfmt 的注册表文件（AC-N010-1）。

## Release 10 多文件与原生格式（FR-064，ADR-037）

- 保持 IF-056 `TokenFormat` 不变，新增可选接口 `MultiFormat`（`GenerateFiles(t *design.Tokens) (map[string][]byte, error)`），供需产出多个文件的格式（如 Swift 资源目录）实现。
- 提供 `DefaultFormats = []string{"css", "tailwind"}`、`Files(f TokenFormat, t *design.Tokens)`、`Select(names []string)`（为空时取默认格式，未知格式名返回错误）与 `BuildFor(t *design.Tokens, names []string)`。
- 经 EXT-05 新增三种格式，均在 `registry.go` 登记：
  - `swift`：产出 `<design>/Tokens.xcassets/Contents.json`、每个颜色的 `<design>/Tokens.xcassets/<PascalCase>.colorset/Contents.json`（含浅色与深色外观）与尺寸常量 `<design>/DesignTokens.swift`。
  - `xaml`：产出 `<design>/Tokens.xaml`（`ResourceDictionary` 的 `ThemeDictionaries` 含 `Light` 与 `Dark` 颜色，另含尺寸 `x:Double` 资源）。
  - `compose`：产出 `<design>/DesignTokens.kt`（`DesignTokens.LightColors`、`DesignTokens.DarkColors` 与 `DesignTokens.Dimensions`）。
