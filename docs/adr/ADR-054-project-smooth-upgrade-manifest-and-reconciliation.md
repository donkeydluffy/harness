# ADR-054 项目平滑升级清单、托管资产四态协调与旧二进制版本漂移守卫

- Status: Proposed
- Date: 2026-12-18
- Relates: FR-089, NFR-001, NFR-002, MOD-01, MOD-02, MOD-06, MOD-09, MOD-11, MOD-13, MOD-15, MOD-18, IF-017, IF-020, IF-021, IF-028, IF-037, IF-074, IF-079, IF-088, IF-089, IF-090, IF-091, IF-092, FLOW-32, ADR-001, ADR-027, ADR-047, ADR-049

## 背景

在已接入 harness 的项目中升级本机 harness 二进制后，当前工作流存在五个结构性缺口：
1. `harness init` 对全部已存在且内容不同的非 git-hook 文件一律跳过，`cfg.02` 与 `harness doctor` 只能要求人手动删除漂移文件再重跑 `harness init`；
2. `IF-021 Expected` 仅比对磁盘已存在的 skill 与代理说明，新版本新增的 skill（如 Release 18–19 新增的 `evolve`、`init`、`prune`、`migrate`）静默漏装，废弃的旧 skill 成为孤儿；
3. 项目中不存在独立版本清单，当团队成员以旧版二进制操作已被新版升级过的项目时，缺乏 Fail-Closed 守卫；
4. `MOD-02 app` 依赖扇出已处于 `11/11` 上限（`harness.json` `maxFanOut: 11`），新增升级编排能力严禁扩大 `MOD-02` 扇出或破坏 `Tier 4 → Tier 0` 稳定依赖方向；
5. `NFR-001` 与 `NFR-002` 要求升级机制 100% 离线、单二进制自包含，且绝不能触发 `cfg.01` 假阳性或意外失效既有已批准单位。

## 决策

1. **独立受保护升级清单（.harness/manifest.json）归口 `MOD-06 lock`（`IF-088`）**：
   - 将升级清单数据结构、确定性按键排序读写与 LF 规范化内容哈希 `HashContent`（仅将 `\r\n`/`\r` 统一为 `\n`，不裁去行尾空白或连续空行，避免掩盖模板实质差异）沉淀在 `Tier 0` 基础层 `MOD-06 lock`（与 `.harness/approved-texts.json.gz` 和 .harness/baseline.json 保持一致的目录与分层心智，`Fan-Out = 0`）。
   - `MOD-09 workspace` 导出统一路径常量 `ManifestFile` 并在 `Load` 中惰性加载可选清单；`MOD-11 gate` 将其纳入 `gate.protect` 受保护文件清单。
   - 常规升级完全不修改 `harness.json`（零 `cfg.01` 配置锁误触），也不污染 `harness.lock` 审批信任锚。

