# ADR-062 同语言跨平台集成测试证据分片与汇总

- Status: Proposed
- Date: 2026-12-29
- Relates: FR-120, IF-020, IF-021, IF-038, IF-096, IF-097, FLOW-52, harness.json

## 背景

当同一门语言（如 Go）同时承载 POSIX 专用集成用例（如进程组中断恢复 `AC-097-2/B1`）与原生 Windows 集成用例（如 Job Object 进程树隔离 `AC-104`、Windows + WSL2 跨环境交接 `AC-110`）时，任何单一操作系统上的 `go test -json ./...` 都必然跳过另一平台的原生用例。`task.08` 与 `test.02` 严格要求已 `Done` 任务和当前版本用例必须存在 `passed` 的集成测试记录（`skipped` 不计入覆盖），导致单平台记录无法同时满足双端原生验收，且未来在远端双平台 CI 与 `Current-Release` 切换时必然阻断。

## 决策

1. **按语言扩展可选平台补充运行与独立记录（MOD-09、MOD-16、MOD-02、MOD-01）**：
   - 在 `harness.json` 的 `tools.<语言>` 中增加可选字段 `platformTests`（`map[string]string`），未配置时所有单平台项目保持既有行为 100% 不变。
   - 为 `harness check integration` 增加可选参数 `--platform <平台>`（必须与 `--lang <语言>` 同用，且 `collect` 等其他检查种类显式拒绝 `--platform`）。执行时校验 `<平台>` 仅含可移植标识 `[a-z0-9-]+` 且严格等于 `runtime.GOOS`，防止非目标平台伪造证据。
   - 平台补充运行记录写为 `.harness/reports/integration-<语言>--<平台>.json`（`version: 2`，含可选 `platform` 字段），与主记录共享同一份 `IntegrationInputs(<语言>)`，仅将 `CommandHash` 绑定至该平台命令；隔离旧输出时仅移动本平台自身的历史报告，不误删主平台或其他平台的有效报告，且拒绝不同平台记录声明同一报告路径。
2. **复用现有只读多报告按用例合并语义（MOD-09、MOD-05）**：
   - `Snapshot.loadReports()` 统一加载并校验所有主记录与平台补充记录，要求任意源码、测试或配置变更同时令该语言的全部平台记录失效，确保多平台报告严格对齐同一代码快照。
   - `caseResults` 保持“至少一份有效报告通过且全报告零失败方为通过，全平台均为 skipped 仍判失败”的严格语义，无需修改 `test.02` 或 `task.08` 规则，也不新增任何模块依赖边（`MOD-02`、`MOD-05` 扇出维持 11/11 不变）。
3. **扩展 CI 分片、模板矩阵生成与原子汇总支持平台补充分片（MOD-16、MOD-13）**：
   - 启用 `HARNESS_SHARD_ID` 时，平台补充运行暂存至 `.harness/session/shards/harness-reports-<语言>--<平台>/`，仅需 `integration.manifest`（带 `Platform` 字段），避免在补充平台上重复跑 `lint` 与 `unit`。
   - `harness check collect` 一次性验证全部主语言分片与存在的平台补充分片的流水线标识、跨片唯一 `RunID`、输入摘要以及目标/祖先路径无冲突后再排他原子落盘。
   - `MOD-13`（`IF-020` / `IF-021`）在 `harness.json` 任一语言配置 `platformTests` 时自动切换为跨 OS 分片汇总 CI 模板（GitHub Actions 与 GitLab CI），为主语言与各目标平台分别生成独立作业（映射 `windows`/`darwin`/`linux` 到对应 runner，平台作业仅运行 `--platform` 集成并上传 `harness-reports-<语言>--<平台>`）并汇总至 `harness` 作业；仅在 `SelfHosted` 仓库自身的 GitHub Actions `windows` 作业中准备 WSL2 Ubuntu 与 Linux `harness` 二进制以覆盖 `AC-110-1/E1`，普通用户项目不注入额外 WSL 步骤。未配置 `platformTests` 时既有 CI 模板保持字节不变。
4. **被否决的替代方案**：
   - *否决将 `skipped` 视为通过或在规则中按 OS 豁免 `task.08`/`test.02`*：会掩盖真实跳过回归，违背可验证证据原则。
   - *否决仅靠在原生 Windows 补齐所有 POSIX 测试桩来绕开单平台限制*：即使 Windows 单机可跑全量，Linux/macOS 开发机与远端 `ubuntu-latest` CI 仍因跳过 Windows 原生用例而无法通过 `task.08`/`test.02`。
   - *否决引入外部协调服务汇总跨平台结果*：破坏离线单二进制约束（NFR-001）。

## 后果

- **正向**：本地 Windows + WSL2 共享检出与远端跨 OS CI 矩阵使用同一套离线可验证分片汇总机制，零新增模块扇出，零既有公开接口签名破坏（`IF-038`、`IF-096`、`IF-097` 保持原签名不变，平台能力通过同包配套函数暴露）。
- **约束与成本**：修改源码或测试后须在所有需要提交补充证据的平台重新执行对应 `harness check integration --lang <语言> --platform <平台>`，否则只读验收会因旧平台记录输入摘要不匹配而直接阻断；单平台普通项目不配置 `platformTests` 时零额外开销。
