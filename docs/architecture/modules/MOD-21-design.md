# MOD-21 design 详细设计

- Status: Proposed

## 职责

UI 设计规范的领域模型（FR-015，ADR-029）：解析 W3C DTCG 格式的设计 token 文件 `design/tokens.json`，解析别名，计算对比度组合的 WCAG 2.2 对比度，按行扫描样式文件与界面代码文件中的规范外样式值。本模块是叶子模块，不读文件系统，只处理传入的字节。

## 接口

### IF-053 Parse
- Module: MOD-21
- Covers: FR-015

```go
// IF-053
// TokenFile 是设计 token 文件的仓库相对路径；文件不存在时 ui 检查不运行（AC-015-1/B1）。
const TokenFile = "design/tokens.json"

// DesignToken 是解析别名后的一个设计 token。
type DesignToken struct {
	Path  string // 组名与 token 名以 . 连接，如 color.primary
	Type  string // color、dimension、fontFamily、fontWeight、number、shadow（含从组继承的 $type）
	Value string // 解析别名后的 CSS 值，如 #0a84ff、16px、0 1px 2px #00000033
}

// ContrastPair 是 $extensions.harness.contrast 中声明的一组前景与背景（TERM-031）。
type ContrastPair struct {
	Foreground, Background string // token 路径
	Large                  bool   // 大字号按 3:1 判定，否则按 4.5:1
}

type Tokens struct {
	List  []DesignToken // 按 Path 排序
	Pairs []ContrastPair
}

// TokenError 指出 token 文件中的一处错误：缺少 $value、$type 不受支持、别名引用不存在的 token、
// 别名成环、颜色或尺寸值无法解析、对比度组合引用不存在的 token 或非颜色 token。
type TokenError struct{ Path, Msg string }

// Parse 解析 token 文件。有错误时返回全部错误，Tokens 为 nil。
func Parse(data []byte) (*Tokens, []TokenError)
```

### IF-054 Contrast
- Module: MOD-21
- Covers: FR-015

```go
// IF-054
// ContrastFailure 是不满足 WCAG 2.2 AA 的对比度组合。
type ContrastFailure struct {
	Pair        ContrastPair
	Ratio, Need float64 // 实际对比度与要求（4.5 或 3）
}

// Ratio 返回两个不透明 sRGB 颜色的 WCAG 2.2 对比度。
func Ratio(fg, bg string) (float64, error)

// CheckContrast 返回 t.Pairs 中不满足 AA 的组合，按声明顺序（AC-015-3）。
func CheckContrast(t *Tokens) []ContrastFailure
```

### IF-055 Scan
- Module: MOD-21
- Covers: FR-015

```go
// IF-055
// StyleExts 是被扫描的文件扩展名（AC-015-2）。
var StyleExts = []string{".css", ".scss", ".less", ".html", ".jsx", ".tsx", ".vue", ".svelte"}

// Finding 是一处规范外样式值。
type Finding struct {
	Line int
	Kind string // color、length、arbitrary（Tailwind 任意值）
	Text string // 命中的字面量，如 #ff0000、13px、bg-[#123456]
	Debt string // 同一行 harness:ignore-ui 注释引用的 DEBT 编号；没有时为空
}

// Scan 按行扫描一个文件的内容，ext 取 StyleExts 之一，返回按行排序的规范外样式值。
func Scan(ext string, src []byte) []Finding
```

## 内部设计

- 解析：`encoding/json` 读入后递归遍历；以 `$` 开头的键是属性，其余是组或 token；含 `$value` 的对象是 token，组的 `$type` 由下层继承。支持的 `$type`：color、dimension、fontFamily、fontWeight、number、shadow；其他类型报错。
- 值：颜色接受十六进制字符串（`#rgb`、`#rrggbb`、`#rrggbbaa`）与 DTCG 颜色对象中 `colorSpace` 为 `srgb` 的形式，统一输出为小写十六进制；尺寸接受 `"16px"` 字符串与 `{"value": 16, "unit": "px"}` 对象，单位限 px、rem、em；阴影接受对象或对象数组，输出 CSS `box-shadow` 写法。
- 别名：`{color.primary}` 形式，按引用链解析为最终值，检测成环。
- 对比度：按 WCAG 2.2 的相对亮度公式计算；对比度组合中的颜色带透明度时报错，不做混色（ADR-029）。
- 扫描：逐行做词法匹配，不解析 CSS 或 JS 语法（ADR-029）。
  - 颜色：十六进制颜色、`rgb()`/`rgba()`/`hsl()`/`hsla()`/`oklch()` 等颜色函数、CSS 颜色名（在样式属性值中）。
  - 长度：`font-size`、`margin*`、`padding*`、`gap`、`row-gap`、`column-gap`、`border-radius*`、`box-shadow`、`text-shadow` 及其 camelCase 写法的值中的非零 px、rem、em、pt 长度；jsx、tsx 行内样式中这些键的非零数字。
  - Tailwind 任意值：类名中的 `前缀-[值]` 形式。
  - `0`、`transparent`、`currentColor`、`inherit`、`initial`、`unset`、`none` 与 `var(...)` 引用不算违规。
  - `harness:ignore-ui` 注释必须与命中位于同一行，注释中的第一个 DEBT 编号写入 Finding.Debt；技术债是否 Open 由规则判断。
