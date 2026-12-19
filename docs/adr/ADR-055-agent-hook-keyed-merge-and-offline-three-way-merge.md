# ADR-055 代理 Hook 键控 JSON 共建合并与托管资产离线三方合并

- Status: Proposed
- Date: 2026-12-19
- Relates: FR-090, NFR-001, NFR-002, NFR-007, MOD-01, MOD-02, MOD-06, MOD-07, MOD-12, MOD-13, IF-007, IF-019, IF-020, IF-021, IF-079, IF-088, IF-091, IF-092, IF-093, IF-094, EXT-02, FLOW-33, ADR-027, ADR-038, ADR-054

## 背景

Release 23（`ADR-054`）完成了独立受保护升级清单、托管资产四态协调、幂等状态迁移与旧二进制 Fail-Closed 守卫，但仍存在两类高频团队协作摩擦：
1. **代理 Hook 配置文件的共管冲突**：`.claude/settings.json`、.codex/hooks.json 与 `.agents/hooks.json` 既是 harness 门禁的挂载入口，也是团队配置自定义 `permissions`、`env`、`model`、MCP 与第三方 hook 的项目级配置文件。Release 23 将其视为整文件托管并执行全文件字节比对，导致团队添加合法自定义配置时触发 `cfg.02` 与 `harness doctor` 失败，且升级时陷入冲突。
2. **托管文本资产的非重叠冲突摩擦**：当团队偶发在托管文件尾部追加本地备注而新版模板仅修改文件头部时，纯哈希四态协调只能退回 `.harness-new` 旁路并要求 `--force-managed` 全量覆盖，未能利用本地 Git 历史对象库已存在的基线原文自动消解无重叠冲突。
3. **架构承载硬约束**：`MOD-02 app` 扇出已达 `11/11` 上限、`MOD-01 cli` 为 `10/11`；同时 `EXT-02` 要求 `MOD-11 gate` 保持封闭、`internal/adapter/registry.go` 反向导入各具体代理子包，设计必须在零新增模块依赖边与零包循环依赖的前提下交付 `FR-090`。

## 决策

1. **在 `MOD-12 adapter` 新增伴生接口 `IF-093 HookMerger`（遵循 `lang/spec` 类型别名模式）**：
   - 保持现有 `IF-019 Adapter` 签名零破坏性变更，新增窄接口 `IF-093 HookMerger`（`MergeHookConfig` + `VerifyHookConfig`），核心纯 JSON 键控合并与切片语义校验算法沉淀在内部子包 internal/adapter/hookjson 中，由 `internal/adapter` 通过类型别名（`type HookMerger = hookjson.HookMerger`、`type HookIssue = hookjson.HookIssue`）统一对外暴露并分派，避免 `registry.go` 与子包循环导入。
   - `claudecode`、`codex`、`agy` 三个内置适配器统一实现 `IF-093`：
     - 以稳定命令标识（`<binary> gate <adapter> ` / `harness gate <adapter> `）及升级清单登记的 `ownedHooks`（格式 `<adapter>:<event>`）判定所有权；
     - 仅在各自根键（`claudecode`/`codex` 为 `"hooks"`，`agy` 为 `"harness"`）下对事件数组执行原地更新、新增与废弃事件清理，完整保留用户自定义顶层字段（`permissions`/`env`/`model`/MCP/其他具名 hook）与同事件下其他工具 hook 的原有顺序；
     - 采用 `json.Decoder.UseNumber()` 与确定性 2 空格按键排序编码（`NFR-001`），对缺失或空白文件按 `{}` 初始化，对损坏的非法 JSON 明确返回错误且绝不静默覆写；
     - `VerifyHookConfig` 校验全部必需事件、matcher 与完整门禁命令未被删改或降级，允许用户额外顶层字段与自定义 hook，缺失或漂移时精确报告事件名。
   - **否决方案**：直接修改 `IF-019 Adapter` 接口签名（会破坏 `IF-019` 既有契约与外部/测试自定义实现）；或对代理 hook 配置文件放开 `cfg.02` 校验与 `gate.protect` 写保护（会导致 AI 代理或误编辑静默关闭门禁）。

