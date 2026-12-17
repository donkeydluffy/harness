package lock

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBaseline_IF_081(t *testing.T) {
	allow := AllowlistedBaselineRules()
	if len(allow) != 10 {
		t.Fatalf("expected 10 allowlisted rules, got %d", len(allow))
	}
	for _, id := range []string{"lint.01", "deps.03", "deps.04", "deps.05", "deps.06", "supp.01", "ui.01", "ui.02", "ui.03", "unit.03"} {
		if !allow[id] {
			t.Fatalf("expected %s in allowlist", id)
		}
	}
	for _, redline := range []string{"prd.01", "task.01", "commit.01", "if.05", "approve.01", "gate.write"} {
		if allow[redline] {
			t.Fatalf("redline rule %s must not be in allowlist", redline)
		}
	}

	dir := t.TempDir()
	path := filepath.Join(dir, BaselineFile)

	// 不存在时返回 nil, nil
	got, err := ReadBaseline(path)
	if err != nil || got != nil {
		t.Fatalf("missing baseline: got=(%v, %v), want (nil, nil)", got, err)
	}

	fp1 := Fingerprint("supp.01", "a/b.go", "msg 1")
	fp2 := Fingerprint("deps.03", "a/a.go", "msg 2")
	if fp1 != Fingerprint("supp.01", "a/b.go", "msg 1\r\n") {
		t.Fatalf("fingerprint should normalize message")
	}

	b := &Baseline{
		Entries: []BaselineEntry{
			{Rule: "supp.01", File: "a/b.go", Message: "msg 1", Fingerprint: fp1},
			{Rule: "deps.03", File: "a/a.go", Message: "msg 2"},
			{Rule: "supp.01", File: "a/b.go", Message: "msg 1", Fingerprint: fp1}, // 重复项应去重
		},
	}
	if err := b.WriteBaseline(path); err != nil {
		t.Fatalf("WriteBaseline: %v", err)
	}
	firstBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if err := b.WriteBaseline(path); err != nil {
		t.Fatalf("WriteBaseline second: %v", err)
	}
	secondBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile second: %v", err)
	}
	if !bytes.Equal(firstBytes, secondBytes) {
		t.Fatalf("WriteBaseline not deterministic")
	}

	loaded, err := ReadBaseline(path)
	if err != nil {
		t.Fatalf("ReadBaseline: %v", err)
	}
	if loaded.Version != BaselineVersion || len(loaded.Entries) != 2 {
		t.Fatalf("unexpected loaded baseline: %+v", loaded)
	}
	if loaded.Entries[0].Rule != "deps.03" || loaded.Entries[0].Fingerprint != fp2 {
		t.Fatalf("expected sorted first entry deps.03, got %+v", loaded.Entries[0])
	}
	if loaded.Entries[1].Rule != "supp.01" || loaded.Entries[1].Fingerprint != fp1 {
		t.Fatalf("expected sorted second entry supp.01, got %+v", loaded.Entries[1])
	}

	// 非法 JSON 返回错误
	if err := os.WriteFile(path, []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadBaseline(path); err == nil {
		t.Fatalf("expected error on invalid baseline json")
	}

	// 父路径是普通文件（非目录）时视同无基线文件，不报错（跨平台兼容 ENOTDIR）
	notDirParent := filepath.Join(t.TempDir(), ".harness")
	if err := os.WriteFile(notDirParent, []byte("not a dir"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadBaseline(filepath.Join(notDirParent, "baseline.json")); err != nil || got != nil {
		t.Fatalf("expected nil, nil when parent is regular file, got (%v, %v)", got, err)
	}
}

func TestLockV3PreservesSourceAndContracts(t *testing.T) {
	dir := t.TempDir()
	lockPath := filepath.Join(dir, File)
	textPath := filepath.Join(dir, TextStoreFile)
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)

	l := New()
	l.Units["FR-001"] = UnitApproval{
		Hash:     Hash("body"),
		Text:     "body",
		By:       "pm <pm@example.com>",
		At:       now,
		Upstream: map[string]string{},
		Source:   "product-spec",
	}
	l.Contracts = map[string]ContractLock{
		"core": {
			Repo:       "core-svc",
			Commit:     "abc123",
			Interfaces: map[string]string{"IF-001": "func Foo()"},
			Events:     map[string]string{"EVT-01": "type Created struct{}"},
		},
	}
	if err := l.WriteV3(lockPath, textPath, nil); err != nil {
		t.Fatalf("WriteV3: %v", err)
	}
	got, err := Read(lockPath)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got.Units["FR-001"].Source != "product-spec" {
		t.Fatalf("lost UnitApproval.Source: %+v", got.Units["FR-001"])
	}
	if got.Contracts["core"].Interfaces["IF-001"] != "func Foo()" || got.Contracts["core"].Events["EVT-01"] != "type Created struct{}" {
		t.Fatalf("lost Lock.Contracts: %+v", got.Contracts)
	}
}
