package app

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func makeProductRepo(t *testing.T, fr1Body, openOQ string) string {
	t.Helper()
	dir := t.TempDir()
	prd := "# PRD\n- Status: Draft\n- Current-Release: 1\n\n## 2. 统一语言\n| ID | 术语 | 代码名 | 定义 | 禁用别名 |\n|---|---|---|---|---|\n| TERM-001 | 需求 | Requirement | x | |\n\n## 3. 功能需求\n\n### FR-001 需求一\n- Status: Active\n- Release: 1\n- Priority: P0\n\n" + fr1Body + "\n\n- AC-001-1: 返回结果。\n  - AC-001-1/N1: 正常\n  - AC-001-1/E1: 异常\n\n### FR-002 需求二\n- Status: Active\n- Release: 1\n- Priority: P1\n\n第二条需求。\n\n- AC-002-1: 返回状态。\n  - AC-002-1/N1: 正常\n  - AC-002-1/E1: 异常\n\n## 4. 非功能需求\n不预留扩展。\n\n### NFR-001 约束\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n\n- AC-N001-1: 确定性。\n  - AC-N001-1/N1: 正常\n  - AC-N001-1/E1: 异常\n\n## 6. 待澄清项\n" + openOQ + "\n"
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs/PRD.md"), []byte(prd), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "harness.json"), []byte(`{"mode":"product"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func approveAllUnitsForTest(t *testing.T, dir, by string) {
	t.Helper()
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	units := approval.Units(s)
	s.Lock.Version = lock.SlimVersion
	s.Lock.Items = s.LockItems()
	s.Lock.Units = approval.Record(s, units, by, time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC))
	if err := s.Lock.WriteV3(filepath.Join(dir, lock.File), filepath.Join(dir, lock.TextStoreFile), nil); err != nil {
		t.Fatal(err)
	}
}

