package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func contextFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"docs/PRD.md": `# PRD

- Status: Draft
- Current-Release: 1

## 2. 统一语言

| ID | 术语 | 代码名 | 定义 | 禁用别名 |
|---|---|---|---|---|
| TERM-001 | 订单 | Order | 交易记录 | |
| TERM-002 | 发票 | Invoice | 财务凭证 | |

## 3. 功能需求

### FR-001 创建订单
- Status: Active
- Release: 1
- Priority: P0

处理订单创建请求。

- AC-001-1: 成功创建订单。
  - AC-001-1/N1: 正常下单
  - AC-001-1/E1: 参数无效

### FR-002 开具发票
- Status: Active
- Release: 1
- Priority: P1

开具财务发票。

- AC-002-1: 成功开具发票。
  - AC-002-1/N1: 正常开票
  - AC-002-1/E1: 金额异常

## 4. 非功能需求

不预留扩展。

### NFR-001 性能
- Status: Active
- Release: 1
- Type: Constraint
- Priority: P1

- AC-N001-1: 响应稳定。
  - AC-N001-1/N1: 正常
`,
		"docs/architecture/overview.md": `# 架构总览

- Status: Draft

### MOD-01 order
- Status: Active
- Paths: internal/order/**
- Public: internal/order/order.go
- Depends:
- Interfaces: IF-001
- Covers: FR-001
- Core: true
- Coverage: 80

### MOD-02 invoice
- Status: Active
- Paths: internal/invoice/**
- Public: internal/invoice/invoice.go
- Depends: MOD-01
- Interfaces: IF-002
- Covers: FR-002
- Core: false
- Coverage: 80
`,
		"docs/architecture/modules/MOD-01-order.md": `# MOD-01

- Status: Draft

### IF-001 CreateOrder
- Module: MOD-01
- Covers: FR-001

` + "```go\n// IF-001\nfunc CreateOrder() error\n```\n",
		"docs/architecture/modules/MOD-02-invoice.md": `# MOD-02

- Status: Draft

### IF-002 IssueInvoice
- Module: MOD-02
- Covers: FR-002

` + "```go\n// IF-002\nfunc IssueInvoice() error\n```\n",
		"docs/tasks.md": `# 任务列表

- Status: Draft

### T-001 实现订单接口
- Status: Todo
- Covers: AC-001-1
- Design: MOD-01, IF-001
- Scope: internal/order/**
- Depends:

实现 Order 创建逻辑。

### T-002 实现发票接口
- Status: Done
- Covers: FR-002
- Design: MOD-02, IF-002
- Scope: internal/invoice/**
- Depends:

实现 Invoice 逻辑。
`,
	}
	for rel, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestContext_IF_077(t *testing.T) {
	dir := contextFixture(t)
	md, err := Index(dir, "md")
	if err != nil {
		t.Fatalf("Index md: %v", err)
	}
	js, err := Index(dir, "json")
	if err != nil {
		t.Fatalf("Index json: %v", err)
	}
	if len(md) == 0 || len(js) == 0 {
		t.Fatal("Index 输出不应为空")
	}
	if _, err := Index(dir, "xml"); err == nil {
		t.Fatal("非法格式应报错")
	}
	ctxOut, err := Context(dir, "T-001", "md")
	if err != nil || !strings.Contains(string(ctxOut), "T-001") {
		t.Fatalf("Context(IF-077) 异常：%v %s", err, ctxOut)
	}
	if _, err := Context(dir, "T-001", "yaml"); err == nil {
		t.Fatal("非法格式应报错")
	}
}

