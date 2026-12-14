# ADR-037 原生 UI 设计 token、深色主题与可扩展样式扫描器

- Status: Proposed
- Relates: FR-064, FR-015, NFR-010, EXT-05, MOD-02, MOD-05, MOD-09, MOD-21, MOD-22, IF-010, IF-053, IF-054, IF-055, IF-056, IF-057

## 背景

Release 10 把 FR-015 的设计 token 扩展到原生界面（SwiftUI / UIKit、WinUI 3 / XAML、Jetpack Compose）：颜色 token 需要声明深色值，对比度组合需要按浅色与深色分别判定，输出格式经 EXT-05 新增 Swift 资源目录与 Swift 常量、XAML ResourceDictionary、Compose Kotlin 三种格式且由项目配置按需启用，样式扫描需要改为按文件扩展名登记扫描器并新增 `.swift`、`.xaml`、`.cs`、`.kt` 扫描器。

## 决策

- **深色值声明（MOD-21，IF-053）**：颜色 token 在自身的 `$extensions.harness.dark` 中声明深色值，支持颜色字面量（十六进制或 sRGB 对象）与 `{color.xxx}` 别名；别名颜色 token 未显式声明深色值时沿别名链继承目标 token 的深色值。非颜色 token 声明 `dark`、别名指向不存在或非颜色 token、别名成环或对比度组合引用的深色值带透明度时由 `design.Parse` 报错。`DesignToken` 新增 `Dark string` 与 `DarkValue() string`（深色值为空时回落到浅色 `Value`，满足 AC-064-1/B1）。
- **双外观对比度判定（MOD-21，IF-054，MOD-05 `ui.04`）**：`ContrastFailure` 新增 `Mode string` 字段（双方都无深色值时为空字符串，沿用原输出；任一方声明了深色值时分别按浅色 `"light"` 与深色 `"dark"` 判定）。`ui.04` 在 `Mode` 非空时于失败信息中注明“浅色”或“深色”（AC-064-2）。
- **按项目配置启用输出格式（MOD-09，IF-010）**：`harness.json` 新增 `uiFormats` 字符串数组；缺省或为空时默认为 `["css", "tailwind"]`，保持 Release 6 全部行为兼容。`harness ui build`、`ui.02` 与 `ui.03` 只按 `uiFormats` 处理声明的格式，未声明的格式不生成也不检查；`cfg.03` 校验 `uiFormats` 中每个名称均已在 `tokenfmt` 登记。
- **多文件输出格式扩展（MOD-22，IF-056，EXT-05）**：保持 `TokenFormat`（IF-056）不变，新增可选接口 `MultiFormat`（`GenerateFiles(t *design.Tokens) (map[string][]byte, error)`），并由 `tokenfmt.Files(f, t)`、`tokenfmt.Select(names)`、`tokenfmt.BuildFor(t, names)` 统一支持单文件与多文件格式：
  - `swift`：输出 `<design>/Tokens.xcassets/Contents.json`、每个颜色 token 的 `<design>/Tokens.xcassets/<PascalCaseName>.colorset/Contents.json`（含浅色默认条目与 `luminosity: dark` 深色条目）及尺寸/数值常量的 `<design>/DesignTokens.swift`。
  - `xaml`：输出 `<design>/Tokens.xaml`，包含 `ResourceDictionary.ThemeDictionaries` 下的 `Light` 与 `Dark` 两套颜色资源（`#AARRGGBB` 与 `SolidColorBrush`）以及尺寸 `x:Double` 资源。
  - `compose`：输出 `<design>/DesignTokens.kt`，包含 `DesignTokens.LightColors`、`DesignTokens.DarkColors`（`Color(0xAARRGGBB)`）与 `DesignTokens.Dimensions`（`.dp` / `.sp`）。
  - 三种格式各自作为 `EXT-05` 独立扩展子包在 `internal/tokenfmt/registry.go` 登记。`ui.03` 跳过所有已启用格式生成的文件路径（以及各格式声明的 `Output()`），确保生成的原生 token 文件本身不被扫描（AC-064-3/B2）。
- **可扩展样式扫描器登记表（MOD-21，IF-055）**：在 `design` 包新增 `Scanner` 接口（`Exts() []string`、`Scan(ext string, src []byte) []Finding`）与 `RegisterScanner(sc Scanner)`，在登记文件中一行登记一个扫描器并自动维护有序的 `StyleExts`；`Scan(ext, src)` 按扩展名分派。原有 Web 扩展名（`.css` ~ `.svelte`）作为 Web 扫描器登记，新增 `.swift`、`.xaml`、`.cs`、`.kt` 四个原生扫描器，全部复用同一套 `harness:ignore-ui` + `DEBT-n` 豁免逻辑与注释行跳过逻辑：
  - `.swift`：报告 `Color(red:/white:/hue:/.sRGB/.displayP3...)`、`UIColor(...)`/`NSColor(...)`（排除 `named:` 资源目录引用）、`Color.<颜色名>`，以及非零 `.padding(...)`、`.cornerRadius(...)`、`cornerRadius:`、`.system(size:)`、`systemFont(ofSize:)`、`spacing:` 数值字面量；`Color("...")` 与 `DesignTokens.*` 不报告。
  - `.xaml`：报告颜色属性中的 `#RGB`/`#RRGGBB`/`#AARRGGBB` 与命名颜色（排除 `Transparent`），以及 `Margin`/`Padding`/`Spacing`/`CornerRadius`/`FontSize` 中的非零数值；`{ThemeResource}`/`{StaticResource}`/`{Binding}`/`{x:Bind}` 与 `0` 不报告。
  - `.cs`：报告 `Color.FromArgb`/`ColorHelper.FromArgb`、`Colors.<颜色名>`（排除 `Transparent`），以及非零 `new Thickness(...)`、`new CornerRadius(...)`、`FontSize = ...`、`Spacing = ...`。
  - `.kt`：报告 `Color(0x...)`、`Color(red = ...)`、`Color.<颜色名>`（排除 `Transparent`/`Unspecified`），以及非零 `.dp`/`.sp` 字面量（`0.dp`/`0.sp` 与生成的 Kotlin 常量引用不报告）。

被否决的方案：

- 修改 `IF-056 TokenFormat.Generate` 返回 `map[string][]byte`：会破坏现有 `css`、`tailwind` 与外部测试契约；用可选 `MultiFormat` 接口既支持 Swift 资源目录的多文件输出又保持 `IF-056` 向后兼容。
- `harness ui build` 无视配置总是生成全部 5 种格式：会让纯 Web 项目多出 Swift/XAML/Compose 文件并违反 AC-064-1（未声明的格式不生成）与 AC-015-1/N1。
- 按语言自动推断 `uiFormats` 而不引入配置项：跨平台项目（如 React Native、Flutter 或纯文档演示仓库）可能显式需要或不需要特定输出格式，由 `harness.json` 的 `uiFormats` 显式声明更确定且满足 AC-064-1。

## 后果

- `IF-054`（`ContrastFailure` 新增 `Mode`）与 `IF-055`（`StyleExts` 由扫描器登记表维护）签名变化，由本 ADR 登记并随实现更新 `docs/architecture/interfaces.txt` 快照（`if.04`）。
- 后续新增其他原生界面文件类型的样式扫描只需在 `design` 包新增一个 `Scanner` 并在扫描器登记表中加一行，不修改 `ui.03` 或既有扫描器。
