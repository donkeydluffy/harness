---
name: ui
description: UI 设计规范：先立设计系统与三层设计 token，再经本地可视化原型评审并严格引用 token 编写界面。新建或修改界面、样式时使用。
check: harness check ui
---

# UI 设计规范

## 结果契约

- **产出**：媒介清晰的设计规范（docs 目录下的 ui.md）、三层结构的 W3C DTCG token（`design/tokens.json`）、自动构建的多端主题产物、可视化评审页，以及严格引用 token 且状态完整的界面样式。
- **完成判据**：设计系统先于界面落地，所有样式仅引用 token，浅色/深色对比度均达 WCAG 2.2 AA，交互态与数据态齐全，已自动运行 `harness ui build` 与 `harness preview --open`，且本轮实跑 `harness check ui` 0 违规。

## 前置检查（自动执行）

1. 读取 docs 目录下的 ui.md（如存在）与 `design/tokens.json`，盘点现有色彩角色、排版字阶、间距节奏、圆角/阴影层次、深色主题与对比度组合。
2. 若项目尚未初始化 token 骨架，先确认是否运行 `harness init --ui` 生成初始结构；绝不在没有 token 规范的情况下直接写死样式。
3. 核对 `harness.json` 中启用的目标语言，明确本次需同步覆盖的渲染端（Web CSS / Tailwind，或原生 Swift / Compose / XAML）。

## 工作流（设计系统优先 → 原型评审 → 编码实现）

### 1. 媒介与视口分诊（先定方向，拒绝模板感）

动手前先明确界面所属媒介与目标视口，拒绝千篇一律的通用紫蓝渐变卡片模板：
- **工作台 / 控制台**：高信息密度、清晰的视觉层级与键盘焦点顺序，桌面端（`1280px+`）优先，兼顾平板折叠。
- **移动端应用**：`390px` 基准断点、单手触控热区（≥ 44px）与安全区留白。
- **内容 / 落地页**：明确的阅读最大宽度、标题与正文强烈对比、有节制的留白与叙事节奏。
- **数据看板 / 图表**：以可读性与色盲安全为先，状态与分类不单靠颜色区分，须辅以图标、线型或文字标签。

将视觉方向、目标断点、栅格体系（4px/8px 基准）与核心界面模式（按钮、输入控件、卡片、弹窗、导航分别绑定哪组语义 token）写入 **docs 目录下的 ui.md**。

### 2. 三层 Token 架构（`design/tokens.json` 单一事实源）

遵循 W3C DTCG 格式，按三层语义组织 token，避免扁平堆砌：
- **基础层（Primitive）**：原始色阶、4px/8px 间距阶梯、字号与圆角标尺。
- **语义层（Semantic）**：通过 `{...}` 别名引用基础层（如 `{color.primary}`），表达用途（`bg`、`surface`、`text`、`muted`、`border`、`primary`、`danger`、`success`）。
- **深色主题（可选但推荐）**：颜色 token 可在 `$extensions.harness.dark` 声明深色值（或通过别名自动继承）；未声明时回落浅色值。
- **格式要求**：
  - 每个 token 有 `$value`；`$type` 取 `color`、`dimension`、`fontFamily`、`fontWeight`、`number`、`shadow`，可写在组上由下层继承。
  - 字号、间距、圆角分别放在顶层组 `font-size`、`spacing`、`radius` 下，才会进入 Tailwind 主题。
  - 文字与背景的每种组合登记在根 `$extensions.harness.contrast`，写作 `{"foreground": "{color.text}", "background": "{color.bg}", "large": false}`；大字号写 `"large": true`（声明深色值时自动同时校验浅色与深色 WCAG 2.2 AA：正文 ≥ 4.5:1，大字号 ≥ 3:1）。
- **生成文件严禁手改**：`design/tokens.css`、`design/tailwind.theme.js` 以及原生 Swift / Compose / XAML 主题文件均由 `harness ui build` 自动生成。

### 3. 本地可视化原型评审闭环（先看效果，再写业务代码）

- 改完 `design/tokens.json` 后，立即**自动运行 `harness ui build`** 与 **`harness preview --open`**，在浏览器中直观看色板、字阶/间距/圆角阶梯及对比度预览卡片。
- 对于复杂新页面或多屏关键流程，可先在 `.harness/preview/` 输出纯本地静态 HTML 交互原型（直接引入生成的 `design/tokens.css`，包含关键状态切换与 `390px` / `768px` / `1280px` 视口检查），经人审阅确认信息层次与交互流后再编写正式业务代码。

### 4. 完整状态矩阵与样式编码

每个交互控件与数据视图必须设计并实现完整状态，不可只画“理想有数据态”：
- **交互态**：`default`、`hover`、`focus-visible`（清晰的焦点环）、`active`、`disabled`。
- **数据与反馈态**：`loading`（骨架或进度反馈）、`empty`（空态引导）、`error`（明确错误与恢复动作）、`success`。

## 写样式（硬规则）

- **样式值只引用 token**：CSS 中用 `var(--color-primary)`，Tailwind 中用主题类（如 `bg-primary`、`p-4`），原生平台引用对应生成的 token 常量。
- **禁止硬编码字面量**：不写颜色字面量、带单位的字号/间距/圆角/阴影值，也不写 Tailwind 任意值（如 `bg-[#123456]`）。`0`、`transparent`、`currentColor`、`inherit` 可以直接写。
- **缺值先补 token**：规范中没有需要的值时，先在 `design/tokens.json` 中新增 token 并**自动运行 `harness ui build`**，再引用它。
- **例外必须登记技术债**：确实无法引用 token 时（如第三方库要求的固定值），先在 `docs/debt.md` 登记 `Open` 的 `DEBT-n`，再在同一行写注释 `harness:ignore-ui DEBT-n`。
- **禁止牺牲可访问性**：不得为了视觉轻盈而拉低文字对比度、去掉焦点环或仅用颜色传递报错状态。

## 验证与交接（自动执行）

1. 修改 `design/tokens.json` 后，**自动运行 `harness ui build`** 刷新全部生成主题文件。
2. 自动运行 `harness check ui`，修复全部违规（token 文件错误、生成文件过期、规范外样式、浅色或深色对比度不足）直到 0 违规。
3. 自动运行 `harness preview --open` 展示最新 UI Token 色板与对比度评审页（无图形环境时给出生成的本地路径）。
4. 若项目具备可运行界面环境，实际渲染检查多断点排版层次、文本截断溢出与键盘可达性，不凭空宣称界面正常。
