# MOD-24 preview 详细设计

- Status: Draft

## 职责与边界

- **职责范围（In-Scope）**：`MOD-24` 属于 `Tier 2 能力层`（路径覆盖 `internal/preview/**` 与 `design/**` 内嵌设计资产），负责：（1）从项目只读快照提取架构、质量场景树、领域事件与异步流、演进耦合与热点事实、任务、需求与 UI Token 数据，以 C4 Model 官方样式渲染单文件离线 HTML 评审工作台（`IF-068`）；（2）在人工交互终端执行无参 `harness approve` 时启动仅监听本机 `127.0.0.1` 的临时回环审批会话服务（`IF-087`），提供 256 位内存随机令牌与终端 4 位一次性 PIN 解锁、拓扑批次顺序锁定与图文审阅确认界面，并通过依赖倒置接口将确认/跳过指令委托给调用方传入的控制器执行（ADR-050）。
- **非职责边界（Out-of-Scope）**：绝不发起任何外发网络请求（严禁调用 HTTP 客户端或拨号连接外部地址，`NFR-001`）；不直接读写任何产物文件或 `harness.lock`（锁文件持久化、TOCTOU 校验与跳过传播严格归 `MOD-02` `IF-086`）；不自行解析 Git 历史或计算变更共现（委托 `MOD-19` `IF-071`）；不引入任何外部 CDN 资源（ADR-042、ADR-043、ADR-044、ADR-045、ADR-050）。

## 实现要点

- **三层 UI Token 内嵌与 HTML 变更约束（`design/**`、`internal/preview/template.html`）**：`design/tokens.json` 定义 Primitive → Semantic 三层 W3C DTCG Token 与 `$extensions.harness.dark` 深色主题，经 `harness ui build` 生成 `design/tokens.css` 与 `design/tailwind.theme.js`，通过 `design/embed.go` 内嵌至单二进制。Release 16 新增质量场景树视图、领域事件通道叠加层、异步虚线时序箭头与演进热力叠加层均涉及离线 HTML/CSS/SVG/JS 输出变更，全部新增样式与 SVG 编码必须 100% 引用 `design/tokens.json` 语义 token（并采用非纯色双重编码：角标数值 + 边框阶梯样式 + 虚线图案），通过 `harness check ui` 对比度与规范扫描。
- **双维度区分与可衡量分层**：将 `C4-1`~`C4-4`（宏观到微观缩放维度）与 `Tier 4`→`Tier 0`（单向依赖架构分层维度）彻底分离；`C4-2` 在左侧容器脊柱展示各层可衡量准入标准，静止态零冗余曲线，悬停/单击时动态绘制带 `IF-n` 标签的上下游调用连线并标注节点角色。
- **质量场景树视图（FR-071，ADR-043）**：新增独立视图标签页/面板，复用 `MOD-09` 的质量场景四元组与隐式适应度绑定解析，并经 `MOD-04`（`IF-012`）与 `MOD-17`（`IF-036`）对已绑定内置/自定义规则子集执行确定性轻量评估，按 `Attribute` 分组展示每条 NFR 的优先级、四元组、适应度函数列表与守护状态徽章（通过/告警/失败/人工豁免/未绑定）；无声明 `Attribute` 时按默认分类归组（如 `Type: Scenario` 归 `Modifiability`）。
- **领域事件通道与异步时序（FR-072，ADR-044）**：仅当项目存在 docs/architecture/events.md 时启用架构视图的领域事件通道叠加开关，无事件文档的项目静默隐藏空控件；模块详情抽屉新增“发布的领域事件 / 订阅的领域事件”清单；`FLOW-n` 垂直生命线时序图以虚线开放箭头与独立事件标签区分异步发布/订阅步骤（`=>`）。
- **演进热力与隐性耦合叠加层（FR-073，ADR-045）**：调用 `MOD-19`（`IF-071 AnalyzeEvolution`）获取窗口演进事实，在架构拓扑图提供默认关闭的“演进热力与隐性耦合”开关；开启后以非纯色编码（窗口变更频次角标 + 热点边框阶梯样式）展示模块热度，并以独立虚线弧绘制隐性变更共现边（标注共现次数、耦合度、无静态依赖或跨 `Owner` 标签），点击节点或共现边在右侧抽屉展示完整演进事实；非 git 仓库或样本不足时开关置为禁用并给出明确原因提示。
- **批准批次校验码与锁文件 v3 差异回填（FR-074、FR-075，ADR-046、ADR-047）**：调用 `MOD-15`（`IF-072 BatchDigest`）计算 8 位批次校验码并展示在评审页底栏精确批准命令旁；经 `MOD-15`（`IF-029`）自动按需回填锁文件 v3 的压缩正文快照用于逐行差异渲染，不新增对 `MOD-06` 的直接依赖。
- **模块边界与场景时序（`C4-3`）**：从模块详细设计提取职责范围与非职责边界，从 `FLOW-n` 与源码提取下游依赖调用的接口及用途；`FLOW-n` 渲染为标准 UML 垂直生命线时序图。
- **零外部依赖与降级容错**：内嵌渲染脚本（`preview_render.js`、`preview.js`）与 SVG 自绘全部离线运行；系统浏览器打开失败时仅写入 `Result.OpenErr` 而不中断生成。

