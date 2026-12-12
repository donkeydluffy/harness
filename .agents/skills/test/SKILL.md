---
name: test
description: 编写测试：根据验收用例编写集成测试，根据接口和核心模块编写单元测试。
check: harness check test
---

# 编写测试

## 结果契约

- **产出**：覆盖当前任务验收用例的集成测试、覆盖接口/核心模块/扩展点的单元测试，以及写入 `.harness/reports/` 的真实测试报告。
- **完成判据**：所有涉及的 N/E/B 验收用例均有真实会失败的集成测试覆盖，测试报告已生成，且本轮实跑 `harness check test`（及适用的 `harness check unit` / `harness check perf`）0 违规。

## 前置检查

1. 读取 `docs/lang/<语言>.md`，确认该语言区分集成测试与单元测试的文件/目录约定，以及生成测试报告到 `.harness/reports/` 的命令。
2. 核对 `docs/PRD.md` 中当前任务涉及的全部未 `Removed` 验收用例编号（`N`/`E`/`B`）及设计中的 `IF-n`、`EXT-n`、`Core` 模块覆盖率阈值。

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

## 反空心绿灯（硬规则）

- **测试要能失败**：每个 E、B 类用例的测试必须断言具体的错误信息、错误码或边界结果，不只断言"没有崩溃"或"返回值非空"。
- **禁止空心绿灯**：不得 mock 掉被测核心逻辑、不得写恒真断言或无断言测试、不得用跳过分支换取绿灯。
- **破坏验证**：关键分支写完测试后，临时破坏被测分支确认测试会失败再恢复；改动较大时自动运行 `harness check mutation` 检验测试有效性。
- **编号真实有效**：测试名引用的编号必须存在且未 `Removed`，否则 `harness check test` 失败。

## 验证与交接（自动执行）

1. 自动运行测试并生成测试报告到 `.harness/reports/`。
2. 自动运行 `harness check test`；涉及核心模块或覆盖率时自动运行 `harness check unit`；涉及声明了 `Measure` 的定量 NFR 时自动运行 `harness check perf`。
3. 修复全部违规直到 0 违规，并在回复中给出实际执行的命令与通过摘要。
