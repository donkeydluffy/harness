# ADR-047 长产物归档、锁文件 v3 压缩正文快照与按需上下文提取

- Status: Proposed
- Date: 2026-12-16
- Relates: FR-075, MOD-01, MOD-02, MOD-05, MOD-06, MOD-09, MOD-11, MOD-13, MOD-15, IF-006, IF-009, IF-023, IF-029, IF-074, IF-075, IF-076, IF-077, FLOW-23

## 背景

`harness` 自举演进至 Release 16 后，仓库内产物与锁文件总计已膨胀至 2.11 MB：其中 `harness.lock` 达 1.15 MB（8,009 行），仅内嵌的 `units.*.text` 已批正文就占 690 KB（59.8%），263 个已完成任务 `T-*` 占 347 KB（30.1%）；同时 `docs/PRD.md`（237 KB）、`docs/tasks.md`（171 KB，263/263 全为 `Done`）与 `docs/progress.md`（189 KB）合计近 600 KB，既拖慢每次门禁的 `workspace.Load()` 反序列化，也让 AI 编程代理通读全量文档时遭遇上下文窗口退化。需要一套保持离线无 Git 兼容、零既有接口破坏且不增加核心模块扇出的长周期减重方案。

## 决策

1. **锁文件 v3 瘦身 + 受保护的按需压缩正文快照 `IF-074 TextStore`（`MOD-06 lock`）**：
   - 保持 `IF-006` 既有结构体与 `Read`/`Write` 签名零 Breaking 变更，在 `MOD-06` 新增 `IF-074 TextStore`（`TextStoreFile = ".harness/approved-texts.json.gz"`、`ReadTexts`、`WriteTexts`、`Lock.WriteV3`）。
   - `version: 3` 主锁文件 `harness.lock` 的 `units` 仅保留 `{hash, upstream, by, at}`，省略 `text` 字段；活跃单位的已批正文经字典序 JSON + 固定零时间戳 gzip 头确定性压缩（`NFR-001`）写入 `.harness/approved-texts.json.gz`（随仓库提交，列入 `MOD-11 gate` 的受保护文件），已归档 `Done` 任务的正文从压缩快照中裁剪释放。
   - **热路径零解压**：`MOD-09 workspace.Load` 仅读取轻量 `harness.lock`，绝不解压 `.gz`；仅在 `MOD-15 approval` 的 `PendingIn`/`CascadePendingIn`（供 `approve`、`preflight`、`preview` 展示逐行差异）中通过 `MOD-15` 既有对 `MOD-06` 的依赖按需调用 `ReadTexts` 回填 `Pending.Before`。快照缺失或损坏时常规检查不受影响，差异展示优雅降级提示。
   - `Read` 向后兼容 `version: 1/2/3`；`harness lock`（`IF-023`）与 `harness archive`（`IF-075`）自动将 `version: 2` 平滑迁移为 `version: 3`。
2. **只读归档目录与 `IF-075 Archive`（`MOD-02 app`）**：
   - 扩展 `MOD-09 workspace` 识别归档目录 `docs/tasks/archive/release-*.md` 与 `docs/progress/archive/*.md`，在快照中提供轻量已归档任务编号表供 `MOD-05` 唯一性校验使用（禁止活跃 `docs/tasks.md` 复用已归档 `T-n`），但不将归档任务载入活跃批准单位列表。
   - 新增 `IF-075 Archive`（`harness archive --release <R> [--only-done] [--dry-run]`），将目标版本已完成任务与对应进度条目迁入只读归档文件，并同步调用 `WriteV3` 裁剪已归档任务正文；若目标版本存在未完成任务且未指定 `--only-done` 则拒绝归档。
3. **保哈希 PRD 分片辅助 `IF-076 ShardPRD`（`MOD-02 app`）**：
   - 复用 `MOD-09` 已支持的 `docs/prd/*.md` 一级分片能力，新增 `IF-076 ShardPRD`（`harness shard prd [--by release|group] [--dry-run] [--force]`），按原文逐行迁移 `### FR-nnn` 段落至分片文件并在 `docs/PRD.md` 留下分片索引，保证每条已批准 `FR-n` 的规范化内容哈希不变、不触发无意义的批准失效。
4. **按需上下文提取与实体索引 `IF-077 Context`（`MOD-02 app`）**：
   - 新增只读接口 `IF-077 Context`（`Index(root, format)` 与 `Context(root, id, format)`），对应 `harness index` 与 `harness context <实体编号>`，按追溯图计算目标实体的最小上下游依赖锥与命中术语，供代理替代全量通读文档；同步更新 `implement`、`review`、`plan`、`architect`、`change` 五个 skill 模板（`MOD-13`）。
5. **被否决的方案**：
   - 将已批正文改存为 Git Blob OID 并在 diff 时调用 `git cat-file`：在无 Git 目录（如后续产品经理纯文档工作区）、浅克隆 CI（`--depth=1`）或 `git gc` 清理未提交游离对象时会丢失差异基线，违背无 Git 降级可用约束。
   - 在 `workspace.Load` 中默认解压 `.harness/approved-texts.json.gz`：导致每次 PreToolUse/PostToolUse 门禁白白承受解压开销，削弱瘦身带来的热路径性能收益（`NFR-003`）。
   - 把归档任务与活跃任务混入同一 `ArtifactGlobs` 并继续作为常规批准单位校验：无法减少每次门禁的文档解析与批准图计算负载。

## 后果

- 零新增模块依赖边（`MOD-02`、`MOD-05` 扇出保持 `11/11`，`MOD-06` 保持 `Tier 0` `I = 0.00`，`MOD-24` 经 `MOD-15` 自动兼容 v3 差异展示）。
- 主锁文件体积与 Git Diff 噪音大幅下降，归档完成后主锁文件与压缩正文快照总大小较 v2 缩减超过 50%，热路径加载耗时进一步降低。
- 代理通过 `harness index` 与 `harness context <ID>` 按需加载最小上下文锥，有效缓解长周期项目中的上下文膨胀问题。
