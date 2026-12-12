---
name: ui
description: UI 设计规范：编写设计规范与设计 token，界面样式只引用 token。新建或修改界面、样式时使用。
check: harness check ui
---

# UI 设计规范

## 结果契约

- **产出**：清晰的 UI 设计规范（docs 目录下的 ui.md）、合规的 W3C DTCG token（`design/tokens.json`）、自动构建的主题产物，以及严格引用 token 的界面样式。
- **完成判据**：视觉方向与交互状态完整，所有样式只引用 token 且对比度达标，已自动运行 `harness ui build`，且本轮实跑 `harness check ui` 0 违规。

## 前置检查

1. 读取 docs 目录下的 ui.md（如存在）与 `design/tokens.json`，确认当前配色、字号、间距、圆角、阴影与对比度组合。
2. 若项目尚未初始化 UI token 骨架，先确认是否通过 `harness init --ui` 生成基础结构。

## 产物与设计方向

- **docs 目录下的 ui.md**：明确项目的视觉方向与设计规范，拒绝千篇一律的通用模板感：
  - 写明色彩角色（主色、中性色、语义色）、排版字阶、间距节奏、圆角与阴影层次的用途。
  - 写明每组前景色与背景色的使用场景，以及关键交互状态（hover、focus、active、disabled、loading、error、empty）的视觉反馈。
- **`design/tokens.json`**：设计 token 单一事实源，遵循 W3C DTCG 格式（`harness init --ui` 生成骨架，在骨架上修改）：
  - 每个 token 有 `$value`；`$type` 取 `color`、`dimension`、`fontFamily`、`fontWeight`、`number`、`shadow`，可写在组上由下层继承。
  - 别名写作 `{color.primary}`，引用已存在的同类型 token。
  - 字号、间距、圆角分别放在顶层组 `font-size`、`spacing`、`radius` 下，才会进入 Tailwind 主题。
  - 文字与背景的每种组合登记在根 `$extensions.harness.contrast`，写作 `{"foreground": "{color.text}", "background": "{color.bg}", "large": false}`；大字号写 `"large": true`（按 WCAG 2.2 AA 校验对比度）。
- **生成文件**：`design/tokens.css`、`design/tailwind.theme.js`（以及项目启用原生平台时的 Swift / Compose / XAML 主题文件）均由 `harness ui build` 自动生成，**严禁手改**。

## 写样式（硬规则）

- **样式值只引用 token**：CSS 中用 `var(--color-primary)`，Tailwind 中用主题类（如 `bg-primary`、`p-4`），原生平台引用对应生成的 token 常量。
- **禁止硬编码字面量**：不写颜色字面量、带单位的字号/间距/圆角/阴影值，也不写 Tailwind 任意值（如 `bg-[#123456]`）。`0`、`transparent`、`currentColor`、`inherit` 可以直接写。
- **缺值先补 token**：规范中没有需要的值时，先在 `design/tokens.json` 中新增 token 并**自动运行 `harness ui build`**，再引用它。
- **例外必须登记技术债**：确实无法引用 token 时（如第三方库要求的固定值），先在 `docs/debt.md` 登记 `Open` 的 `DEBT-n`，再在同一行写注释 `harness:ignore-ui DEBT-n`。
- **交互与可访问性完整**：覆盖加载态、空态、错误态、禁用态与键盘焦点态，不牺牲对比度换取低对比装饰效果。

## 验证与交接（自动执行）

1. 修改 `design/tokens.json` 后，**自动运行 `harness ui build`** 刷新所有生成主题文件。
2. 自动运行 `harness check ui`，修复全部违规（token 文件错误、生成文件过期、规范外样式、对比度不足）直到 0 违规。
3. 若项目具备可运行界面环境，实际渲染检查排版层次、溢出与响应式表现，不凭空宣称视觉正常。
