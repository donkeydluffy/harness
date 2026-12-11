# ADR-039 阶段提交与任务提交门禁

- Status: Proposed
- Relates: FR-067, FR-012, FR-013, FR-047, MOD-05, MOD-11, IF-014, IF-017

## 背景

实战中发现两处流程门控缺失：

1. **跨阶段未提交连做**：`gate.write` 对 `docs/**` 无条件放行，代理可以在 PRD 尚未批准提交时直接修改 `docs/architecture/`、`docs/adr/` 与 `docs/tasks.md`，把原本分阶段评审的流程压缩为一次性大改，绕过阶段评审边界。
2. **跨任务未提交连做**：`gate.write` 只校验当前写入路径是否落在当前 `InProgress` 任务范围内，不检查工作区是否残留上一个任务的未提交源码或新标 Done 任务。代理可以在未提交上一任务的情况下直接把下一任务改为 `InProgress` 并继续改源码，导致多个任务的改动混杂在同一工作区。

## 决策

- **阶段提交门禁（MOD-11，IF-017）**：在 git 仓库中，`gate.write` 通过 `s.Repo.DiffFiles("HEAD")` 检查工作区相对 `HEAD` 的未提交改动（无 `HEAD` 或非 git 仓库时安全跳过）：
  - 若 `docs/PRD.md` 或 `docs/prd/**` 存在未提交改动，拒绝写入 `docs/architecture/**`、`docs/adr/**`、`docs/tasks.md` 与源码；
  - 若 `docs/architecture/**/*.md` 或 `docs/adr/**/*.md` 存在未提交改动，拒绝写入 `docs/tasks.md` 与源码；`docs/architecture/` 与 `docs/adr/` 同属架构阶段允许同批修改并提交（满足 `adr.03`）；`docs/architecture/interfaces.txt` 属接口快照产物不触发阶段阻断。
- **未来版本接口在拆任务前豁免 `if.01`（MOD-05，IF-014）**：`if.01` 跳过 `Covers` 全部属于 `Release > Current-Release` 的接口，使架构阶段可在尚未拆分任务时独立通过 `harness check` 并提交。
- **任务提交门禁（MOD-11，IF-017）**：在 git 仓库中，写入 `docs/tasks.md` 将某任务新设为 `InProgress` 或写入源码路径前：
  - 对照 `HEAD` 中的 `docs/tasks.md`，若工作区存在相对 `HEAD` 新标为 `Done` 且尚未提交的任务，拒绝启动另一任务；
  - 通过 `s.Repo.DiffFiles("HEAD")` 过滤掉 `docs/`、`.harness/`、`harness.lock`、生成文件（`workspace.RegeneratedFiles` 及代理配置文件）后，若仍存在不属于目标 `InProgress` 任务 `Scope` 的未提交源码文件，拒绝启动或写入目标任务。

被否决的方案：

- 用本地状态文件记录当前所处阶段：违背 ADR-017（阶段状态易与 git 真实工作区脱节）；直接以 git 相对 `HEAD` 的工作区差异作为唯一真相更简洁可靠。
- 禁止 `docs/architecture/` 与 `docs/adr/` 同批修改：会与 `adr.03`（架构结构变更与 ADR 须在同一提交）冲突。

## 后果

- 代理无法跳过“改 PRD → 批准提交 → 改架构/ADR → 批准提交 → 拆任务 → 批准提交 → 逐任务实现并提交”的顺序。
- 每个任务实现完毕必须独立提交后才能启动下一个任务，保证提交粒度与任务范围严格对齐。
- 复用已有的 `IF-007`（`DiffFiles("HEAD")` 与 `FileAt("HEAD", ...)`），不新增模块依赖或外部接口。
