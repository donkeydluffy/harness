package workspace

import (
	"bytes"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/lock"
)

func TestEventsDocAndLockItems_Absent_IF_009(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "docs/PRD.md", "# PRD\n\n- Current-Release: 1\n\n### FR-001 a\n- Status: Active\n")
	write(t, dir, "docs/architecture/overview.md", "# 架构\n\n- Status: Draft\n")
	write(t, dir, "a/a.go", "package a\n\n// harness:IF-001\nfunc A() {}\n")

	s, err := Load(dir, LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	if s.EventsDoc() != nil {
		t.Fatalf("无 events.md 时 EventsDoc 应为 nil")
	}
	if sigs, ok := s.Events(); ok || len(sigs) != 0 {
		t.Fatalf("无 events.txt 时 Events() 应返回 ok=false，得到 %v %v", sigs, ok)
	}
	if len(s.Anchors()) != 1 || s.Anchors()[0].ID != "IF-001" {
		t.Fatalf("应提取到 1 个 IF-001 锚点以验证过滤非空输入，得到 %+v", s.Anchors())
	}
	if got := s.ExtractEvents(); len(got) != 0 {
		t.Fatalf("仅有 IF-001 锚点时 ExtractEvents 应为空，得到 %v", got)
	}
	if anchors := s.EventAnchors(); len(anchors) != 0 {
		t.Fatalf("仅有 IF-001 锚点时 EventAnchors 应为空，得到 %+v", anchors)
	}
	if len(FormatEvents(nil)) != 0 || len(ParseEvents(nil)) != 0 {
		t.Fatalf("空输入 FormatEvents/ParseEvents 应返回空")
	}
	items := s.LockItems()
	for k := range items {
		if strings.HasPrefix(k, "EVT-") || strings.HasPrefix(k, "snapshot:EVT-") {
			t.Fatalf("无事件产物与快照时不应增加锁文件条目：%s", k)
		}
	}
}

func TestEventsDocAndSnapshot_IF_009(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "docs/PRD.md", "# PRD\n\n- Current-Release: 1\n\n### FR-001 下单\n- Status: Active\n")
	eventsMD := `# 领域事件

- Status: Draft

### EVT-02 订单已取消
- Status: Active
- Publisher: MOD-01
- Subscribers: External
- Covers: FR-001

` + "```go\n// EVT-02\ntype OrderCancelled struct{ ID string }\n```\n\n" + `### EVT-01 订单已创建
- Status: Active
- Publisher: MOD-01
- Subscribers: MOD-02
- Covers: FR-001

` + "```go\n// EVT-01\ntype OrderCreated struct{ ID string; Amount int64 }\n```\n"
	write(t, dir, EventsDoc, eventsMD)

	sigs := map[string]string{
		"EVT-02": "type OrderCancelled struct { ID string }",
		"EVT-01": "type OrderCreated struct { ID string; Amount int64 }",
	}
	formatted := FormatEvents(sigs)
	wantText := "EVT-01\ntype OrderCreated struct { ID string; Amount int64 }\n\nEVT-02\ntype OrderCancelled struct { ID string }\n"
	if string(formatted) != wantText {
		t.Fatalf("FormatEvents 输出不符：\ngot:  %q\nwant: %q", string(formatted), wantText)
	}
	if !bytes.Equal(formatted, FormatEvents(sigs)) {
		t.Fatalf("FormatEvents 输出不确定")
	}

	// ParseEvents 兼容 CRLF 并忽略非 EVT- 段（如 IF-001）。
	mixed := strings.ReplaceAll("IF-001\nfunc Ignored()\n\n"+wantText, "\n", "\r\n")
	parsed := ParseEvents([]byte(mixed))
	if len(parsed) != 2 || parsed["EVT-01"] != sigs["EVT-01"] || parsed["EVT-02"] != sigs["EVT-02"] {
		t.Fatalf("ParseEvents 解析结果不符：%v", parsed)
	}
	if _, hasIF := parsed["IF-001"]; hasIF {
		t.Fatalf("ParseEvents 不应解析 IF- 段落：%v", parsed)
	}

	write(t, dir, InterfacesFile, "IF-001\nfunc Serve() error\n")
	write(t, dir, EventsFile, string(formatted))
	s, err := Load(dir, LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	if s.EventsDoc() == nil || s.EventsDoc().Path != EventsDoc {
		t.Fatalf("应加载 %s，得到 %+v", EventsDoc, s.EventsDoc())
	}
	if len(s.Project.ByKind["EVT"]) != 2 {
		t.Fatalf("应解析 2 个 EVT 实体，得到 %d", len(s.Project.ByKind["EVT"]))
	}
	gotSnap, ok := s.Events()
	if !ok || len(gotSnap) != 2 || gotSnap["EVT-01"] != sigs["EVT-01"] || gotSnap["EVT-02"] != sigs["EVT-02"] {
		t.Fatalf("s.Events() 读取失败：%v %v", gotSnap, ok)
	}

	items := s.LockItems()
	evt01, evt02 := s.Project.ByID["EVT-01"], s.Project.ByID["EVT-02"]
	if items["EVT-01"] != lock.Hash(evt01.Raw) || items["EVT-02"] != lock.Hash(evt02.Raw) {
		t.Fatalf("LockItems[EVT-*] 哈希不符：EVT-01=%s EVT-02=%s", items["EVT-01"], items["EVT-02"])
	}
	if items["snapshot:IF-001"] != lock.Hash("func Serve() error") {
		t.Fatalf("同时存在 interfaces.txt 与 events.txt 时应保留 snapshot:IF-001：%v", items)
	}
	if items["snapshot:EVT-01"] != lock.Hash(sigs["EVT-01"]) || items["snapshot:EVT-02"] != lock.Hash(sigs["EVT-02"]) {
		t.Fatalf("LockItems[snapshot:EVT-*] 哈希不符：EVT-01=%s EVT-02=%s", items["snapshot:EVT-01"], items["snapshot:EVT-02"])
	}
}

