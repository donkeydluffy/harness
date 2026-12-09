# ADR-036 批准链提交门禁与审批前用例校验

- Status: Proposed
- Relates: FR-065, FR-013, FR-019, FR-047, MOD-02, MOD-05, IF-014, IF-024

## 背景

Release 9 收尾暴露了两处制度缺口：

1. **绕过批准链直接提交**：`task.07` 只检查 `Status` 为 `InProgress` 的任务，而 `approve.01` 只输出告警、退出码仍为 0。当代理在未获批准的情况下修改了上游 PRD，然后直接把任务改为 `Done` 并携带 `Task: T-n` 提交时，`pre-commit` 与 `commit-msg` 钩子都会放行，把原本应该在写代码前完成的人工批准拖延到了提交之后。此外，不在 Claude Code / Codex 钩子环境中运行代理时，`gate` 的实时写前拦截不生效，git 钩子是唯一跨工具的强制防线。
2. **未来版本需求的用例缺口滞后暴露**：`prd.07` 按 AC-019-2/B2 跳过 `Release > Current-Release` 的需求。在早期批准 PRD 时，处于 `Active` 状态但属于未来版本的需求即便缺少 N 或 B/E 用例也会通过审批，直到该版本最后切换 `Current-Release` 时才突然报错。

## 决策

- **新增内置规则 `commit.06`（MOD-05，IF-014）**：对每个携带 `Task: T-n` 尾注且仓库存在第 2 版锁文件或 PRD 的改动集合（本地 `commit-msg` 钩子的暂存区、CI `harness check commits` 的提交范围），经 IF-028 `Chain` 校验 `T-n` 及其整条上游批准链均处于 `Approved` 状态，任一单位未批准或已失效时报告违规并阻断提交。带 `Change: CHG-n` 的纯文档提交没有 `Task` 尾注，不受阻断；既无第 2 版锁文件也无 PRD 的最小仓库不检查。已有 `.git/hooks/commit-msg` 调用 `harness check commit`，无需重新生成钩子即可生效。
- **扩展 `task.07` 覆盖新标 `Done` 的任务（MOD-05）**：`task.07` 声明需要 `InputGit`（非 git 仓库时安全跳过）。除继续检查所有 `InProgress` 任务外，在 git 仓库中对比 `HEAD` 版本的任务列表，对工作区为 `Done` 但在 `HEAD` 中尚未为 `Done`（含新增任务）的任务同样校验批准链与 `Open` 待澄清项。已在 `HEAD` 中为 `Done` 的历史任务不检查，避免后续修改需求导致无关历史任务报错。
- **扩展 `harness approve` 的批准前检查（MOD-02，IF-024）**：在 `unitViolations` 中对本次待批准的 `Status` 为 `Active` 且 `Release > Current-Release` 的需求单位，凡已编写至少一条未 Removed 用例的验收标准，均校验其同时具备至少一个未 Removed 的 N 用例和一个未 Removed 的 B 或 E 用例，缺失时按 `prd.07` 报告违规并拒绝批准。常规 `harness check prd` 保持 AC-019-2/B2 不变；尚未编写用例（0 条用例）的未来版本验收标准允许先批准路线图占位。

被否决的方案：

- 把 `approve.01` 改为违规而非告警：会破坏 AC-047-5（允许代理在实现过程中随时起草未批准的草稿而不影响当前无关任务）。
- 让 `task.07` 检查全部 `Done` 任务：每次在后续版本修改已有需求，所有历史上已完成的关联任务都会立即阻断 `harness check` 与 `pre-commit`，无法推进新版本。
- 让 `prd.07` 直接检查所有 `Release > Current-Release` 的需求：直接违背 AC-019-2/B2，阻止团队先在 PRD 中列出后续版本规划草案。

## 后果

- 代理在任何编辑器或 CLI 环境下修改了已批准需求后，必须先以 `Change: CHG-n` 提交或暂停等待人在终端 `harness approve`，无法再通过把任务直接改为 `Done` 来绕过 `pre-commit`、`commit-msg` 或 CI。
- `task.07` 读取 `HEAD` 版本的任务列表增加一次 git 读取（仅当存在 `Done` 任务且有 git 仓库时执行一次），开销可忽略。
- 未来版本的 `Active` 需求一旦开始编写用例，在 `harness approve` 时就会强制要求 N 与 B/E 齐全；尚未细化用例的未来版本规划保持 0 条用例占位即可。
