---
name: ui
description: 维护 Harness 界面设计规范和 token，制作可交互原型或实现界面，按目标视口和真实状态验证。
check: harness check ui
---

# UI 设计规范

## 结果契约

按用户指定阶段交付规范、原型或可运行界面。先说明目标用户、首要操作、目标设备和沿用的现有模式。只要求看原型时交付可打开的本地文件、操作路径和模拟数据边界，止于评审。只要方案或审查时在对话中交付，跳过文件生成和会写日志的检查。

## 按交付物选择工作

- **规范**。先查 docs 目录下的 ui.md、`design/tokens.json` 和现有界面。用主任务决定信息层级、字号、间距、焦点顺序和窄屏折叠方式，记录在 ui.md。局部调整优先复用现有模式。缺少 token 时先核对工程模式和可写范围。仅在授权初始化时用 `harness init --ui`（产品模式保留 `--mode product`）。
- **原型**。把最关键的一条流程做成可点击、可返回、可恢复的本地页面。优先复用生成的主题。仅做独立原型且没有主题时，可在原型内集中定义临时语义变量，注明未纳入正式规范，不初始化工程。用接近实际长度的数据展示成功和失败分支。若文件放在 `.harness/preview/`，从该位置解析样式路径并实际打开核对。标出未接入的服务。产品模式在规格或原型处交付。
- **实现**。在已批准的任务范围内复用现有组件。遵守约定的原型评审节点。按输入方式覆盖 default、hover、focus-visible、active、disabled，按数据流覆盖 loading、empty、error、success。错误要给恢复动作，状态不能只靠颜色。

## 需要修改 token 时

以 `design/tokens.json` 为源，按 DTCG 组织 Primitive 基础值、Semantic 用途别名与按需提取的组件角色。例如按钮引用主操作语义色，切换主题时只改语义映射。

- **深色主题（可选但推荐）**：颜色 token 可在 `$extensions.harness.dark` 声明深色值（或通过别名自动继承）；未声明时回落浅色值。
- **格式要求**：
  - 每个 token 有 `$value`；`$type` 取 `color`、`dimension`、`fontFamily`、`fontWeight`、`number`、`shadow`，可写在组上由下层继承。
  - 字号、间距、圆角分别放在顶层组 `font-size`、`spacing`、`radius` 下，才会进入 Tailwind 主题。
  - 文字与背景的每种组合登记在根 `$extensions.harness.contrast`，写作 `{"foreground": "{color.text}", "background": "{color.bg}", "large": false}`；大字号写 `"large": true`（声明深色值时自动同时校验浅色与深色 WCAG 2.2 AA：正文 ≥ 4.5:1，大字号 ≥ 3:1）。

修改后运行 `harness ui build`。不要手改生成的 CSS、Tailwind 主题或项目配置启用的 Swift、Compose、XAML 输出。运行 `harness preview --open` 复核色板和对比度，浏览器不可用时给出本地路径。色板预览不能证明页面交互正常。

## 样式与验收

样式引用 token，例如 `var(--color-primary)`、Tailwind 主题类或生成的原生常量。缺值先补 token，避免硬编码颜色、字号、间距、圆角、阴影和任意值。可直接用 `0`、`transparent`、`currentColor`、`inherit`。确需例外时在工程模式的 docs/debt.md 登记 Open 债务，同一行注释 `harness:ignore-ui DEBT-n`。

执行 `harness check ui`，确认 token 存在且检查确实生效。没有 token 的独立原型须说明检查未覆盖样式。对原型或实现实际走通主路径与失败恢复，在目标宽窄视口核对长文本、滚动、焦点可见性、键盘或触控和适用的明暗外观。用截图或运行观察定位问题，修后复测同一路径。报告实测环境、发现和未测项。