func TestSpecBundle_IF_083(t *testing.T) {
	// 1. Open OQ 阻断导出且不写清单
	openDir := makeProductRepo(t, "初始说明。", "### OQ-001 未决问题\n- Status: Open\n- Relates: FR-001\n")
	badOut := filepath.Join(t.TempDir(), "bundle-bad")
	if _, err := ExportSpec(openDir, badOut); err == nil {
		t.Fatalf("Open OQ 应拒绝导出规格包")
	}
	if _, err := os.Stat(filepath.Join(badOut, SpecManifestFile)); !os.IsNotExist(err) {
		t.Fatalf("拒绝导出后不应写出 spec-manifest.json")
	}

	// 2. 正常导出确定性（重复导出逐字节一致）
	prod := makeProductRepo(t, "初始说明。", "")
	approveAllUnitsForTest(t, prod, "pm <pm@example.com>")
	out1 := filepath.Join(t.TempDir(), "b1")
	out2 := filepath.Join(t.TempDir(), "b2")
	m1, err := ExportSpec(prod, out1)
	if err != nil {
		t.Fatalf("ExportSpec 1: %v", err)
	}
	if _, err := ExportSpec(prod, out2); err != nil {
		t.Fatalf("ExportSpec 2: %v", err)
	}
	b1, _ := os.ReadFile(filepath.Join(out1, SpecManifestFile))
	b2, _ := os.ReadFile(filepath.Join(out2, SpecManifestFile))
	if !bytes.Equal(b1, b2) || m1.Units["FR-001"].By != "pm <pm@example.com>" {
		t.Fatalf("spec-manifest.json 必须确定性一致且含产品批准出处")
	}

	// 3. 研发仓首次 SyncSpec：产品单位直接生效且带 source 出处
	eng := t.TempDir()
	if err := os.MkdirAll(filepath.Join(eng, "docs/architecture"), 0o755); err != nil {
		t.Fatal(err)
	}
	arch := "# 架构\n- Status: Draft\n\n### MOD-01 m1\n- Status: Active\n- Paths: a/**\n- Public: a/a.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n\n### MOD-02 m2\n- Status: Active\n- Paths: b/**\n- Public: b/b.go\n- Depends:\n- Interfaces:\n- Covers: FR-002\n- Core: false\n- Coverage: 80\n"
	if err := os.WriteFile(filepath.Join(eng, "docs/architecture/overview.md"), []byte(arch), 0o644); err != nil {
		t.Fatal(err)
	}
	res1, err := SyncSpec(eng, out1, false)
	if err != nil || len(res1.SyncedUnits) == 0 {
		t.Fatalf("SyncSpec initial: res=%+v err=%v", res1, err)
	}
	sEng, _ := workspace.Load(eng, workspace.LoadOptions{})
	if sEng.Lock.Units["FR-001"].Source == "" || approval.Evaluate(sEng)["FR-001"].State != approval.Approved {
		t.Fatalf("同步后 FR-001 应已批准且带 source 出处：%+v", sEng.Lock.Units["FR-001"])
	}
	// 研发仓本地批准 MOD-01、MOD-02
	approveAllUnitsForTest(t, eng, "dev <dev@example.com>")

	// 4. 上游仅修改 FR-001，再次导出 -> dry-run 不写盘，正式同步仅使 MOD-01 失效而 MOD-02 保持有效
	prod2 := makeProductRepo(t, "更新后的需求一说明。", "")
	approveAllUnitsForTest(t, prod2, "pm <pm@example.com>")
	out3 := filepath.Join(t.TempDir(), "b3")
	if _, err := ExportSpec(prod2, out3); err != nil {
		t.Fatalf("ExportSpec v2: %v", err)
	}
	beforePRD, _ := os.ReadFile(filepath.Join(eng, "docs/PRD.md"))
	dryRes, err := SyncSpec(eng, out3, true)
	if err != nil || !slices.Contains(dryRes.AffectedUnits, "MOD-01") || slices.Contains(dryRes.AffectedUnits, "MOD-02") {
		t.Fatalf("dry-run 应精准报告 MOD-01 受影响、MOD-02 不受影响：%+v err=%v", dryRes, err)
	}
	afterDryPRD, _ := os.ReadFile(filepath.Join(eng, "docs/PRD.md"))
	if !bytes.Equal(beforePRD, afterDryPRD) {
		t.Fatalf("dry-run 不得修改本地文件")
	}

	if _, err := SyncSpec(eng, out3, false); err != nil {
		t.Fatalf("SyncSpec v2: %v", err)
	}
	sEng2, _ := workspace.Load(eng, workspace.LoadOptions{})
	eval := approval.Evaluate(sEng2)
	if eval["MOD-01"].State != approval.Stale || eval["MOD-02"].State != approval.Approved {
		t.Fatalf("期望 MOD-01 Stale 且 MOD-02 Approved，实际 MOD-01=%s MOD-02=%s", eval["MOD-01"].State, eval["MOD-02"].State)
	}

	// 5. 篡改规格包文件后 SyncSpec 拒绝且不改写磁盘
	if err := os.WriteFile(filepath.Join(out3, "docs/PRD.md"), []byte("# tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := SyncSpec(eng, out3, false); err == nil {
		t.Fatalf("篡改文件哈希不匹配应拒绝同步")
	}
}

func TestSpecPublishFailure_IF_083(t *testing.T) {
	prod := makeProductRepo(t, "incoming", "")
	approveAllUnitsForTest(t, prod, "pm")
	bundle := t.TempDir()
	if _, e := ExportSpec(prod, bundle); e != nil {
		t.Fatal(e)
	}
	root := concurrentRoot(t)
	path := filepath.Join(root, "docs/PRD.md")
	original, _ := os.ReadFile(path)
	if _, e := SyncSpec(root, bundle, true); e != nil || lock.Exists(filepath.Join(root, ".harness/session/approval")) {
		t.Fatal("dry run", e)
	}
	if e := os.MkdirAll(filepath.Join(root, ".harness/session/approval/next-1"), 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := SyncSpec(root, bundle, false); e == nil {
		t.Error("missed write failure")
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(original, after) {
		t.Error("partial sync")
	}
}

func TestConcurrentApprovalSync_IF_083_IF_084(t *testing.T) {
	prod := makeProductRepo(t, "incoming", "")
	approveAllUnitsForTest(t, prod, "pm")
	bundle := t.TempDir()
	if _, e := ExportSpec(prod, bundle); e != nil {
		t.Fatal(e)
	}
	for _, kind := range []string{"spec", "contracts"} {
		for _, conflict := range []bool{false, true} {
			root := concurrentRoot(t)
			if kind == "contracts" {
				setupSyncContracts(t, root)
			}
			path := filepath.Join(root, "docs/PRD.md")
			before, _ := os.ReadFile(path)
			commit := participant(t, root, "T-002")
			var approved lock.UnitApproval
			write := func(r, b string, update func(*lock.Lock) (bool, error)) error {
				commit(true)
				if conflict {
					e := lock.UpdateApproval(r, "parallel", func(l *lock.Lock) (bool, error) {
						if kind == "spec" {
							rec := l.Units["FR-001"]
							rec.By = "parallel"
							l.Units["FR-001"] = rec
						} else {
							l.Contracts = map[string]lock.ContractLock{"core": {Repo: "parallel"}}
						}
						return true, nil
					})
					if e != nil {
						t.Fatal(e)
					}
				}
				v, e := lock.ReadApprovalView(r, true)
				if e != nil {
					t.Fatal(e)
				}
				approved = v.Current.Units["T-002"]
				return lock.UpdateApproval(r, b, update)
			}
			var err error
			if kind == "spec" {
				_, err = syncSpec(root, bundle, false, write)
			} else {
				_, err = syncContracts(root, write)
			}
			if conflict != (err != nil) {
				t.Fatal(kind, conflict, err)
			}
			v, e := lock.ReadApprovalView(root, true)
			if e != nil || approved.By != "T-002" || approved.Text == "" || !reflect.DeepEqual(v.Current.Units["T-002"], approved) {
				t.Fatal(kind, e)
			}
			if conflict {
				after, _ := os.ReadFile(path)
				if !bytes.Equal(before, after) || kind == "spec" && v.Current.Units["FR-001"].By != "parallel" || kind == "contracts" && v.Current.Contracts["core"].Repo != "parallel" {
					t.Fatal("overwrote concurrent update")
				}
			} else if kind == "spec" && v.Current.Units["FR-001"].By != "pm" || kind == "contracts" && v.Current.Contracts["core"].Repo == "" {
				t.Fatal("missing update")
			}
		}
	}
}
