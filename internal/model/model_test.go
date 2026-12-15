package model

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const sample = `# PRD: demo

- Status: Draft
- Current-Release: 1

## 2. 统一语言

| ID | 术语 | 代码名 | 定义 | 禁用别名 |
|---|---|---|---|---|
| TERM-001 | 产物 | Artifact | 文档 | 交付物、文件 |

## 3. 功能需求

### FR-001 初始化
- Status: Active
- Release: 1
- Priority: P0

描述。

- AC-001-1: 生成骨架。
  - AC-001-1/N1: 空目录
  - AC-001-1/E1: 只读目录

` + "```go\n### FR-999 代码块中的标题不是实体\n```\n" + `
### FR-3 格式错误
- Status: Active

## 8. 变更日志

| ID | 日期 | 动作 | 对象 | 说明 |
|---|---|---|---|---|
| CHG-001 | 2026-11-25 | 新增 | FR-001, FR-002 | 初稿 |
`

func TestParseMarkdown_IF_001(t *testing.T) {
	d, diags := ParseMarkdown("docs/PRD.md", []byte(sample))
	if len(diags) != 0 {
		t.Fatalf("diags: %v", diags)
	}
	if d.Header["Current-Release"] != "1" || d.Header["Status"] != "Draft" {
		t.Fatalf("header: %v", d.Header)
	}
	if len(d.Entities) != 2 {
		t.Fatalf("entities: %d", len(d.Entities))
	}
	fr := d.Entities[0]
	if fr.ID != "FR-001" || fr.Kind != "FR" || fr.Title != "初始化" || fr.Line != 14 {
		t.Fatalf("entity: %+v", fr)
	}
	if fr.Fields["Priority"] != "P0" || len(fr.Order) != 3 {
		t.Fatalf("fields: %v", fr.Fields)
	}
	if len(fr.Items) != 1 || len(fr.Items[0].Children) != 2 || fr.Items[0].Children[1].ID != "AC-001-1/E1" {
		t.Fatalf("items: %+v", fr.Items)
	}
	if len(fr.Code) != 1 {
		t.Fatalf("code blocks: %d", len(fr.Code))
	}
	if d.Entities[1].ID != "FR-3" {
		t.Fatalf("loose id: %s", d.Entities[1].ID)
	}
	if len(d.Tables) != 2 || d.Tables[0].Rows[0].Line != 10 {
		t.Fatalf("tables: %+v", d.Tables)
	}
}

func TestParseMarkdown_ADRHeader_IF_001(t *testing.T) {
	src := "# ADR-001 用 Go\n\n- Status: Accepted\n- Relates: NFR-001\n\n## 背景\n\n文字\n"
	d, _ := ParseMarkdown("docs/adr/ADR-001.md", []byte(src))
	if len(d.Entities) != 1 || d.Entities[0].Fields["Relates"] != "NFR-001" || d.Header["Status"] != "Accepted" {
		t.Fatalf("adr: %+v header %v", d.Entities, d.Header)
	}
}

func TestParseMarkdown_ModuleDetailTitleNotEntity_IF_001(t *testing.T) {
	src := "# MOD-03 model 详细设计\n\n- Status: Approved\n\n### IF-001 Parse\n- Module: MOD-03\n"
	d, _ := ParseMarkdown("m.md", []byte(src))
	if len(d.Entities) != 1 || d.Entities[0].ID != "IF-001" {
		t.Fatalf("entities: %+v", d.Entities)
	}
}

func TestBuild_IF_002(t *testing.T) {
	a, _ := ParseMarkdown("docs/PRD.md", []byte(sample))
	b, _ := ParseMarkdown("docs/prd/x.md", []byte("### FR-001 重复\n- Status: Active\n"))
	p, diags := Build([]*Doc{a, b})
	if len(diags) != 1 {
		t.Fatalf("want 1 duplicate diag, got %v", diags)
	}
	if c := p.Cases["AC-001-1/E1"]; c == nil || c.Category != 'E' || c.Req != "FR-001" || c.AC != "AC-001-1" {
		t.Fatalf("case: %+v", c)
	}
	if len(p.Terms) != 1 || len(p.Terms[0].Banned) != 2 {
		t.Fatalf("terms: %+v", p.Terms)
	}
	if len(p.Changes) != 1 || len(p.Changes[0].Targets) != 2 {
		t.Fatalf("changes: %+v", p.Changes)
	}
}

// 本仓库自己的产物必须能无诊断解析。
func TestParseRepoArtifacts_IF_001(t *testing.T) {
	files, _ := filepath.Glob("../../docs/*.md")
	more, _ := filepath.Glob("../../docs/*/*.md")
	more2, _ := filepath.Glob("../../docs/*/*/*.md")
	files = append(append(files, more...), more2...)
	var docs []*Doc
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		d, diags := ParseMarkdown(f, src)
		if len(diags) > 0 {
			t.Errorf("%s: %v", f, diags)
		}
		docs = append(docs, d)
	}
	p, diags := Build(docs)
	if len(diags) > 0 {
		t.Errorf("build: %v", diags)
	}
	// 下限：产物会随项目增长，测试只保证本仓库产物能无诊断地解析且没有漏读整类实体。
	if len(p.ByKind["FR"]) < 46 || len(p.ByKind["MOD"]) < 14 || len(p.ByKind["IF"]) < 26 || len(p.ByKind["T"]) < 29 {
		t.Errorf("counts FR=%d MOD=%d IF=%d T=%d", len(p.ByKind["FR"]), len(p.ByKind["MOD"]), len(p.ByKind["IF"]), len(p.ByKind["T"]))
	}
}

