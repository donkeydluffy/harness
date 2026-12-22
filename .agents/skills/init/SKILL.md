---
name: init
description: 首次为新项目或独立产品规格库接入 Harness，探测环境、生成骨架并核验就绪状态。存量代码分批纳管用 migrate。
check: harness check cfg ci
---

# 新工程初始化引导

## 结果契约

交付与仓库匹配的初始化命令、实际生成或跳过的文件和就绪检查结果。只请求诊断或命令时，止于只读探测和建议。

## 选择模式与参数

先看 Git 状态、现有 Harness 配置、语言清单和子工程布局，运行 `harness doctor`。区分初始化前正常缺项和工具链故障。已有工程若只需更新托管资产，先用 `harness upgrade --dry-run` 看差异。

- 标准工程从清单、CI 和现有脚本推断 `--lang`、多工程 `tools.<lang>.cwd`、源码范围及 `start`、`smoke`。无常驻进程时可声明 `"start": "none: <原因>"`。
- 只维护需求、设计规范与规格包时，用 `harness init --mode product`。该模式只分发 clarify、change、ui，不要求工程任务或启动命令。
- 一次确认尚未确定的模式、语言、工作目录、代理（claudecode、codex、agy）、CI（github 或 gitlab）、可选版本与 `--ui`。解释将要写入的钩子和配置，沿用用户已给的参数。

## 生成与验收

在目标根目录按确认参数运行 `harness init --lang <语言列表> --agent <代理列表> --ci <平台>` 或产品模式命令，按需附加 `--ui`。普通项目先用 `harness version` 核对版本。若是 dev 等非发布构建，用 `--ci-version <已确认的发布版本>` 固定 CI。没有 Git 仓库时不会安装 Git 钩子，初始化 Git 后需重跑。已有冲突文件对比后列明差异，不直接覆盖。

`gate.protect` 禁止代理直写 `harness.json`、锁文件或代理钩子配置。需要补充配置时根据实际目录给出最小 JSON 片段供人合并，保留无关字段。

复跑 `harness doctor`、`harness check cfg ci` 和 `harness check`，按输出区分缺失工具、跳过文件和阻断项。就绪后可通过 clarify 开始需求澄清，不自动改写 PRD。
