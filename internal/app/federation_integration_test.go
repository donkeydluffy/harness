package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupProviderRepo(t *testing.T, dir, sig string, withEvent bool) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "docs/architecture/modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	prd := "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 订单\n- Status: Active\n- Release: 1\n- Priority: P0\n"
	ov := "# 架构\n- Status: Draft\n\n### MOD-01 api\n- Status: Active\n- Owner: @team-core\n- Paths: api/**\n- Public: api/api.go\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n"
	mod := "# MOD-01\n- Status: Draft\n\n### IF-001 OrderAPI\n- Module: MOD-01\n- Covers: FR-001\n\n```go\n// IF-001\n" + sig + "\n```\n"
	os.WriteFile(filepath.Join(dir, "docs/PRD.md"), []byte(prd), 0o644)
	os.WriteFile(filepath.Join(dir, "docs/architecture/overview.md"), []byte(ov), 0o644)
	os.WriteFile(filepath.Join(dir, "docs/architecture/modules/MOD-01-api.md"), []byte(mod), 0o644)
	os.WriteFile(filepath.Join(dir, "docs/architecture/interfaces.txt"), []byte("IF-001\n"+sig+"\n"), 0o644)
	if withEvent {
		ev := "# 事件\n- Status: Draft\n\n### EVT-01 OrderCreated\n- Status: Active\n- Publisher: MOD-01\n- Subscribers: External\n- Covers: FR-001\n\n```go\n// EVT-01\ntype OrderCreated struct { ID string }\n```\n"
		os.WriteFile(filepath.Join(dir, "docs/architecture/events.md"), []byte(ev), 0o644)
		os.WriteFile(filepath.Join(dir, "docs/architecture/events.txt"), []byte("EVT-01\ntype OrderCreated struct { ID string }\n"), 0o644)
	}
}

func TestFederation_IF_084(t *testing.T) {
	ws := t.TempDir()
	prov := filepath.Join(ws, "core")
	cons := filepath.Join(ws, "web")
	setupProviderRepo(t, prov, "func CreateOrder(id string) error", true)

	// 1. ExportContracts 确定性导出
	c1 := filepath.Join(prov, "harness-contracts.json")
	c2 := filepath.Join(ws, "c2.json")
	b1, err := ExportContracts(prov, c1)
	if err != nil || b1.Commit != "none" || len(b1.Interfaces) != 1 || len(b1.Events) != 1 || b1.Interfaces[0].Owner != "@team-core" {
		t.Fatalf("ExportContracts 1: %+v err=%v", b1, err)
	}
	if _, err := ExportContracts(prov, c2); err != nil {
		t.Fatalf("ExportContracts 2: %v", err)
	}
	raw1, _ := os.ReadFile(c1)
	raw2, _ := os.ReadFile(c2)
	if !bytes.Equal(raw1, raw2) {
		t.Fatalf("ExportContracts must be byte-for-byte deterministic")
	}

	// 2. 消费方配置 upstreamContracts 并执行 SyncContracts，随后删掉源文件仍离线通过 ctr.01
	os.MkdirAll(filepath.Join(cons, "docs/architecture"), 0o755)
	os.WriteFile(filepath.Join(cons, "docs/PRD.md"), []byte("# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 订单\n- Status: Active\n- Release: 1\n- Priority: P0\n"), 0o644)
	os.WriteFile(filepath.Join(cons, "docs/architecture/overview.md"), []byte("# 架构\n- Status: Draft\n\n### MOD-01 web\n- Status: Active\n- Paths: web/**\n- Public: web/a.ts\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n\n消费 core:IF-001 与 core:EVT-01。\n"), 0o644)
	os.WriteFile(filepath.Join(cons, "harness.json"), []byte(`{"upstreamContracts":[{"alias":"core","path":"../core/harness-contracts.json"}]}`), 0o644)

	syncRes, err := SyncContracts(cons)
	if err != nil || len(syncRes.Aliases) != 1 || len(syncRes.Breaking) != 0 {
		t.Fatalf("SyncContracts initial: %+v err=%v", syncRes, err)
	}
	os.Remove(c1) // 删除契约包源文件验证 100% 离线
	repOff, err := Check(cons, CheckOptions{Rules: []string{"ctr.01"}})
	if err != nil || len(repOff.Violations) != 0 {
		t.Fatalf("offline ctr.01 should pass after removing source bundle: %+v err=%v", repOff.Violations, err)
	}

	// 3. 顶层 harness.work.json 跨仓追溯与兼容检查（一致时 0 issue）
	os.WriteFile(filepath.Join(ws, WorkspaceWorkFile), []byte(`{"repos":[{"name":"core","path":"core","role":"provider"},{"name":"web","path":"web","role":"consumer"}]}`), 0o644)
	md, err := WorkspaceTrace(ws, "md")
	js, err2 := WorkspaceTrace(ws, "json")
	if err != nil || err2 != nil || !strings.Contains(string(md), "core:MOD-01") || !strings.Contains(string(md), "web:MOD-01") {
		t.Fatalf("WorkspaceTrace mismatch: err=%v err2=%v md=%s", err, err2, md)
	}
	var jObj struct{ Rows []TraceRow }
	if err := json.Unmarshal(js, &jObj); err != nil || len(jObj.Rows) != 1 {
		t.Fatalf("WorkspaceTrace json: %v %s", err, js)
	}
	chk1, err := WorkspaceCheck(ws)
	if err != nil || len(chk1.Issues) != 0 {
		t.Fatalf("WorkspaceCheck clean expected 0 issues: %+v err=%v", chk1, err)
	}

	// 4. 提供方修改签名 -> WorkspaceCheck 检出漂移；重新导出并 SyncContracts 检出 Breaking
	setupProviderRepo(t, prov, "func CreateOrder(id string, qty int) error", true)
	chk2, err := WorkspaceCheck(ws)
	if err != nil || len(chk2.Issues) == 0 || chk2.Issues[0].ID != "core:IF-001" {
		t.Fatalf("WorkspaceCheck should detect drift: %+v err=%v", chk2, err)
	}
	if _, err := ExportContracts(prov, c1); err != nil {
		t.Fatal(err)
	}
	syncBreak, err := SyncContracts(cons)
	if err != nil || len(syncBreak.Breaking) != 1 || !syncBreak.Breaking[0].Breaking || syncBreak.Breaking[0].ID != "IF-001" {
		t.Fatalf("SyncContracts should report Breaking diff: %+v err=%v", syncBreak, err)
	}

	// 5. 无 harness.work.json 时返回明确错误
	if _, err := WorkspaceCheck(t.TempDir()); err == nil {
		t.Fatalf("missing harness.work.json should return error")
	}
}

func TestContractsInterrupted_IF_084(t *testing.T) {
	root := interruptedApproval(t)
	setupSyncContracts(t, root)
	if _, e := SyncContracts(root); e != nil {
		t.Fatal(e)
	}
}

func setupSyncContracts(t *testing.T, root string) {
	t.Helper()
	provider := t.TempDir()
	setupProviderRepo(t, provider, "func Run() error", false)
	if _, e := ExportContracts(provider, filepath.Join(root, "bundle.json")); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(root, "harness.json"), []byte(`{"upstreamContracts":[{"alias":"core","path":"bundle.json"}]}`), 0644); e != nil {
		t.Fatal(e)
	}
}