func TestParseAndBuildDomainEvents_IF_001_IF_002_IF_050(t *testing.T) {
	src := `# 领域事件

- Status: Draft

### EVT-02 订单已取消
- Status: Active
- Publisher: MOD-01
- Subscribers: External
- Covers: FR-001

` + "```go\n// EVT-02\ntype OrderCancelled struct{ ID string }\n```\n\n" + `### EVT-01 订单已创建
- Status: Active
- Publisher: MOD-01
- Subscribers: MOD-02, MOD-03
- Covers: FR-001
- Domain: Order
- Channel: order.created
- Delivery: at-least-once
- Exempt-Cycle: ADR-001

` + "```go\n// EVT-01\ntype OrderCreated struct{ ID string; Total int64 }\n```\n\n" + `### EVT-1 编号不足两位
- Status: Active
- Subscribers:
`
	doc, diags := ParseMarkdown("docs/architecture/events.md", []byte(src))
	if len(diags) != 0 {
		t.Fatalf("unexpected parse diags: %v", diags)
	}
	if len(doc.Entities) != 3 {
		t.Fatalf("want 3 EVT entities, got %d: %+v", len(doc.Entities), doc.Entities)
	}
	if doc.Entities[0].ID != "EVT-02" || doc.Entities[0].Kind != "EVT" {
		t.Fatalf("first entity: %+v", doc.Entities[0])
	}
	evt01 := doc.Entities[1]
	if evt01.ID != "EVT-01" || evt01.Kind != "EVT" || evt01.Fields["Publisher"] != "MOD-01" ||
		evt01.Fields["Channel"] != "order.created" || evt01.Fields["Delivery"] != "at-least-once" ||
		evt01.Fields["Exempt-Cycle"] != "ADR-001" || len(evt01.Code) != 1 {
		t.Fatalf("second entity: %+v", evt01)
	}
	if subs := evt01.List("Subscribers"); len(subs) != 2 || subs[0] != "MOD-02" || subs[1] != "MOD-03" {
		t.Fatalf("EVT-01 Subscribers: %v", subs)
	}
	if evt01.Code[0].Text != "// EVT-01\ntype OrderCreated struct{ ID string; Total int64 }" {
		t.Fatalf("EVT-01 code text: %q", evt01.Code[0].Text)
	}
	if doc.Entities[2].ID != "EVT-1" || doc.Entities[2].Kind != "EVT" || len(doc.Entities[2].List("Subscribers")) != 0 {
		t.Fatalf("loose malformed EVT entity: %+v", doc.Entities[2])
	}

	dupDoc, _ := ParseMarkdown("docs/architecture/events-dup.md", []byte("### EVT-01 重复事件\n- Status: Active\n"))
	p, buildDiags := Build([]*Doc{doc, dupDoc})
	if len(buildDiags) != 1 {
		t.Fatalf("want 1 duplicate EVT diag, got %v", buildDiags)
	}
	if p.ByID["EVT-01"] == nil || p.ByID["EVT-01"].Title != "订单已创建" {
		t.Fatalf("ByID[EVT-01]: %+v", p.ByID["EVT-01"])
	}
	evts := p.ByKind["EVT"]
	if len(evts) != 4 || evts[0].ID != "EVT-01" || evts[1].ID != "EVT-01" || evts[2].ID != "EVT-02" || evts[3].ID != "EVT-1" {
		t.Fatalf("ByKind[EVT] order: %+v", evts)
	}

	// 验证 IF-050 Export 确定性包含 EVT 实体。
	pClean, _ := Build([]*Doc{doc})
	raw1, err := Export(pClean)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}
	raw2, err := Export(pClean)
	if err != nil {
		t.Fatalf("Export second call failed: %v", err)
	}
	if !bytes.Equal(raw1, raw2) {
		t.Fatalf("Export output is not deterministic")
	}
	var exported struct {
		Entities []struct {
			ID     string            `json:"id"`
			Kind   string            `json:"kind"`
			Title  string            `json:"title"`
			Fields map[string]string `json:"fields"`
			File   string            `json:"file"`
		} `json:"entities"`
	}
	if err := json.Unmarshal(raw1, &exported); err != nil {
		t.Fatalf("unmarshal export: %v", err)
	}
	if len(exported.Entities) != 3 || exported.Entities[0].Kind != "EVT" || exported.Entities[1].ID != "EVT-01" || exported.Entities[1].Fields["Domain"] != "Order" {
		t.Fatalf("exported EVT entities: %+v", exported.Entities)
	}
}
