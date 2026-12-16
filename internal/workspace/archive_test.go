package workspace

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lock"
)

func TestArchiveTasks_LoadAndHotPathZeroDecompress(t *testing.T) {
	dir := t.TempDir()
	if LockTextsFile != lock.TextStoreFile {
		t.Fatalf("LockTextsFile=%q want %q", LockTextsFile, lock.TextStoreFile)
	}
	// Write a v3 lock file + deliberately corrupt .harness/approved-texts.json.gz
	// to prove workspace.Load NEVER reads or decompresses the text store on hot path (ADR-047).
	lk := &lock.Lock{
		Version: 3,
		Items:   map[string]string{"docs/PRD.md": "sha256:abc"},
		Units: map[string]lock.UnitApproval{
			"FR-001": {Hash: "sha256:111", Text: "body text"},
		},
	}
	if err := lk.WriteV3(filepath.Join(dir, lock.File), filepath.Join(dir, LockTextsFile), nil); err != nil {
		t.Fatalf("WriteV3: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, LockTextsFile), []byte("corrupt-non-gzip-bytes"), 0o644); err != nil {
		t.Fatalf("corrupt textstore: %v", err)
	}

	// Write active docs/tasks.md and read-only archive docs/tasks/archive/release-1.md.
	if err := os.MkdirAll(filepath.Join(dir, "docs", "tasks", "archive"), 0o755); err != nil {
		t.Fatalf("mkdir archive: %v", err)
	}
	activeTasks := "# 任务列表\n\n- Status: Draft\n\n## Release 2\n\n### T-010 活跃任务\n- Status: Todo\n- Covers: FR-002\n- Design: MOD-01\n- Scope: a.go\n- Depends:\n\n说明。\n"
	if err := os.WriteFile(filepath.Join(dir, "docs", "tasks.md"), []byte(activeTasks), 0o644); err != nil {
		t.Fatalf("write tasks.md: %v", err)
	}
	archivedTasks := "# 归档任务 Release 1\n\n- Status: Approved\n\n### T-001 已完成任务\n- Status: Done\n- Covers: FR-001, AC-001-1\n- Design: MOD-01\n- Scope: b.go\n- Depends:\n\n### T-002 机械重构任务\n- Status: Done\n- Kind: refactor\n- Covers: FR-001\n- Design: MOD-01\n- Scope: c.go\n- Depends: T-001\n"
	if err := os.WriteFile(filepath.Join(dir, "docs", "tasks", "archive", "release-1.md"), []byte(archivedTasks), 0o644); err != nil {
		t.Fatalf("write archive release-1: %v", err)
	}
	// Duplicate ID across release-2 should keep first deterministically.
	dupArchive := "# 归档任务 Release 2\n\n### T-001 重复归档\n- Status: Done\n- Kind: fix\n- Covers: FR-999\n\n### FR-999 非任务实体应忽略\n- Status: Active\n"
	if err := os.WriteFile(filepath.Join(dir, "docs", "tasks", "archive", "release-2.md"), []byte(dupArchive), 0o644); err != nil {
		t.Fatalf("write archive release-2: %v", err)
	}

	s, err := Load(dir, LoadOptions{})
	if err != nil {
		t.Fatalf("Load failed (must not decompress corrupt textstore on hot path): %v", err)
	}
	if s.Lock.Version != 3 {
		t.Fatalf("Lock.Version=%d want 3", s.Lock.Version)
	}
	// Archive files MUST NOT be included in Project.Docs or Project.Tasks.
	for _, d := range s.Project.Docs {
		if filepath.Dir(d.Path) == "docs/tasks/archive" {
			t.Fatalf("archive file %s leaked into Project.Docs", d.Path)
		}
	}
	if _, leaked := s.Project.ByID["T-001"]; leaked {
		t.Fatalf("archived task T-001 leaked into active Project.ByID")
	}
	if len(s.ArchivedTasks) != 2 {
		t.Fatalf("ArchivedTasks len=%d want 2 (%v)", len(s.ArchivedTasks), s.ArchivedTasks)
	}
	t1, ok := s.ArchivedTasks["T-001"]
	if !ok {
		t.Fatalf("missing T-001 in ArchivedTasks")
	}
	if t1.Kind != "" || t1.File != "docs/tasks/archive/release-1.md" || !reflect.DeepEqual(t1.Covers, []string{"FR-001", "AC-001-1"}) {
		t.Fatalf("unexpected T-001 archived entry: %+v", t1)
	}
	t2, ok := s.ArchivedTasks["T-002"]
	if !ok || t2.Kind != "refactor" {
		t.Fatalf("unexpected T-002 archived entry: %+v", t2)
	}
}

func TestArchiveTasks_UnreadableFileErrors(t *testing.T) {
	dir := t.TempDir()
	// Create a directory matching release-*.md so os.ReadFile fails cleanly across platforms.
	bad := filepath.Join(dir, "docs", "tasks", "archive", "release-99.md")
	if err := os.MkdirAll(bad, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if _, err := Load(dir, LoadOptions{}); err == nil {
		t.Fatalf("expected error reading unreadable archive file")
	}
}