func TestContext_AC_075_4_N1_TaskConeExcludesUnrelated(t *testing.T) {
	dir := contextFixture(t)
	md, err := Context(dir, "T-001", "md")
	if err != nil {
		t.Fatalf("Context md: %v", err)
	}
	rawJSON, err := Context(dir, "T-001", "json")
	if err != nil {
		t.Fatalf("Context json: %v", err)
	}
	var out ContextOutput
	if err := json.Unmarshal(rawJSON, &out); err != nil {
		t.Fatalf("JSON 解析失败：%v", err)
	}
	if out.Target.ID != "T-001" {
		t.Fatalf("Target=%q want T-001", out.Target.ID)
	}
	gotIDs := map[string]bool{}
	for _, r := range out.Related {
		gotIDs[r.ID] = true
	}
	for _, want := range []string{"FR-001", "MOD-01", "IF-001"} {
		if !gotIDs[want] || !strings.Contains(string(md), want) {
			t.Errorf("任务 T-001 上下文应包含 %s：related=%v", want, gotIDs)
		}
	}
	for _, forbid := range []string{"T-002", "FR-002", "MOD-02", "IF-002", "TERM-002"} {
		if gotIDs[forbid] || strings.Contains(string(md), forbid) {
			t.Errorf("任务 T-001 上下文不应包含无关条目 %s", forbid)
		}
	}
	if len(out.Terms) != 1 || out.Terms[0].ID != "TERM-001" {
		t.Fatalf("应仅命中 TERM-001，实际：%+v", out.Terms)
	}
}

func TestContext_AC_075_4_N2_IndexMDAndJSONConsistent(t *testing.T) {
	dir := contextFixture(t)
	md, err := Index(dir, "md")
	if err != nil {
		t.Fatalf("Index md: %v", err)
	}
	rawJSON, err := Index(dir, "json")
	if err != nil {
		t.Fatalf("Index json: %v", err)
	}
	var out IndexOutput
	if err := json.Unmarshal(rawJSON, &out); err != nil {
		t.Fatalf("JSON 解析失败：%v", err)
	}
	mdRows := 0
	for _, line := range strings.Split(string(md), "\n") {
		if strings.HasPrefix(line, "| ") && !strings.HasPrefix(line, "| 编号 |") {
			mdRows++
		}
	}
	if out.Total != len(out.Entities) || mdRows != out.Total || out.Total != 9 {
		t.Fatalf("Markdown 行数(%d) 与 JSON 实体数(%d/%d) 应一致且为 9", mdRows, out.Total, len(out.Entities))
	}
}

func TestContext_AC_075_4_E1_UnknownEntity(t *testing.T) {
	dir := contextFixture(t)
	if _, err := Context(dir, "T-999", "md"); err == nil || !strings.Contains(err.Error(), "T-999") {
		t.Fatalf("不存在实体应返回明确错误，实际：%v", err)
	}
}

func TestContext_AC_075_4_B1_FRAndMODBidirectionalCone(t *testing.T) {
	dir := contextFixture(t)
	// FR-001 视角：应包含直接覆盖它的 MOD-01、IF-001、T-001 及命中术语 TERM-001，不含 FR-002/T-002
	rawFR, err := Context(dir, "FR-001", "json")
	if err != nil {
		t.Fatalf("Context FR-001: %v", err)
	}
	var frOut ContextOutput
	if err := json.Unmarshal(rawFR, &frOut); err != nil {
		t.Fatal(err)
	}
	frRel := map[string]bool{}
	for _, r := range frOut.Related {
		frRel[r.ID] = true
	}
	for _, want := range []string{"MOD-01", "IF-001", "T-001"} {
		if !frRel[want] {
			t.Errorf("FR-001 依赖锥缺少 %s：%v", want, frRel)
		}
	}
	if frRel["FR-002"] || frRel["T-002"] {
		t.Errorf("FR-001 依赖锥不应含无关条目：%v", frRel)
	}

	// MOD-01 视角：应包含出边 FR-001/IF-001 与入边 MOD-02（Depends: MOD-01）/T-001
	rawMOD, err := Context(dir, "MOD-01", "json")
	if err != nil {
		t.Fatalf("Context MOD-01: %v", err)
	}
	var modOut ContextOutput
	if err := json.Unmarshal(rawMOD, &modOut); err != nil {
		t.Fatal(err)
	}
	modRel := map[string]bool{}
	for _, r := range modOut.Related {
		modRel[r.ID] = true
	}
	for _, want := range []string{"FR-001", "IF-001", "MOD-02", "T-001"} {
		if !modRel[want] {
			t.Errorf("MOD-01 双向依赖锥缺少 %s：%v", want, modRel)
		}
	}
}
