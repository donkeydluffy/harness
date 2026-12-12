# ADR-042 批准网页图文评审的模块边界与离线自绘 SVG 方案

- Status: Proposed
- Date: 2026-12-12
- Relates: FR-070, MOD-01, MOD-13, MOD-24, IF-068, FLOW-18

## 背景

`harness approve` 目前在终端输出待批准单位的纯文本逐行差异（`lineDiff`）。对于 PRD 文本尚可读，但对于架构设计（模块划分、依赖方向、扇出与稳定性、接口签名变更、调用流程、扩展点与封闭模块、ADR）、任务依赖 DAG、需求变更影响面与 UI Token 对比度，纯文本 diff 难以快速建立全局心智模型，导致人工评审成本高。同时 `harness` 坚持单二进制离线运行（`ADR-001`）与批准权严格归人（`ADR-018`、`FR-037`）的底线。

## 决策

1. **独立深模块 `MOD-24 preview` + CLI 直接编排**：
   - 新增 L2 能力模块 `MOD-24 preview`（`internal/preview/**`），仅依赖 `MOD-03 model`、`MOD-09 workspace`、`MOD-15 approval`、`MOD-21 design`，对外暴露唯一窄接口 `IF-068 Build`。
   - 由 `MOD-01 cli` 直接调用 `IF-068`（参考 `MOD-19 metrics` 与 `ADR-024`），同时服务 preview 子命令与 `harness approve --view`；不经 `MOD-02 app` 转发，避免突破 `MOD-02` 当前的 `maxFanOut: 11` 扇出上限且避免浅包装层。
2. **Go `html/template` + 自绘交互式 SVG（零外部 CDN/运行时）**：
   - 使用标准库 `html/template` 与纯 Go 拓扑分层布局直接生成自绘 SVG 与轻量内嵌 CSS/JS，输出单文件 HTML 至 `.harness/preview/<目标归一化名>.html`（已在 `.harness/` 忽略范围内，不污染仓库）。
   - 同一页面提供四个视图标签页（架构视图、任务 DAG、需求变更影响面、UI Token），按传入目标自动聚焦主视图；支持节点点击右侧详情抽屉、批准状态筛选与底栏精确批准命令一键复制。
3. **只读网页 + 终端批准确认红线**：
   - 评审页为纯静态本地文件，不启动本地写服务，不提供网页端“批准”按钮；`harness approve --view` 在交互终端确认前先调用 `IF-068` 打开网页，最终确认与写入 `harness.lock` 仍完全走 `IF-024`。
4. **产物阶段 skill 自动联动**：
   - 更新 `clarify`、`change`、`architect`、`plan` 四个 skill 模板（`MOD-13`），在检查通过、请人批准前自动执行 preview 子命令（带 `--open`）展示图文评审页。
5. **被否决的方案**：
   - 由大模型在 skill 中临时手写 HTML：非确定性、每次消耗大量 token，且易与锁文件/依赖图出现幻觉偏差。
   - 引入 Mermaid / elkjs 等外部 CDN 或内嵌大型前端构建产物：违背单二进制离线零依赖原则，显著增大二进制体积与前端构建复杂度。
   - 在本地起 HTTP 服务允许网页直接点击“批准”：削弱 `harness approve` 仅限人工交互终端的防线，增加代理伪造请求的攻击面。
   - 经 `MOD-02 app` 封装转发 `MOD-24`：会使 `MOD-02` 依赖数增至 12（突破 `maxFanOut: 11`），且违背深模块与接口隔离原则。

## 后果

- 离线、秒开、100% 确定性：网页展示的模块、依赖边、接口签名、任务 DAG 与批准状态均直接来自 `workspace.Snapshot` 与 `approval`，与检查引擎和锁文件完全一致。
- 依赖图保持无环且满足 DIP 稳定方向（`MOD-01` → `MOD-24` → `MOD-15`/`MOD-09`/`MOD-03`/`MOD-21`），无需豁免 `deps.05` 或调整 `maxFanOut`。
- 自绘分层布局针对中小型到百级模块清晰可读；若未来出现超大规模图，可在 `MOD-24` 内部平滑升级布局与缩放交互而不影响 `IF-068` 外部契约。