2. **零新增 `MOD-02` 扇出的四层分工架构（`IF-088` ~ `IF-092`）**：
   - **`MOD-18 version`（`Tier 0`）**：新增 `IF-089 Compare`，纯数值比较 `X.Y.Z` 发布版本号。
   - **`MOD-09 workspace`（`Tier 1`）**：新增唯一一条指向 `Tier 0` 的稳定边 `MOD-09 → MOD-18`（总扇出 `6/11`），提供 `IF-090 VersionCompat` 统一校验 `schemaVersion` 与 `minHarnessVersion`，供 `MOD-02`（`Check`/`Lock`/`Approve`/`Preflight`/`Upgrade`）与 `MOD-11`（`gate.Decide`）执行 `B < P` Fail-Closed 拦截。
   - **`MOD-13 scaffold`（`Tier 2`）**：新增唯一一条指向 `Tier 0` 的稳定边 `MOD-13 → MOD-06`（总扇出 `7/11`），在 `IF-020 Generate` 同步写出初始升级清单，新增只读接口 `IF-091 PlanManaged` 封装托管资产四态哈希协调（`CREATE`/`UPDATE`/`SYNC`/`CONFLICT`/`PRUNE`/`ORPHAN`）、老项目无清单冷启动 Bootstrap 推断与 unified diff 生成，并更新 `cfg.02` 提示引导运行 harness upgrade。
   - **`MOD-02 app`（`Tier 3`，扇出维持 `11/11` 不变）**：复用既有依赖边（`MOD-06`/`MOD-09`/`MOD-13`/`MOD-15`），新增 `IF-092 Upgrade` 编排只读预演、Git 工作区干净校验、内存语法预检、.harness/backups/<timestamp>/ 快照备份与回滚回执、原子替换、串行幂等状态迁移（`harness.lock` v1/v2 → v3 与 `.harness/.gitignore` 补齐）及升级前后 `IF-028` 审批不变量守卫（新增意外 `Stale` 单位立即自动回滚）。
   - **`MOD-01 cli`（`Tier 4`，扇出维持 `10/11` 不变）**：注册 `upgrade` 子命令入口并路由至 `IF-092`；`MOD-11 gate` 拦截 AI 代理直接执行非 `--dry-run` 的 harness upgrade，放行只读的 harness upgrade --dry-run。

3. **冲突保护不静默覆盖，且不开放 `cfg.02` 豁免**：
   - 托管文件发生双方修改冲突（`disk != base && target != base && disk != target`）时，默认中止该文件覆盖并写出 .harness-new 旁路参考文件与差异摘要，返回非 0 退出码；经人工核对后显式传入 `--force-managed` 方可备份原文件并覆盖收敛。不引入跳过清单豁免 `cfg.02`，防止长期模板漂移削弱治理底线。

4. **被否决的方案**：
   - **新建独立的升级能力模块并由 `MOD-02 app` 依赖**：会直接突破 `MOD-02` `11/11` 的 `maxFanOut` 上限；若改为仅由 `MOD-01 cli` 直接调用该独立模块，则会把跨快照/锁/审批/脚手架的复杂事务编排下放给入口层，违背 `Tier 3` 唯一编排层定位。
   - **将升级清单并入 `harness.json` 或 `harness.lock`**：并入 `harness.json` 会令每次常规工具升级触发 `cfg.01` 要求登记 `CHG`/`ADR`；并入 `harness.lock` 会违背 `ADR-047` 的锁文件瘦身初衷，污染审批信任锚并加剧分支合并冲突。
   - **采用 Copier 式外部模板仓库双渲染方案**：依赖运行时访问外部模板 Git 历史，违反 `NFR-001` 离线确定性与 `NFR-002` 单二进制自包含约束。
   - **在清单中允许 `skip`/`pinned` 豁免 `cfg.02`**：团队易随手豁免 CI 与流程 skill 治理检查，埋下长期模板漂移与门禁降级隐患。

## 后果

- 零 Breaking 接口变更（`IF-006`、`IF-009`、`IF-017`、`IF-020`、`IF-021`、`IF-037`、`IF-074`、`IF-079` 签名全部稳定），`MOD-01`（`10/11`）与 `MOD-02`（`11/11`）扇出零增长，仅新增两条严格指向 `Tier 0` 基础层的稳定依赖边（`MOD-09 → MOD-18`、`MOD-13 → MOD-06`）。
- 为 Release 24（`FR-090` 代理 Hook 键控 JSON 合并与基于 `lastUpgradeCommit` 的离线三方合并）与 Release 25（`FR-091` 新二进制温和提示、`--commit` 与历史版本回归夹具）预留了清晰的数据字段与模块接缝，无需重构既有分层。
- 仓库新增受保护入库文件 .harness/manifest.json 及本地忽略目录 .harness/backups/；老项目首次执行 harness upgrade 经 Bootstrap 自动建档，零手工迁移门槛。
