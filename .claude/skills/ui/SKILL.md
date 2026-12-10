---
name: ui
description: UI 设计规范：编写设计规范与设计 token，界面样式只引用 token。新建或修改界面、样式时使用。
check: harness check ui
---

# UI 设计规范

## 产物

- docs 目录下的 ui.md：设计规范，写明配色、字号、间距、圆角、阴影的用途，以及每组前景色与背景色在哪里使用。
- `design/tokens.json`：设计 token，W3C DTCG 格式。harness init --ui 生成骨架，在骨架上修改。
  - 每个 token 有 `$value`；`$type` 取 color、dimension、fontFamily、fontWeight、number、shadow，可写在组上由下层继承。
  - 别名写作 `{color.primary}`，引用已存在的同类型 token。
  - 字号、间距、圆角分别放在顶层组 `font-size`、`spacing`、`radius` 下，才会进入 Tailwind 主题。
  - 文字与背景的每种组合登记在根 `$extensions.harness.contrast`，写作 `{"foreground": "{color.text}", "background": "{color.bg}", "large": false}`；大字号写 `"large": true`。
- `design/tokens.css` 与 `design/tailwind.theme.js`：生成文件，改完 token 后运行 harness ui build 重新生成，不要手改。

## 写样式

- 样式值只引用 token：CSS 中用 `var(--color-primary)`，Tailwind 中用主题类（如 `bg-primary`、`p-4`）。
- 不写颜色字面量、带单位的字号、间距、圆角、阴影值，也不写 Tailwind 任意值（如 `bg-[#123456]`）。`0`、`transparent`、`currentColor`、`inherit` 可以直接写。
- 规范中没有需要的值时，先在 `design/tokens.json` 中新增 token 并运行 harness ui build，再引用它。
- 确实无法引用 token 时（如第三方组件要求的固定值），先在 `docs/debt.md` 登记 Open 的技术债，再在同一行写注释 `harness:ignore-ui DEBT-n`。

## 结束

运行 `harness check ui`，修复全部违规：token 文件错误、生成文件过期、规范外样式与对比度不足。
