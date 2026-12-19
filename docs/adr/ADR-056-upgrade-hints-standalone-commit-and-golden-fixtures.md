# ADR-056 新二进制温和升级提示、独立升级提交尾注与历史版本回归夹具

- Status: Proposed
- Date: 2026-12-19
- Relates: FR-091, NFR-001, NFR-002, MOD-01, MOD-02, MOD-05, MOD-09, MOD-11, IF-014, IF-017, IF-079, IF-090, IF-092, FLOW-34, ADR-013, ADR-054, ADR-055

## 背景

Release 23（`ADR-054`）与 Release 24（`ADR-055`）已完成项目内平滑升级的离线规划、事务备份回滚、旧二进制 Fail-Closed 拦截、代理 hook 键控合并与离线三方合并。但在多成员团队协作与持续版本演进中仍有三项体验与回归缺口：
1. **本机新二进制运行旧项目（`B > P`）缺乏低噪音提醒**：开发者升级了本机 `harness` 后，若未主动检查，难以察觉项目托管模板与 CI 固定版本仍停留在旧版；而直接阻断又会破坏向下兼容体验。
2. **团队共享升级结果时提交规范存在摩擦**：`commit.01` 要求每个提交携带 `Task: T-n` 或仅改 `docs/` 与 `harness.lock` 的 `Change: CHG-n`，升级 harness 托管资产（`.harness/manifest.json`、skill、代理 hook、CI、`harness.lock`）既不属于业务开发任务，也不应要求用户跳过 `pre-commit`/`commit-msg` 钩子或伪造假任务。
3. **跨版本升级演进缺少自动化历史夹具回归防线**：随着模板、锁文件与产品/标准双模式持续演进，需要一组内置的历史布局夹具在每次 `go test` 自动验证升级后零审批失效、`harness check` 退出码 0 与模式严格隔离。

## 决策

1. **在 `MOD-09 workspace`（`IF-090`）提供共享 `UpgradeHint`，供 `SessionStart` 与 `doctor` 统一复用**：
   - 在 `internal/workspace/manifest.go` 新增纯函数 `UpgradeHint(m *lock.Manifest, currentVer string) string`：仅当 `m != nil`、兼容校验通过（非 `B < P`）且发布版本号 `currentVer > m.HarnessVersion` 时返回单行提示（含当前版本、项目版本及 `harness upgrade --dry-run` 引导）；版本一致、缺失清单或非发布开发版时返回空串（`AC-091-1/B1`）。
   - `MOD-11 gate` 的 `sessionStart` 直接附加该单行提示（`Allow: true`，零阻断）；`MOD-02 app` 的 `Doctor`（`IF-079`）在提示非空时输出 `status: "warn"` 的 `harness.version` 诊断项（退出码仍为 0）。全链路零新增模块依赖边，维持 `MOD-01`（`10/11`）与 `MOD-02`（`11/11`）扇出上限不变。
   - **否决方案**：将 `B > P` 升级为 `doctor` 失败（`fail`）或 `gate` 阻断（违背向下兼容与非侵入原则）；或在 `MOD-11` 与 `MOD-02` 分别重复实现版本比较逻辑。

2. **在 `commit.01`（`MOD-05`）引入严格限权的独立 `Upgrade:` 尾注，驱动 `harness upgrade --commit` 合规提交**：
   - 在 `internal/rules/builtin/commit_01.go` 扩展 `commit.01` 识别独立 `Upgrade: <版本>` 尾注（与 `Task:`、`Change:` 互斥，单提交最多 1 条），并强制核验该提交改动的**全部文件**均属于升级托管与状态文件白名单（.harness/manifest.json、`harness.lock`、`.harness/approved-texts.json.gz`、`.harness/.gitignore`、`.github/workflows/harness.yml`、`.gitlab-ci.yml`、`docs/agents/*.md` 及已登记代理的 hook 配置与 skill 目录），严禁混入任何源码、`docs/PRD.md`、`docs/architecture/`、`docs/tasks.md` 或 `harness.json`；同步将 .harness/manifest.json 与 `.harness/.gitignore` 加入 `generatedFiles` 以免触发 `commit.02`/`commit.03` 假阳性。
   - 在 `IF-092 Upgrade` 新增 `UpgradeOptions.Commit` 与 `UpgradeResult.CommitHash`：开启 `--commit` 时强制要求 Git 工作区干净（即使传 `--allow-dirty` 也拒绝夹带无关改动）、无变更时不创建空提交、升级与审批不变量后检全部通过后仅 `git add` 本次升级涉及的入库文件并运行带真实 `pre-commit`/`commit-msg` 钩子的 `git commit`（绝不使用 `--no-verify`）；若提交钩子失败立即从备份快照全量回滚并保持原有提交历史不变（`AC-091-1/E1`）。
   - **否决方案**：在 `harness upgrade --commit` 内部加 `--no-verify` 绕过门禁钩子（破坏提交门禁信任底线）；或要求用户为升级工具手工新建虚假 `T-n` 任务或 `CHG-n` 变更记录（增加无关流程噪音）。

3. **在 `MOD-02` 测试夹具目录内置覆盖双模式与历史锁版本的 Golden Fixtures 回归测试集**：
   - 在 internal/app/testdata/upgrade_fixtures 下固化多组代表性历史项目布局夹具（无清单 + v2 锁文件老项目、v0.22 标准 Go 项目、v0.22 `--mode product` 产品模式项目、多代理自定义 hook 合并项目），在每次 `go test` 时复制到临时目录初始化本地 Git 仓库后执行真实 `harness upgrade`、`harness check`（验证退出码 0）、`harness doctor` 与模式边界断言，并在故意破坏迁移/托管资产场景下精准报告对应夹具名称（`AC-091-2`）。
   - **否决方案**：仅用内存 mock 测试单步函数而不跑真实 `harness upgrade` + `harness check` + `harness doctor` 全链路（无法捕获锁迁移、审批状态、产品/标准模式交叉污染等集成退化）。

## 后果

- **正向收益**：
  - 团队升级链路形成完整协作闭环：一人本地 `harness upgrade --commit` 产出规范独立提交推送远端，其余成员拉取后凭 `SessionStart`/`doctor` 温和提示或直接执行 `harness upgrade --hooks-only` 同步本地 git hooks。
  - `Upgrade:` 尾注仅限白名单升级文件，杜绝借道升级提交夹带源码或篡改核心产物文档。
  - 历史版本 Golden Fixtures 成为长期持续回归护栏，防止后续 Release 破坏既有项目平滑升级路径与标准/产品双模式隔离。
- **代价与限制**：
  - Golden Fixtures 每次 `go test ./internal/app` 会在临时目录运行真实 Go 单测与 `harness check`，因此单个夹具源码须保持极简（单文件最小接口与测试）以将总耗时控制在数秒内。
