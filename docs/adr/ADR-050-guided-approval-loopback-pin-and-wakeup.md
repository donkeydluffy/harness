# ADR-050 全量拓扑引导批准、回环 PIN 审批会话与只读等待唤醒机制

- Status: Proposed
- Date: 2026-12-17
- Relates: FR-070, FR-082, FR-083, NFR-001, MOD-01, MOD-02, MOD-09, MOD-11, MOD-13, MOD-15, MOD-19, MOD-23, MOD-24, IF-010, IF-017, IF-024, IF-044, IF-061, IF-068, IF-072, IF-073, IF-085, IF-086, IF-087, FLOW-30, FLOW-31, ADR-042, ADR-046

## 背景

既有 `harness approve`（`IF-024`）与 `harness preflight`（`IF-073`）均要求人工手动指定单个 `<产物或单位>`；即便使用 `--cascade`（`ADR-040`），人仍须先猜中正确的上游起点，且整棵下游会被打包为单一确认批次，无法按拓扑顺序逐批审阅、逐批落盘或跳过局部上游，也无法在首次确认前一次性暴露队列末尾的规则违规。另一方面，`ADR-042` 曾因防止代理伪造本地 HTTP 请求而规定评审页严格静态只读，并要求人手动回到终端逐条输入确认后再回到对话通知模型继续，整体人机交接摩擦高。同时，`MOD-02 app` 与 `MOD-05 builtin` 均已处于 `maxFanOut = 11` 上限，`NFR-001` 仍要求检查与门禁路径 100% 离线、零外发网络请求，批准权仍必须严格归人（`ADR-018`、`FR-037`）。

## 决策

1. **全量拓扑队列与交互前全局试算预检（`IF-085`、`IF-086`，零新增 `MOD-02` 依赖边）**：
   - 在 `MOD-15 approval` 新增纯只读接口 `IF-085 PlanPending`：汇总全项目未批准与批准失效单位（忽略 `approve.01` 豁免的历史 `Done` 任务级联失效），执行全局 Kahn 拓扑排序与成环检测；默认按 `(拓扑层, 文件)` 聚类为有序批次（存在跨文件依赖交错时自动拆分为前后批次，确保批内及批间零上游缺口），`--by-unit` 时按拓扑序逐单位拆分，并为每批计算 8 位 `BatchDigest`（`IF-072`）与前置批次依赖列表 `DependsOn`。
   - 在 `MOD-02 app` 新增编排接口 `IF-086 GuidedApprove`（保持 `MOD-02` 扇出 `11/11` 不变）：
     - `PreflightAll` 将全队列待批单位一次性写入 `provisionalSnapshot` 试算全部批准前规则（文档规则、`AC-065-3`、`AC-046-7` 与复用提示），消除因上游排在同队列前置批次产生的假性 `approve.01` 报错，提前暴露全部真实阻断违规与成环引用。
     - `NewGuidedSession` 与 `ApproveGuided` 封装有状态批次控制器（`ApproveCurrent` / `SkipCurrent` / `Summary`）：每批写入前现场重载快照、等待活跃代理命令（`AC-056-1`）、复核 `BatchDigest` 防漂移并立即持久化 `harness.lock` v3 与正文快照；跳过上游批次时沿 `DependsOn` 自动将传递依赖的下游批次标为跳过并写明上游编号；终端口径通过可选扩展接口支持 `y` / `s` / `q`，不修改 `IF-024` 既有签名。

2. **修订 `ADR-042` 只读网页边界与 `NFR-001` 静态网络检查：本机回环 4 位 PIN 审批会话（`IF-087`，DIP 反转隔离）**：
   - 在 `MOD-24 preview`（仅由 `MOD-01 cli` 导入，不污染 `MOD-02`/`MOD-04`/`MOD-05`/`MOD-11`/`MOD-15`）新增 `IF-087 ServeApproval`：通过依赖倒置接收 `ApprovalController` 接口（由 `MOD-01` 适配 `IF-086` 的 `*app.GuidedSession`），使 `MOD-24` 永不直接写锁文件、不新增对 `MOD-02`/`MOD-06` 的依赖（维持扇出 `7/11`）。
   - 仅当人在交互终端执行 `harness approve`（过 `IsInteractive()` 与 `gate.command` 双重人机门禁）且未传 `--no-view` 时，临时监听本机回环地址 `127.0.0.1:0`（零外发网络请求）。在静态测试 `TestCheck_AC_N001_1_E1` 中，除 `MOD-20 audit` 外仅额外放行 `MOD-24 preview` 引入网络标准库，同时静态断言 `MOD-24` 仅允许本机回环监听、严禁调用任何外发客户端接口（如 `http.Get`/`http.Post`/`http.DefaultClient`/`net.Dial`）。
   - 四层防代理伪造防线：（a）仅人工交互终端可启动；（b）内存中生成 256 位随机令牌，不落盘，仅经浏览器 URL fragment（`#token=...`）传递；（c）内存中生成 4 位数字一次性 PIN，仅输出到人工终端且不写入任何文件，页面提交解锁前拒绝全部写接口，连续输错 5 次立即锁定并终止会话（退出码 1）；（d）仅开放当前队列首位批次提交，提交前现场复核 `BatchDigest` 防 TOCTOU 漂移，会话空闲 15 分钟自动关闭服务；浏览器打开失败自动关闭监听并回退终端 `ApproveGuided`。
   - `harness preview` 的默认打开行为由 `MOD-01 cli` 依据交互终端检测（TTY 且非 `CI=true`）与 `--no-open`/`--open` 计算 `Options.Open` 后传入 `IF-068 Build`，保持 `IF-068` 零破坏兼容。

