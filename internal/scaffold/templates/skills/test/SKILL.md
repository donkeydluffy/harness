---
name: test
description: 为 Harness 验收用例编写集成测试，验证接口与扩展点契约，排查测试报告或覆盖映射缺口。
check: harness check test
---

# 编写测试

## 结果契约

让每条目标用例都有能揭示行为回归的测试，并用新报告证明编号、执行结果与实际路径一致。仅分析覆盖时列出缺口，只核对已有证据，到此结束。

## 从可观察结果开始

用 `harness context <T-n>` 核对未移除的用例和允许修改的测试路径。查 `docs/lang/<语言>.md` 确认文件分类与报告命令。写测试前先确认任务已在批准范围内开工。

每次选一条行为，经公开入口执行，断言用户能观察到的结果。先验证失败原因，再配合实现转绿。已有行为用对照输入验证。失败场景除错误码外还应核对状态，例如拒绝写入后原记录保持不变。边界可比较阈值两侧。不要用恒真断言、跳过或模拟核心逻辑换取通过。

## 集成测试对应验收用例

PRD 中每个当前 Release 的用例都要有一个状态为 passed 的集成测试。测试名中写用例编号，`-` 与 `/` 换成 `_`：`AC-001-1/N1` 写作 `AC_001_1_N1`。一个测试可以引用多个用例。

| 语言 | 集成测试文件 | 测试名示例 |
|---|---|---|
| go | `internal/<模块>/order_integration_test.go` | `TestCreate_AC_001_1_N1` |
| typescript | `tests/integration/order.test.ts` | `create AC_001_1_N1` |
| python | `tests/integration/test_order.py` | `test_create_AC_001_1_N1` |
| java | `src/test/java/OrderIT.java` | `create_AC_001_1_N1` |
| cpp | `tests/integration/order_test.cc` | `Create_AC_001_1_N1` |

各语言如何区分集成测试与单元测试见 `docs/lang/<语言>.md`。只被单元测试引用的用例不算覆盖。

## 单元测试对应接口、核心模块与扩展点

- **边界测试**：优先通过模块公开接口（`Public` / `IF-n`）测试外部可观察行为，不绑定私有实现细节。
- **接口测试**：测试名写接口编号，`IF-n` 写作 `IF_n`（如 `TestEnqueue_IF_004`）；多实现共享的接口须验证替换契约（错误语义、前置/后置条件）。
- **扩展点测试**：每个扩展点至少有一个示例扩展测试，测试名写扩展点编号（如 `TestExample_EXT_01`）。
- **核心模块**：满足 `docs/architecture/overview.md` 中声明的 `Coverage` 覆盖率阈值。

## 验证环境与 CI

先准备语言工具，Rust 缺少 nextest 时手动运行 `cargo install --locked cargo-nextest`。脚本读取的额外项目输入声明在 `integrationInputs.<语言>`。旧记录、裸报告或运行编号缺失时重跑 `harness check integration`。生成和升级 CI 只选已验证支持集成命令和当前证据格式的固定版本。

### 多语言 CI 汇总

本地检查无须分片变量。单语言 CI 在同一作业完成检查，产品模式不运行测试或汇总。

1. 所有作业共用流水线标识 `HARNESS_SHARD_ID`。可选的 `HARNESS_SHARD_ROOT` 仅限定暂存分片的检出根目录。
2. 各语言依次运行 `harness check integration --lang <语言>`、`harness check lint --lang <语言>`、`harness check unit --lang <语言>`。上传整个 `.harness/session/shards/harness-reports-<语言>/`，保留报告、运行记录及 `integration.manifest`、`lint.manifest`、`unit.manifest`。
3. 全部作业成功后，在同一提交的干净检出按原目录还原分片。执行 `harness check collect` 或 `harness check collect --json`，整体汇总不支持 `--lang`，不重跑测试。成功后依次运行 `harness check smoke` 和 `harness check`。
4. 缺片、标识不符或目标冲突时保留已有文件，核对流水线标识，重跑分片并在新检出重试。

## 诊断与验证

1. 测试通过但缺少覆盖时依次查文件是否属于集成测试、测试名能否提取有效编号、报告中的实际名称和状态、报告是否来自当前源码。不要为凑数给无关测试追加编号。
2. 运行 `harness check integration`，连同原始报告保留 `.harness/reports/integration-<语言>.json`。分片重跑用 `--lang <语言>`，汇总后执行 `harness check test`。涉及接口或覆盖率时运行 `harness check unit`。涉及声明 `Measure` 的定量 NFR 时运行 `harness check perf`。
3. 关键分支缺少反例时可用 `harness check mutation` 辅助定位，变异告警单独说明。只有目标用例通过且相关检查无违规才算完成。失败时定位原因，修正范围内的问题并复测，仍受阻则报告实际命令、用例结果和未验证项，不在用户工作区故意破坏实现。
