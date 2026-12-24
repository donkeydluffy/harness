---
name: implement
description: 执行或续做已批准的 Harness 编码任务，在任务 Scope 内交付实现、回归测试和进度证据。
check: harness check
---

# 编码实现

## 结果契约

交付当前任务范围内可运行的改动，用本轮测试报告对应 `Covers`，在 `docs/progress.md` 留下结果或阻断证据。用户指定了任务就核对该任务，不擅自切换或顺带执行后续任务。

## 确定能否开工

1. 查看 `git status --short --branch -uall` 和 `docs/tasks.md`，保留用户改动。用 `harness index`、`harness context <T-n>` 核对验收用例、设计、`Scope` 和依赖，查 `docs/lang/<语言>.md` 确认测试及报告命令。
2. 优先续做匹配的 InProgress 任务。未指定且没有进行中任务时，按顺序选择依赖均为 Done、批准链有效的 Todo。用 `harness check approve` 核对上游，确认前一完成任务已提交、没有范围外未提交源码或上游阶段阻断，再将唯一目标改为 InProgress。
3. 若无可开工任务，或需扩大 Scope，说明缺失的批准、路径与原因。任务内容变更后由人重新执行 `harness approve <T-n>`，批准前不写越界源码。

## 每次验证一个行为

- 从公开入口写能观察结果的测试或最小复现。先看到预期原因导致的失败，排除夹具和环境错误。已有行为先用刻画测试固定现状。
- 以最小实现让这一条通过，再处理下一个用例。保持绿灯时消除重复，核查同类路径。不要跳过测试、弱化断言或模拟被测核心。
- 为接口唯一主入口保留 `// harness:IF-n` 锚点，补接口和扩展点测试。暂缓问题登记到 `docs/debt.md`，TODO、FIXME 同行引用 Open 的 `DEBT-n` 或未完成的 `T-n`。
- 接口签名改变时运行 `harness snapshot`，token 改变时运行 `harness ui build`。新增白名单依赖时在允许联网的范围内运行 `harness audit deps`。涉及界面时实际运行并观察目标交互。

## 验证环境与 CI

先准备语言工具，Rust 缺少 nextest 时手动运行 `cargo install --locked cargo-nextest`。脚本读取的额外项目输入声明在 `integrationInputs.<语言>`。旧记录、裸报告或运行编号缺失时重跑 `harness check integration`。生成和升级 CI 只选已验证支持集成命令和当前证据格式的固定版本。

### 多语言 CI 汇总

本地检查无须分片变量。单语言 CI 在同一作业完成检查，产品模式不运行测试或汇总。

1. 所有作业共用流水线标识 `HARNESS_SHARD_ID`。可选的 `HARNESS_SHARD_ROOT` 仅限定暂存分片的检出根目录。
2. 各语言依次运行 `harness check integration --lang <语言>`、`harness check lint --lang <语言>`、`harness check unit --lang <语言>`。上传整个 `.harness/session/shards/harness-reports-<语言>/`，保留报告、运行记录及 `integration.manifest`、`lint.manifest`、`unit.manifest`。
3. 全部作业成功后，在同一提交的干净检出按原目录还原分片。执行 `harness check collect` 或 `harness check collect --json`，整体汇总不支持 `--lang`，不重跑测试。成功后依次运行 `harness check smoke` 和 `harness check`。
4. 缺片、标识不符或目标冲突时保留已有文件，核对流水线标识，重跑分片并在新检出重试。

## 完成判定

运行 `harness check integration` 生成报告和本次运行记录。缺证、报告损坏或输入变化时按提示重跑，禁止为旧报告补写记录。运行适用的 `harness check lint`、`harness check unit`、`harness check smoke`，再运行 `harness check`。核对每条相关验收用例的真实通过记录，区分既有失败和本轮回归。

标为 Done 前建议在独立上下文使用 review skill，不运行评审也可以标为 Done。检查通过后更新状态，在进度中以 `### YYYY-MM-DD T-n` 为标题，分别写 `- 结论：` 和 `- 遗留：` 两行，再运行 `harness check` 复查最终状态。未通过时保留 InProgress，记录复现、已尝试的排查和剩余阻断。

仅在获授权提交时按任务拆分，每次遵守项目提交上限（默认 400 行，不计产物与生成文件），带 `Task: T-n` 尾注，不绕过钩子。