3. **跨代理自动唤醒与完成钩子（harness wait-approve + `approve_complete` 事件 + `onApproveComplete`）**：
   - 依据 `ADR-024` 事件日志归口 `MOD-01 cli` 的既有约定，由 `MOD-01` 在每次 `approve` 会话写入后经 `IF-044 Append` 向 `.harness/events.jsonl` 追加 `approve_complete` 事件（可选附带 `approved`/`skipped`/`remaining` 字段，零破坏兼容 `IF-044`）。
   - `MOD-09 workspace` 在 `IF-010 Config` 追加可选字段 `onApproveComplete`；`MOD-01 cli` 新增对 `Tier 0` 基础层 `MOD-23 shell` 的依赖（扇出由 `9/11` 升至 `10/11`，严守 `Tier 4 → Tier 0` 稳定方向且不超 `maxFanOut = 11`），当全部待批清零且配置了 `onApproveComplete` 时经 `IF-061` 执行该命令（默认超时 30 秒，标准输入传入摘要 JSON），命令失败或超时仅告警并记录事件日志，绝不回滚已写入的 `harness.lock`。
   - 在 `MOD-02`（`IF-086`）新增严格只读函数 `WaitApprove` 对应命令 harness wait-approve [--timeout <时长>] [--json]（默认 `30m`，不写锁文件、不依赖特定代理私有进程协议）；`MOD-11 gate` 放行只读的 harness wait-approve 而继续硬拦截不带 `--dry-run` 的无参 `harness approve`；`MOD-13 scaffold` 更新 `clarify`、`change`、`architect`、`plan` 四个产物阶段 skill，引导代理在完成无参 `harness preflight` 后后台启动 harness wait-approve，人批完后由宿主框架原生后台任务完成通知自动唤醒模型续跑。

4. **被否决的方案**：
   - **把本地 HTTP 服务直接放进 `MOD-02 app`**：会使 `net/http` 污染所有依赖 `MOD-02` 的入口与测试边界，且违背 `MOD-24` 负责页面与浏览器交互的单一职责。
   - **省略终端 4 位 PIN，仅依赖 URL fragment 令牌**：面对具备本地浏览器自动化或进程读取能力的代理时，仅靠 URL 参数可能被读取重放；终端打印的一次性 4 位 PIN 与 5 次错锁构成独立的人机确认通道。
   - **在 `MOD-02 app` 内直接新增对 `MOD-19`/`MOD-23` 的依赖执行事件记录与外部钩子**：会直接突破 `MOD-02` 当前 `11/11` 的 `maxFanOut` 上限，且与 `ADR-024`（事件日志在 `MOD-01` 记录）冲突。
   - **通过向宿主代理终端 stdin 强行注入文本或调用各代理私有 API 实现续跑**：不同代理（Claude Code、Codex、Antigravity）会话协议差异大且在活跃终端注入易冲突；采用严格只读的 harness wait-approve 利用宿主通用后台任务完成唤醒机制，同时以 `onApproveComplete` 钩子保留对接特定代理 API 的声明式出口。

## 后果

- 零 Breaking 接口变更（`IF-010`、`IF-024`、`IF-044`、`IF-068`、`IF-072`、`IF-073` 签名全部保持稳定），`MOD-02`、`MOD-05`、`MOD-15`、`MOD-24` 扇出零增长，仅 `MOD-01` 增加 1 条指向 `Tier 0` `MOD-23` 的稳定边（`10/11`）。
- 人工审批从“反复猜起点、遇错返工、批完手动催模型”升级为“全局预检零假阳性 → 浏览器自动打开 4 位 PIN 按序逐批确认 → 批完后台只读命令自动唤醒模型续跑”。
- `NFR-001` 的离线与零外发网络请求承诺仍由静态测试硬守护，回环服务仅限人工交互会话期间临时存活于 `127.0.0.1`。
