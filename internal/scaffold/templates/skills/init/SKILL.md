---
name: init
description: 新工程初始化引导：只读探测语言栈并运行环境诊断，严守 harness.json 写保护红线，引导完成骨架初始化并衔接需求澄清。
check: harness check cfg ci
---

# 新工程初始化引导

## 结果契约

- **产出**：就绪的 `harness` 工程骨架（产物模板、`harness.json`、本地 Git 钩子、代理钩子、CI 配置与技能目录）及全部关键项通过的环境诊断结果。
- **完成判据**：`harness doctor` 无关键 `fail` 项、`harness check cfg ci` 0 违规，且已明确衔接至 `clarify` skill 进入首轮需求澄清。

## 第一步：只读探测与环境体检（自动执行）

动手初始化前，先执行只读扫描：

1. 探测仓库语言清单文件（如 `go.mod`、`package.json`、`pyproject.toml`、`Cargo.toml`、`pom.xml`、`Package.swift`、`*.csproj`、`CMakeLists.txt`），识别单语言或多子工程目录布局。
2. 自动运行 `harness doctor` 检查 Git 仓库、本地 `pre-commit`/`commit-msg` 钩子、`harness.json`、语言工具链可执行性、代理钩子一致性与 `start`/`smoke` 状态。

## 第二步：与人确认初始化参数

向人汇总探测结果，一次性确认以下选项（给出基于探测的推荐默认）：

1. **语言栈（`--lang`）**与多子工程工作目录（`tools.<lang>.cwd`）。
2. **启用代理（`--agent`）**：如 `claudecode`、`codex`、`agy`。
3. **CI 平台（`--ci`）**：`github` 或 `gitlab`（以及是否需要 `--ci-version`）。
4. **UI 规范（`--ui`）**：涉及界面/样式时启用 `design/tokens.json` 骨架。
5. **启动与冒烟命令（`start` / `smoke`）**：无常驻进程时声明 `"start": "none: <原因>"`。

## 第三步：执行初始化与严守写保护红线

- **严守 `gate.protect` 红线（禁止代理直写 `harness.json`）**：代理严禁直接编辑或覆写 `harness.json` 与 `harness.lock`。
- 给出精确的初始化命令（如 `harness init --lang <语言列表> --agent <代理列表> --ci <平台>`，按需附加 `--ui`）完成骨架生成；若仓库尚未初始化 Git，先提示人执行 `git init`。
- 对于需要写入 `harness.json` 的配置项（`start`、`smoke`、`tools.<lang>.cwd`、`sourcePaths`），输出可直接粘贴的最小 JSON 配置片段，由人在终端或编辑器中手动补齐。

## 第四步：就绪验收与衔接 `clarify`（自动执行）

1. 自动复跑 `harness doctor`，确认 Git 仓库、本地钩子、`harness.json`、语言工具链与代理钩子均已通过（若存在工具链缺失，给出安装命令由人补齐）。
2. 自动运行 `harness check cfg ci`（及 `harness check`）核验配置与 CI 模板 0 违规。
3. 汇报环境就绪状态，明确提示进入 `clarify` skill 开始首轮需求澄清并编写 `docs/PRD.md`。
