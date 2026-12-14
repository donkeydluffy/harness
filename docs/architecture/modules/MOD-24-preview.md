# MOD-24 preview 详细设计

- Status: Draft

## 职责与边界

`MOD-24` 属于 `Tier 2 能力层`（路径覆盖 `internal/preview/**` 与 `design/**` 内嵌设计资产），负责从项目只读快照提取架构、任务、需求与 UI Token 数据，并以 C4 Model 官方样式渲染单文件离线 HTML 评审工作台（`C4-1` 系统上下文、`C4-2` `Tier 4`→`Tier 0` 分层容器与动态接口调用连线、`C4-3` 模块职责/非职责聚焦与 UML 垂直生命线时序图、`C4-4` 接口契约与 Diff、任务 DAG、需求影响面追溯图与双主题 UI Token 对比度面板）。它严格只读项目产物、源码与锁文件，不修改任何产物或锁文件，不执行人工批准动作（归 `MOD-01` / `MOD-02` / `MOD-15`），不引入任何外部 CDN 或网络请求，仅向 `.harness/preview/` 写出单文件 HTML（ADR-042）。

## 实现要点

- **三层 UI Token 内嵌（`design/**`）**：`design/tokens.json` 定义 Primitive → Semantic 三层 W3C DTCG Token 与 `$extensions.harness.dark` 深色主题，经 `harness ui build` 生成 `design/tokens.css` 与 `design/tailwind.theme.js`，通过 `design/embed.go` 内嵌至单二进制；`internal/preview/template.html` 100% 引用 CSS Token 变量并通过 `harness check ui`。
- **双维度区分与可衡量分层**：将 `C4-1`~`C4-4`（宏观到微观缩放维度）与 `Tier 4`→`Tier 0`（单向依赖架构分层维度）彻底分离；`C4-2` 在左侧容器脊柱展示各层可衡量准入标准，静止态零冗余曲线，悬停/单击时动态绘制带 `IF-n` 标签的上下游调用连线并标注节点角色。
- **模块边界与场景时序（`C4-3`）**：从模块详细设计提取职责范围与非职责边界，从 `FLOW-n` 与源码提取下游依赖调用的接口及用途；`FLOW-n` 渲染为标准 UML 垂直生命线时序图。
- **零外部依赖与降级容错**：内嵌渲染脚本（`preview_render.js`、`preview.js`）与 SVG 自绘全部离线运行；系统浏览器打开失败时仅写入 `Result.OpenErr` 而不中断生成。

## 接口

### IF-068 Build
- Module: MOD-24
- Covers: FR-070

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
