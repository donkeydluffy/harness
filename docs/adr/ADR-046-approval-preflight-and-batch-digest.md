# ADR-046 批准前只读预检的物理隔离与批次校验码机制

- Status: Proposed
- Date: 2026-12-16
- Relates: FR-074, MOD-01, MOD-02, MOD-11, MOD-13, MOD-15, MOD-24, IF-024, IF-068, IF-072, IF-073, FLOW-22

## 背景

`harness approve`（`IF-024`）内置的批准前校验管线（`unitViolations`、`approveCaseViolations`、`approveChecks`、上游批准链硬阻断与 `reusedCoversHint`）比常规 `harness check` 更严格，但首行要求交互式终端（`ErrNotInteractive`）且依赖 `awaitAgent()` 等待 `.harness/snap/` 清空（`ADR-018`）。AI 编程代理在非交互终端下无法提前演练该管线，常导致人切换终端执行 `harness approve` 时被专属规则打回。同时，`harness check approve` 已被既有规则前缀 `approve.*` 占用，而 `gate.AfterAllowed`（`MOD-11`）放行单条纯 `harness` 命令更新 `harness.lock`，必须严防只读预检引入写锁越权或预检后偷改（TOCTOU）漏洞。

## 决策

1. **独立只读顶层命令 `harness preflight` + 只读别名 `harness approve --dry-run`**：
   - 新增顶层只读子命令 `harness preflight [--cascade] [--json] <产物或单位>`（与 `harness preview` 对称），彻底避开与 `harness check approve`（`approve.*` 规则前缀）的语法冲突。
   - 在 `MOD-01 cli` 的 `approveCmd` 中同步支持 `--dry-run` 直觉别名，在参数解析阶段直接路由至只读接口 `IF-073 Preflight`，永不进入 `IF-024 Approve`、不创建 `Terminal`、不触发 `awaitAgent()`；若同时传入 `--dry-run` 与 `--view` 则直接返回参数错误（退出码 2）。
2. **物理隔离的纯只读编排接口 `IF-073 Preflight`（`MOD-02 app`）**：
   - 在 `MOD-02` 新增 `IF-073 Preflight(root, target string, cascade bool) (PreflightReport, error)`，与 `IF-024 Approve` 共享内部待批单位计算、临时快照试算、未来版本 Active 需求用例完整性校验（`AC-065-3`）、上游未批/失效硬阻断、批准前自定义规则（`AC-046-7`）与复用提示，但签名不接收 `Terminal` 且永不调用写锁方法。
   - 预检输出显式声明“仅校验规则与上游链，未写入 harness.lock；需求与设计语义仍须人工评审”，并输出新增/修改/失效计数与级联影响数。
3. **跨入口单一真源的 8 位批次校验码 `IF-072 BatchDigest`（`MOD-15 approval`）**：
   - 在 `MOD-15` 新增纯函数 `IF-072 BatchDigest(pending []Pending) string`：按待批单位编号字典序拼接 `(ID, Hash, 排序后的 Upstream 哈希)` 并取 SHA-256 前 8 位小写十六进制。
   - `MOD-02`（`IF-073 Preflight` 与 `IF-024 Approve` 终端确认提示）和 `MOD-24`（`IF-068 Build` 评审页底栏）均直接调用 `IF-072`，无需新增任何模块依赖，保证三端校验码严格一致；真实 `harness approve` 始终现场重算并由人工确认，绝不提供 `--yes` 或从预检文件直接批准的参数。
4. **门禁纵深防御与流程 skill 衔接**：
   - `MOD-11 gate` 的 `gate.command`（`IF-017`）拦截代理直接执行不带 `--dry-run` 的 `harness approve` 命令并提示改用 `harness preflight`，同时放行 `harness preflight` 与 `harness approve --dry-run`。
   - `MOD-13 scaffold` 更新 `clarify`、`change`、`architect`、`plan` 四个产物阶段 skill 模板，要求在 `harness preview --open` 与交由人批准前先执行 `harness preflight <目标>` 确认 0 阻断并附上批次校验码。
5. **被否决的方案**：
   - 重载 `harness check approve <target>`：`harness check` 的位置参数语义为规则前缀列表，`harness check approve prd` 会与同时跑 `approve.*` 和 `prd.*` 规则冲突，破坏向后兼容。
   - 在 `IF-024 Approve` 内增加 `dryRun bool` 参数并复用同一函数：一方面触发已锁定接口 `IF-024` 的 Breaking 变更，另一方面将只读路径与 `awaitAgent()`、`lock.Write` 耦合在同一控制流，存在未来重构误放行写锁的安全风险。
   - 引入保存预检计划文件并允许 `harness approve --from-plan` 免确认：制造 TOCTOU 漂移与橡皮图章风险，违背批准权严格归人的核心底线（`ADR-018`、`ADR-042`）。

## 后果

- 零新增模块依赖边，零 `IF-024`/`IF-068` Breaking 变更，`MOD-02` 与 `MOD-05` 扇出维持 `11/11` 不变。
- 代理在非交互终端中无需等待 `.harness/snap/` 即可完整预演批准校验管线，消除人机切换终端后的校验返工。
- 三端一致的 8 位批次校验码与 `gate.command` 拦截形成纵深防线，确保人确认批准的正是刚评审过的精确批次。
