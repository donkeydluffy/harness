# ADR-029 设计 token 解析、生成与 UI 检查

- Status: Proposed
- Relates: FR-015, NFR-010, MOD-02, MOD-05, MOD-13, MOD-21, MOD-22, EXT-05, IF-053, IF-054, IF-055, IF-056, IF-057, IF-058, harness.json

## 背景

Release 6 实现 FR-015：设计 token 以 W3C DTCG 格式存放于 `design/tokens.json`，harness ui build 生成 CSS 变量与 Tailwind 主题，harness check ui 检查规范外样式与对比度。harness 只用标准库与 ADR-003 登记的依赖，要检查的文件横跨 CSS、SCSS、LESS 与多种界面框架。NFR-010 要求新增 token 输出格式时不改 token 解析与 UI 检查规则。

## 决策

- 模块：token 解析、对比度与样式扫描放在叶子模块 design（MOD-21，`internal/design/**`）；输出格式放在 tokenfmt（MOD-22，`internal/tokenfmt/**`），每种格式一个子包，`registry.go` 登记，结构与 adapter 的注册表相同。ui 规则在 builtin（MOD-05），依赖 design 与 tokenfmt；EXT-05 的封闭模块是 MOD-05 与 MOD-21。
- 生成文件：harness ui build 写入全部输出格式的文件。ui 规则在内存中重新生成并与文件比较，不一致时报告（ui.02）；不把它们加入 harness init 的 cfg.02 生成文件，因为内容来自项目自己的 token 而不是模板。
- 规则：ui.01 token 文件合法，ui.02 生成文件与 token 一致，ui.03 规范外样式，ui.04 对比度。`design/tokens.json` 不存在时四条规则都不报告。
- 扫描范围：按 harness.json 的 sourcePaths 选文件（未配置时遍历项目并跳过与源码加载相同的目录），只看 StyleExts 中的扩展名，跳过全部输出格式的生成文件。构建产物目录由项目用 sourcePaths 排除。
- 扫描方式：逐行词法匹配颜色字面量、指定属性中的长度与 Tailwind 任意值，不解析 CSS 或 JS 语法。字面量等于某个 token 的值也报告：检查只看"是否引用 token"，结果不依赖 token 的当前取值。
- 豁免：同一行写 `harness:ignore-ui` 注释并引用 Open 的 DEBT-n；技术债不存在或已 Resolved 时照常报告（AC-015-2/B2）。
- 对比度组合：写在 token 文件根的 `$extensions.harness.contrast`，每项 `{"foreground": "{color.text}", "background": "{color.bg}", "large": false}`；组合中的颜色带透明度时报错，不按背景混色。
- Tailwind 主题：输出 CommonJS 的 `module.exports`，值为解析后的字面量而不是 `var(--...)`，让主题文件在没有引入 tokens.css 的构建中也能用。dimension 按顶层组名 spacing、radius、font-size 映射到 Tailwind 的 spacing、borderRadius、fontSize。
- 扇出上限：harness.json 的 stability.maxFanOut 从 9 调为 11。builtin 新增依赖 design、tokenfmt 后直接依赖 10 个模块，app 新增后为 11 个；理由与 ADR-022 相同：app 是编排层，builtin 的规则读取全部输入。app 同样依赖 design、tokenfmt，builtin 不会比 app 更不稳定。
- init：ui skill 随其他 skill 总是分发；harness init --ui 在 init 之后调用 app.UIBuild 写入骨架（scaffold.TokenSkeleton）并生成输出文件。不修改 IF-020 的 InitOptions。

## 后果

- 词法扫描会漏掉拼接出来的样式值（如 JS 中拼接的颜色字符串），也可能把注释或文案中的 `#abc` 当作颜色；误报用 harness:ignore-ui 豁免并登记技术债。
- 构建产物（dist 等）不在默认跳过目录中，有构建产物的项目须配置 sourcePaths，否则产物中的字面量会被报告。
- 新增输出格式只改 tokenfmt 的子包与 registry.go；ui.02 通过 All() 自动覆盖新格式的生成文件。
- 被否决：用第三方 CSS 解析器与 JS 解析器。要为每种界面框架各引入一个依赖，违反 ADR-003 的依赖限制，且 Vue、Svelte 的单文件组件仍需自己切分。
- 被否决：按命名约定自动配对前景与背景（text.* 对 bg.*）。会检查实际不会同时使用的组合，用户无法表达例外。
- 被否决：把 tokens.css 与主题文件加入 cfg.02。cfg.02 比较的是模板的期望内容，token 生成文件的期望内容取决于项目文件，放在 ui.02 中更直接。
- 被否决：ui build 改由 cli 直接调用 tokenfmt（如 ADR-024 的 metrics）以保持 app 的扇出。上限只少放宽 1，但要把 IF-057 移出 app，并为 app 对 builtin 的依赖登记 Exempt-Stability。被否决：把 ui 规则拆成 builtin 导入的独立模块。要新增模块、改 EXT-05 的封闭模块，并复制样本测试的辅助函数。
- 被否决：Tailwind 主题引用 CSS 变量。主题文件就依赖页面引入 tokens.css，单独使用主题时颜色失效。