## 接口

### IF-068 Build
- Module: MOD-24
- Covers: FR-070, FR-071, FR-072, FR-073

```go
// IF-068
type Options struct {
	Target  string // 为空表示全部；否则为 prd、产物路径或单位编号
	Cascade bool   // 为真时包含目标及其全部待批准/失效下游单位（配合 approve --cascade --view）
	Open    bool   // 为真时生成后尝试用系统默认浏览器打开
}

type Result struct {
	Path    string   // 写入的 HTML 文件路径（.harness/preview/<目标归一化名>.html）
	OpenErr error    // Open 为真且系统打开浏览器失败时的非致命错误
	Pending []string // 本次预览范围内待批准或失效的单位编号
}

// Build 加载项目快照与批准状态，按 target/cascade 生成只读离线单文件 HTML 图文评审页并写入 .harness/preview/。
// 前置条件：root 为合法仓库目录；若 target 非空且在项目产物/单位中不存在，返回非 nil error 且不写入任何文件（AC-070-1/E1）。
// 后置条件：成功时 Result.Path 指向自包含单文件 HTML（无外部 CDN 引用）；Open 失败仅记录在 Result.OpenErr，不使 Build 返回错误（AC-070-1/B1）。
func Build(root string, opt Options) (Result, error)
```

### IF-087 ServeApproval
- Module: MOD-24
- Covers: FR-083

启动受 256 位内存随机令牌与终端 4 位一次性 PIN 保护的本机 `127.0.0.1` 回环审批会话服务，按拓扑顺序在浏览器图文评审页中逐批确认或跳过，经依赖倒置控制器接口将每批落盘与跳过传播委托回 `MOD-02`（ADR-050）。

```go
// IF-087
type ApprovalBatchView struct {
	ID         string              `json:"id"`
	Layer      string              `json:"layer"`
	File       string              `json:"file"`
	Title      string              `json:"title"`
	Digest     string              `json:"digest"`
	DependsOn  []string            `json:"dependsOn,omitempty"`
	Status     string              `json:"status"` // pending / approved / skipped
	SkipReason string              `json:"skipReason,omitempty"`
	UnitIDs    []string            `json:"unitIds"`
	Diffs      map[string][]string `json:"diffs,omitempty"`
	Hints      []string            `json:"hints,omitempty"`
}

// ApprovalController 是 MOD-24 对批准落盘编排层的依赖倒置窄接口（由 MOD-01 注入包装 IF-086 GuidedSession）。
type ApprovalController interface {
	Batches() []ApprovalBatchView
	CurrentIndex() int
	ApproveCurrent(expectedDigest string) error // 校验码漂移返回带 ErrDigestDrift 语义的错误
	SkipCurrent() error
}

type ServeOptions struct {
	IdleTimeout time.Duration           // 空闲自动关闭超时；<= 0 时默认 15 分钟
	MaxPinTries int                     // 连续输错 PIN 上限；<= 0 时默认 5 次
	Notify      func(msg string)        // 仅用于向人工交互终端打印 4 位 PIN 与会话提示
	OpenBrowser bool                    // 为真时打开带 #token=<hex> 的本机回环地址；打开失败时立即关闭服务并返回 ErrOpenBrowser
}

// ServeApproval 仅绑定本机回环 127.0.0.1:0，生成内存随机令牌与 4 位一次性 PIN（不落盘、不写入 HTML），
// 提供顺序锁定的回环网页审批 API（/api/unlock、/api/state、/api/approve、/api/skip），
// 全部批次处理完毕、连续输错 PIN 达上限或空闲超时后自动关闭监听。
// 前置条件：ctrl 非 nil 且调用方已通过人工交互终端检验。
// 后置条件：严禁发起任何外发网络请求；返回前保证关闭监听套接字。
func ServeApproval(root string, ctrl ApprovalController, opt ServeOptions) error
```
