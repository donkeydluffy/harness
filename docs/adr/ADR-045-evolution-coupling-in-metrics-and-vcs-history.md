# ADR-045 演进耦合观测归属 MOD-19 与零破坏性历史查询接口

- Status: Proposed
- Date: 2026-12-14
- Relates: FR-073, MOD-01, MOD-05, MOD-07, MOD-09, MOD-14, MOD-19, MOD-24, IF-070, IF-071, FLOW-21

## 背景

`FR-073` 要求基于 Git 滑动窗口与任务历史计算模块演进事实、模块间变更共现对（`implicit`、`crossOwner`）与热点认知负载告警，并同时服务三个入口：`harness stats --evolution`（`MOD-01`）、非阻断诊断规则 `evo.01`/`evo.02`（`MOD-05`）与架构评审页演进叠加层（`MOD-24`）。其中 `evo.02` 依赖近 30 天门禁/检查拦截次数 `blocks30d`（来自 `.harness/events.jsonl`，归 `MOD-19`）。同时，本仓库 `MOD-02 app` 扇出已达 `stability.maxFanOut: 11` 上限，`MOD-05 builtin` 扇出为 `10`，且 `IF-007 Repo` 已锁定，修改其签名会触发 Breaking CHG 并影响既有测试替身。

## 决策

1. **演进观测归入 `MOD-19 metrics`，不新增模块**：
   - `MOD-19 metrics` 原已负责 `FR-028`/`FR-032` 的事件日志与“只列事实不打分”模块健康报告，新增 `IF-071 Evolution`（`AnalyzeEvolution(s, opt)` 与 `Evolution(root, opt)`）自然延展同一职责，可直接读取本模块 `IF-044` 的 `.harness/events.jsonl` 计算 `blocks30d`。
   - `MOD-19` 新增依赖 `MOD-07`（Tier 0，`I = 0.00`）与 `MOD-14`（Tier 0，`I = 0.00`，判定非测试源文件）；`MOD-05` 与 `MOD-24` 新增依赖 `MOD-19`，`MOD-01` 原已依赖 `MOD-19` 无需新增依赖，`MOD-02` 完全不改动。
   - 依赖图核算：`MOD-19` 变为 `out = 4, in = 3 (MOD-01/05/24)`、`I = 0.57`；`MOD-05` `Fan-Out = 11`（≤ `maxFanOut: 11`）、`I = 0.92 > 0.57`；`MOD-24` `out = 7, in = 1`、`I = 0.88 > 0.57`；全图无环、无需调高 `maxFanOut`、无需新增 `Exempt-Stability`。
2. **`MOD-07 vcs` 新增独立窄接口 `IF-070 History`（单次 `git log` 批量拉取，零 Breaking CHG）**：
   - 不修改已锁定的 `IF-007 Repo` 签名，改为在 `MOD-07` 新增可选接口 `HistoryReader`（`RecentHistory(limit int) ([]CommitEntry, error)`）与包装函数 `RecentHistory(r Repo, limit int)`。
   - 内部以单次 `git log -n <limit> --numstat --format=...` 一次性获取提交哈希、作者标识、提交信息、尾注与文件增删行数，避免对 200 次提交逐条派生数百次 `git diff-tree` 子进程导致的性能退化（满足 `NFR-003`），同时保持零第三方 git 库依赖（`ADR-003`）。
3. **规则归属 `MOD-05 builtin` 并严格只列事实不打分**：
   - `evo.01` 与 `evo.02` 放在 `MOD-05 builtin`（符合 `EXT-03`，由 `app.RegisterRules` 统一注册，并在 `testdata/evo.01/`、`testdata/evo.02/` 维护违规与合规样本），直接调用 `IF-071 AnalyzeEvolution` 复用已加载的 `workspace.Snapshot`，避免重复加载快照。
   - 两条规则默认 `Warn: true`（不阻断 `pre-commit` 与任务完成），样本不足或非 git 仓库静默跳过；所有输出仅列客观事实数值与操作建议，不计算黑盒综合分。
4. **被否决的方案**：
   - 新增独立演进模块（`evolution`）：因 `blocks30d` 与 `harness stats` 同属 `MOD-19`，强拆会造成 `MOD-19` 与新模块职责割裂或循环依赖，且同样占用 `MOD-05` 的第 11 个扇出名额。
   - 在 `IF-007 Repo` 接口中直接新增 `RecentCommits` 方法：触发已锁定接口的 `Breaking:` CHG 并破坏既有 `vcs.Repo` 测试替身；违背接口隔离原则（ISP）。
   - 将 `evo.01`/`evo.02` 放在 `MOD-19` 中绕过 `MOD-05` 注册：会导致仅调用 `app.Check` 的路径缺少演进规则，若让 `MOD-02` 注册则会使 `MOD-02` 扇出增至 12 突破 `maxFanOut: 11`。

## 后果

- `harness stats --evolution`、`evo.01`/`evo.02` 与 `harness preview` 演进叠加层共享单一事实计算引擎 `IF-071`，三处数据口径 100% 一致。
- 滑动窗口 200 次提交历史查询仅派生 1 次 `git` 子进程，满足 `NFR-003` 性能约束。
- 既有 `IF-007`、`IF-044`、`IF-045` 零 Breaking CHG；`MOD-05` 达到当前 `maxFanOut: 11` 上限，后续若再为 `MOD-05` 引入新模块依赖需先评估拆分或上调阈值（延续 `ADR-022`）。