func TestExtractEventAnchors_FilterAndDedup_IF_009(t *testing.T) {
	decls := []lang.Decl{
		{ID: "IF-001", File: "a.go", Line: 3, Signature: "func A()"},
		{ID: "EVT-01", File: "a.go", Line: 8, Signature: ""},
		{ID: "EVT-01", File: "a.go", Line: 12, Signature: "type OrderCreated struct { ID string }"},
		{ID: "EVT-01", File: "b.go", Line: 5, Signature: "type OrderCreated struct { ID int }"},
		{ID: "EVT-02", File: "b.go", Line: 10, Signature: "type OrderCancelled struct { ID string }"},
	}
	filtered := filterEventAnchors(decls)
	if len(filtered) != 4 {
		t.Fatalf("filterEventAnchors 应只保留 EVT- 前缀，得到 %+v", filtered)
	}
	for _, d := range filtered {
		if !strings.HasPrefix(d.ID, "EVT-") {
			t.Fatalf("包含非 EVT 锚点：%+v", d)
		}
	}
	sigs := extractEventSigs(decls)
	if len(sigs) != 2 || sigs["EVT-01"] != "type OrderCreated struct { ID string }" || sigs["EVT-02"] != "type OrderCancelled struct { ID string }" {
		t.Fatalf("extractEventSigs 去重与跳过空签名结果不符：%v", sigs)
	}
}

func TestExtractInterfacesAndEvents_Isolation_IF_009(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "docs/PRD.md", "# PRD\n\n- Current-Release: 1\n\n### FR-001 下单\n- Status: Active\n")
	write(t, dir, "a/order.go", `package a

// harness:IF-001
func CreateOrder(id string) error { return nil }

// harness:EVT-01
type OrderCreated struct {
	OrderID string
	Amount  int64
}
`)
	s, err := Load(dir, LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Anchors()) != 2 {
		t.Fatalf("Anchors 应同时包含 IF-001 与 EVT-01，得到 %+v", s.Anchors())
	}
	ifSigs := s.ExtractInterfaces()
	if len(ifSigs) != 1 || ifSigs["IF-001"] != "func CreateOrder(id string) error" {
		t.Fatalf("ExtractInterfaces 应仅保留 IF- 前缀，得到 %v", ifSigs)
	}
	if _, leaked := ifSigs["EVT-01"]; leaked {
		t.Fatalf("ExtractInterfaces 不应混入 EVT-01：%v", ifSigs)
	}
	if out := string(FormatInterfaces(ifSigs)); strings.Contains(out, "EVT-01") {
		t.Fatalf("FormatInterfaces 不应包含 EVT-01：%s", out)
	}
	evtSigs := s.ExtractEvents()
	if len(evtSigs) != 1 || !strings.Contains(evtSigs["EVT-01"], "OrderID string") {
		t.Fatalf("ExtractEvents 应仅保留 EVT- 前缀，得到 %v", evtSigs)
	}
	if _, leaked := evtSigs["IF-001"]; leaked {
		t.Fatalf("ExtractEvents 不应混入 IF-001：%v", evtSigs)
	}
}