2. **扩展 `IF-088 Manifest` 登记 `tier: "merged"` 与 `ownedHooks`，并在 `MOD-13` 统一驱动 `cfg.02` 与 `doctor`**：
   - 在 `MOD-06 lock` 的 `ManagedFile` 增加向后兼容的可选字段 `OwnedHooks []string \`json:"ownedHooks,omitempty"\``（写出前排序去重），`Tier` 支持 `"managed"` 与 `"merged"`；既有 Release 23 清单无须迁移即可读取。
   - `MOD-13 scaffold` 的 `cfg.02` 对代理 hook 配置文件改调 `IF-093 VerifyHookConfig` 做切片语义校验，并在违规文案中保留既有关键字同时附带精确漂移事件；同时导出 `VerifyHookFile` 供 `MOD-02 app` 的 `IF-079 Doctor` 复用，使 `MOD-02` 无需新增对 `MOD-12` 的依赖边（维持 `11/11` 扇出上限）。
   - **否决方案**：在 `MOD-02 app` 直接导入 `MOD-12 adapter` 执行 doctor 校验（突破 `maxFanOut: 11` 红线）。

3. **在 `MOD-13 scaffold` 新增纯 Go 离线逐行三方合并原语 `IF-094 Merge3` 并复用 `MOD-07` `IF-007` 基线提取**：
   - `MOD-13 scaffold` 已依赖 `MOD-07 vcs`（扇出 `7/11`，无需新增依赖边）。在 `IF-091 PlanManaged` 遇到托管资产双方修改冲突、未传 `--force-managed` 且 `--conflict` 策略为默认 `merge`（非 `sidecar`）时：
     - 优先经 `IF-007 Repo.FileAt(lastUpgradeCommit, path)` 从本地 Git 对象库离线取回基线原文；若该提交对应文件哈希与清单 `baseHash` 不一致（例如 `lastUpgradeCommit` 记录于升级提交之前），则在 `lastUpgradeCommit..HEAD` 局部提交范围内按 `baseHash` 精确匹配真实升级基线；
     - 若基线不可得（浅克隆缺失对象、非 Git 目录或显式 `--conflict=sidecar`），安全回退 `.harness-new` 旁路模式且不报内部异常（`AC-090-2/B1`）；
     - 基线就绪后调用 `IF-094 Merge3(base, ours, theirs)` 执行纯 Go 离线逐行三方合并：无行级重叠冲突时生成 `ActionMerge`（合并结果与磁盘一致时收敛为 `ActionSync`）并输出合并摘要；存在行级重叠冲突时返回 `Conflicted=true`、`Content=nil` 与冲突行区段 `ConflictLines`，保持磁盘原文件零破坏并写出 `.harness-new` 旁路参考文件与冲突行提示（`AC-090-2/E1`）。
   - 三方合并收敛后的托管文件在 `NextManifest.Managed` 中继续登记上游模板哈希（`TargetHash`），确保后续升级不会误判该文件“无本地修改”而静默覆盖用户保留的改动。
   - **否决方案**：派生外部 `git merge-file` 子进程并落地临时文件（引入临时文件清理风险与跨平台换行/不同版本 git 输出差异）；将 `<<<<<<<` 冲突标记直接写入原文件（破坏可执行配置/脚本且违背不静默破坏原文件承诺）；联网拉取远程 Git 历史或模板（违背 `NFR-001` 离线原则）。

## 后果

- **正向收益**：
  - 团队可在 `.claude/settings.json`、.codex/hooks.json 与 `.agents/hooks.json` 中自由维护自定义权限、环境变量、MCP 与第三方 hook，升级与日常 `cfg.02`/`doctor` 全程无冲突，同时保持全部 harness 门禁 hook 零降级且文件继续受 `gate.protect` 写保护。
  - 非重叠托管文本修改可通过本地 Git 历史离线自动三方合并，行级重叠冲突与浅克隆场景均确定性安全回退旁路模式。
  - 全系统**零新增模块依赖边**、`MOD-01`（`10/11`）与 `MOD-02`（`11/11`）扇出零增长、`EXT-02` 封闭核心 `MOD-11` 零改动。
- **代价与限制**：
  - `IF-093` 对用户 hook 配置文件重新序列化后会按确定性 2 空格按键排序格式化，JSON 注释（非标准 JSONC）不受支持并视为非法 JSON 拒写以防丢失。
  - 若浅克隆仓库截断了 `lastUpgradeCommit` 历史对象，三方合并自动降级为旁路模式，需人工核对 `.harness-new` 或拉取足够提交深度。
