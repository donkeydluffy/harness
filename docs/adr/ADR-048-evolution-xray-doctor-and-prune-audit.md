# ADR-048 演进剖析、只读环境诊断与无用代码候选审计的零增边分层设计

- Status: Proposed
- Date: 2026-12-16
- Relates: FR-076, FR-077, FR-078, MOD-01, MOD-02, MOD-13, MOD-19, IF-071, IF-078, IF-079, IF-080, FLOW-24, FLOW-25, FLOW-26

## 背景

Release 16 与 Release 17 完成后，`harness` 已具备演进耦合观测底座（`IF-071`）、只读批准预检（`IF-073`）与按需上下文提取（`IF-077`），但全生命周期仍存在三处高频痛点：（1）`MOD-19` 的模块演进观测停留在模块粒度，`Blocks30d` 未按规则编号拆解且缺少单模块文件级共现剖析与 `evolve` 演进引导；（2）新工程首次接入缺少一次性的只读环境/工具链/钩子诊断命令与严守 `harness.json` 写保护红线的 `init` 引导 skill；（3）需求或模块退场（`Status: Removed`）后缺少零外部依赖的确定性孤儿源码、失效锚点、死测试与幽灵依赖扫描及防误删 `prune` 清理引导。同时，`MOD-02 app` 与 `MOD-05 builtin` 均已达到 `maxFanOut = 11` 上限，新增能力不得引入新的模块依赖边或破坏既有门禁红线。

## 决策

1. **在 `MOD-19 metrics` 内收口全部只读统计与静态事实审计（零新增模块边）**：
   - `MOD-19` 属于 `Tier 2` 只读事实观测层，现有依赖（`MOD-04`、`MOD-07`、`MOD-09`、`MOD-14`，扇出仅 `4/11`）已完全覆盖 Git 历史、事件日志、工作区快照与全部 8 门语言分析器/依赖清单解析器。
   - **演进观测增强（`FR-076`）**：在 `IF-071` 的 `ModuleEvolution` 结构体零破坏追加 `BlocksByRule map[string]int`（从 `.harness/events.jsonl` 按规则编号聚合近 30 天拦截），并新增 `IF-078 ModuleXRay`（`XRay(root, moduleID, opt)`）针对单个目标模块下钻计算滑动窗口内的文件变更热点与文件级共现对（沿用排除 `Kind: mechanical` 与超广跨模块提交口径，只列事实不打分）。
   - **7 类确定性无用代码候选审计（`FR-078`）**：新增只读接口 `IF-080 Prune`（`Prune(root)`），基于 `workspace.Snapshot` 与 `MOD-14 lang` 的分析器/清单解析器确定性扫描 `orphan-source`、`stale-anchor`、`unused-interface`（自动排除 `EXT-n` 扩展点与入口模块）、`orphan-event`、`dead-test`、`ghost-dep`（排除计划中无源文件模块）与 `unused-dep` 共 7 类候选；严格只读、零外部网络/工具调用、仅报告事实候选（退出码恒为 0）。
2. **在 `MOD-02 app` 新增只读环境诊断 `IF-079 Doctor`（零新增模块边）**：
   - 复用 `MOD-02` 既有对 `MOD-09`（`IF-009`、`IF-010`、`IF-062`）与 `MOD-13`（`IF-021 Expected`）的依赖，结合标准库 `os.Stat` 与 `exec.LookPath` 实现 `IF-079 Doctor(root)`，确定性检查 Git 仓库与本地钩子、`harness.json` 及子工程 `cwd`、各声明语言工具链可执行性、代理钩子一致性与 `start`/`smoke` 配置，返回 `pass`/`warn`/`fail` 结构化报告（有 `fail` 时退出码 1，否则 0，严禁自动写任何文件）。
3. **在 `MOD-13 scaffold` 新增三个全生命周期引导 skill（`evolve`、`init`、`prune`）**：
   - `evolve/SKILL.md`：串起五源只读诊断、证据→演进动作决策矩阵、冷模块/样本不足不动红线、机械重构标记 `Kind: mechanical` 及 `harness preflight` + `harness preview --open` 审批闭环。
   - `init/SKILL.md`：严守 `gate.protect` 禁止代理直接编辑 `harness.json` 红线，先探测语言清单并运行环境诊断，输出精确 `harness init` 命令与人工配置片段，复检通过后衔接 `clarify`。
   - `prune/SKILL.md`：严守两阶段安全清理红线——第一阶段只读审计并输出分级《清理候选清单》经人确认，严禁未经确认直接批量删代码；第二阶段删前先核对 `CHG`（破契约须 `Breaking:`）与 ADR、保护动态注册入口与 `EXT-n`，按单任务小切片删除并跑通验证。
4. **被否决的方案**：
   - 将 `IF-080 Prune` 放进 `MOD-02 app` 或新建独立 prune 模块：放进 `MOD-02` 需要新增 `MOD-02 -> MOD-14` 依赖边，突破 `maxFanOut = 11` 触发 `deps.06`；为单一只读扫描功能新建独立模块会增加入口层扇出且与 `MOD-19` 的静态观测职责重叠。
   - 在 `init` skill 中放宽 `gate.protect` 允许代理直接修改 `harness.json`：违背 `ADR-040` 防篡改红线，代理可能借机削弱 `sensitivePaths`/`dangerousCommands`/`rules`。
   - 在无用代码审计命令中提供 `--fix` 自动删除源码：静态文件级分析无法覆盖反射/插件动态入口，自动删代码风险过高且绕过 `CHG`/任务审批链路。

## 后果

- 零新增模块依赖边（`MOD-02`、`MOD-05` 保持 `11/11`，`MOD-19` 保持 `4/11`，`MOD-01` 保持 `9/11`），全部新增接口均为零破坏增量扩展。
- `evolve`、`init`、`prune` 三个 skill 补齐新工程起步、持续演进与退场清理的完整闭环，同时全面守住只读诊断、人工批准与配置写保护红线。
