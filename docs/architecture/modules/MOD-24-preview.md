# MOD-24 preview 详细设计

- Status: Draft

## 职责与边界

`MOD-24` 作为 L2 能力层的深模块，封装从项目快照生成只读离线 HTML 图文评审页的全部细节（图数据提取、分层拓扑布局、自绘 SVG 渲染、diff 高亮、内嵌交互脚本与系统浏览器打开）。它只读项目产物与锁文件，不修改任何产物或锁文件，仅向 `.harness/preview/` 写出生成的 HTML 文件（ADR-042）。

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
