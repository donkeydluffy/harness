package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/gate"
)

func r19Must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func r19Git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
func r19GitRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for p, body := range files {
		putFile(t, dir, p, body)
	}
	r19Git(t, dir, "init", "-q", "-b", "main")
	r19Git(t, dir, "add", "-A")
	r19Git(t, dir, "commit", "-q", "-m", "init")
	return dir
}

type r19Entry struct {
	Rule        string `json:"rule"`
	File        string `json:"file"`
	Fingerprint string `json:"fingerprint"`
}
type r19BaselineDoc struct {
	Version int        `json:"version"`
	Entries []r19Entry `json:"entries"`
}

func r19ReadBaseline(t *testing.T, dir string) r19BaselineDoc {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, ".harness/baseline.json"))
	r19Must(t, err)
	var doc r19BaselineDoc
	r19Must(t, json.Unmarshal(raw, &doc))
	return doc
}
func r19WriteBaseline(t *testing.T, dir string, doc r19BaselineDoc) {
	t.Helper()
	raw, err := json.MarshalIndent(doc, "", "  ")
	r19Must(t, err)
	putFile(t, dir, ".harness/baseline.json", string(raw)+"\n")
}
func r19OK(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, errs, code := runIn(t, dir, args...)
	if code != ExitOK || errs != "" {
		t.Fatalf("%v failed: code=%d err=%s out=%s", args, code, errs, out)
	}
	return out
}

func TestRelease19_AC_079_1_N1_AC_079_1_N2_AC_079_1_E1_AC_079_1_B1(t *testing.T) {
	dir := r19GitRepo(t, map[string]string{
		"go.mod": "module demo\n\ngo 1.24\n", "harness.json": `{"languages":["go"],"sourcePaths":["a/**"]}`,
		"a/a.go": "package a\n//nolint\nfunc A() {}\n", "a/b.go": "package a\n//nolint\nfunc B() {}\n",
	})
	js := r19OK(t, dir, "migrate", "scan", "--format", "json")
	var rep app.MigrateScanReport
	if json.Unmarshal([]byte(js), &rep) != nil || rep.FreezableCount < 2 {
		t.Fatalf("migrate scan json mismatch: %+v", rep)
	}
	if md := r19OK(t, dir, "migrate", "scan"); !strings.Contains(md, fmt.Sprintf("可冻结噪音 %d", rep.FreezableCount)) {
		t.Fatalf("migrate scan md mismatch:\n%s", md)
	}
	if _, err := os.Stat(filepath.Join(dir, ".harness/baseline.json")); !os.IsNotExist(err) {
		t.Fatalf("migrate scan must be read-only")
	}
	r19OK(t, dir, "baseline", "freeze")
	if _, _, code := runIn(t, dir, "check", "supp.01"); code != ExitOK {
		t.Fatalf("frozen supp.01 should pass: %d", code)
	}
	putFile(t, dir, "a/c.go", "package a\n//nolint\nfunc C() {}\n")
	if _, _, code := runIn(t, dir, "check", "supp.01"); code != ExitViolated {
		t.Fatalf("new unfrozen supp.01 must fail: %d", code)
	}
	_ = os.Remove(filepath.Join(dir, "a/c.go"))
	beforeB := r19ReadBaseline(t, dir)
	putFile(t, dir, "a/a.go", "package a\nfunc A() {}\n")
	r19OK(t, dir, "baseline", "shrink")
	afterB := r19ReadBaseline(t, dir)
	if len(afterB.Entries) >= len(beforeB.Entries) {
		t.Fatalf("shrink did not reduce: %d -> %d", len(beforeB.Entries), len(afterB.Entries))
	}
	putFile(t, dir, "docs/PRD.md", "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 缺优先级\n- Status: Active\n- Release: 1\n")
	afterB.Entries = append(afterB.Entries, r19Entry{Rule: "prd.02", File: "docs/PRD.md", Fingerprint: "0000000000000000"})
	r19WriteBaseline(t, dir, afterB)
	if _, _, code := runIn(t, dir, "check", "prd"); code != ExitViolated {
		t.Fatalf("redline prd.* must never be exempted: %d", code)
	}
	if dec := app.Gate(dir, gate.Request{Kind: gate.Write, Paths: []string{".harness/baseline.json"}}); dec.Allow || dec.Rule != "gate.protect" {
		t.Fatalf("baseline.json write must be denied by gate.protect: %+v", dec)
	}
}

func TestRelease19_AC_079_2_N1_AC_079_2_E1_AC_079_2_B1(t *testing.T) {
	dir := r19GitRepo(t, map[string]string{
		"go.mod": "module demo\n\ngo 1.24\n", "harness.json": `{"languages":["go"],"sourcePaths":["a/**"]}`,
		"a/a.go": "package a\n//nolint\nfunc A() {}\n", "a/b.go": "package a\n//nolint\nfunc B() {}\n",
	})
	r19OK(t, dir, "baseline", "freeze")
	r19Git(t, dir, "add", ".harness/baseline.json")
	r19Git(t, dir, "commit", "-q", "-m", "chore: freeze")
	putFile(t, dir, "a/a.go", "package a\n//nolint\nfunc A() {}\n//nolint\nfunc A2() {}\n")
	if _, _, code := runIn(t, dir, "check", "supp.01"); code != ExitViolated {
		t.Fatalf("changed-line violation must fail: %d", code)
	}
	r19Git(t, dir, "checkout", "--", "a/a.go")
	b := r19ReadBaseline(t, dir)
	origLen := len(b.Entries)
	b.Entries = append(b.Entries, r19Entry{Rule: "supp.01", File: "a/z.go", Fingerprint: "0000000000000001"})
	r19WriteBaseline(t, dir, b)
	if _, _, code := runIn(t, dir, "check", "base.01"); code != ExitViolated {
		t.Fatalf("baseline expansion without ADR must fail base.01: %d", code)
	}
	b.Entries = b.Entries[:origLen-1]
	r19WriteBaseline(t, dir, b)
	r19OK(t, dir, "check", "base.01")
}

func TestRelease19_AC_080_1_N1_AC_080_1_E1_AC_080_1_B1(t *testing.T) {
	prod := t.TempDir()
	r19OK(t, prod, "init", "--mode", "product", "--ci-version", "0.2.0")
	if cfg, _ := os.ReadFile(filepath.Join(prod, "harness.json")); !strings.Contains(string(cfg), `"mode": "product"`) {
		t.Fatalf("missing mode in harness.json: %s", cfg)
	}
	for _, p := range []string{"clarify", "change", "ui"} {
		if _, err := os.Stat(filepath.Join(prod, ".claude/skills/"+p+"/SKILL.md")); err != nil {
			t.Fatalf("missing %s: %v", p, err)
		}
	}
	for _, p := range []string{"implement", "architect", "plan"} {
		if _, err := os.Stat(filepath.Join(prod, ".claude/skills/"+p+"/SKILL.md")); !os.IsNotExist(err) {
			t.Fatalf("engineering skill %s must not exist", p)
		}
	}
	r19OK(t, prod, "check")
	bad := t.TempDir()
	if _, errs, code := runIn(t, bad, "init", "--mode", "unknown", "--ci-version", "0.2.0"); code != ExitInternal || errs == "" {
		t.Fatalf("invalid --mode should exit 2: %d %q", code, errs)
	}
	if ents, _ := os.ReadDir(bad); len(ents) != 0 {
		t.Fatalf("invalid --mode must write 0 files: %v", ents)
	}
	std := t.TempDir()
	r19OK(t, std, "init", "--lang", "go", "--ci-version", "0.2.900")
	if _, err := os.Stat(filepath.Join(std, ".claude/skills/migrate/SKILL.md")); err != nil {
		t.Fatalf("standard init missing migrate skill: %v", err)
	}
}

func r19ProductPRD(fr1Body, openOQ string) string {
	return "# PRD\n- Status: Draft\n- Current-Release: 1\n\n## 2. 统一语言\n| ID | 术语 | 代码名 | 定义 | 禁用别名 |\n|---|---|---|---|---|\n| TERM-001 | 需求 | Requirement | x | |\n\n## 3. 功能需求\n\n### FR-001 需求一\n- Status: Active\n- Release: 1\n- Priority: P0\n\n" + fr1Body + "\n\n- AC-001-1: 返回结果。\n  - AC-001-1/N1: 正常\n  - AC-001-1/E1: 异常\n\n### FR-002 需求二\n- Status: Active\n- Release: 1\n- Priority: P1\n\n第二条需求。\n\n- AC-002-1: 返回状态。\n  - AC-002-1/N1: 正常\n  - AC-002-1/E1: 异常\n\n## 4. 非功能需求\n不预留扩展。\n\n### NFR-001 约束\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n\n- AC-N001-1: 确定性。\n  - AC-N001-1/N1: 正常\n  - AC-N001-1/E1: 异常\n\n## 6. 待澄清项\n" + openOQ + "\n"
}

func r19MakeProductBundle(t *testing.T, fr1Body string) string {
	t.Helper()
	prod := t.TempDir()
	putFile(t, prod, "harness.json", `{"mode":"product"}`)
	putFile(t, prod, "docs/PRD.md", r19ProductPRD(fr1Body, ""))
	r19Must(t, app.Approve(prod, "prd", &r17FakeTerm{confirm: true}))
	out := filepath.Join(t.TempDir(), "bundle")
	r19OK(t, prod, "export", "spec", "--out", out)
	return out
}

func TestRelease19_AC_080_2_N1_AC_080_2_E1_AC_080_2_B1(t *testing.T) {
	openDir := t.TempDir()
	putFile(t, openDir, "harness.json", `{"mode":"product"}`)
	putFile(t, openDir, "docs/PRD.md", r19ProductPRD("初始说明。", "### OQ-001 未决\n- Status: Open\n- Relates: FR-001\n"))
	badOut := filepath.Join(t.TempDir(), "bad")
	if _, _, code := runIn(t, openDir, "export", "spec", "--out", badOut); code == ExitOK {
		t.Fatalf("Open OQ must block export spec")
	}
	if _, err := os.Stat(filepath.Join(badOut, app.SpecManifestFile)); !os.IsNotExist(err) {
		t.Fatalf("blocked export spec must not write manifest")
	}
	prod := t.TempDir()
	putFile(t, prod, "harness.json", `{"mode":"product"}`)
	putFile(t, prod, "docs/PRD.md", r19ProductPRD("初始说明。", ""))
	r19Must(t, app.Approve(prod, "prd", &r17FakeTerm{confirm: true}))
	out1, out2 := filepath.Join(t.TempDir(), "b1"), filepath.Join(t.TempDir(), "b2")
	r19OK(t, prod, "export", "spec", "--out", out1)
	r19OK(t, prod, "export", "spec", "--out", out2)
	m1, _ := os.ReadFile(filepath.Join(out1, app.SpecManifestFile))
	m2, _ := os.ReadFile(filepath.Join(out2, app.SpecManifestFile))
	if !bytes.Equal(m1, m2) || !strings.Contains(string(m1), "h@example.com") {
		t.Fatalf("spec-manifest.json must be deterministic with approval provenance")
	}
}

func TestRelease19_AC_080_3_N1_AC_080_3_N2_AC_080_3_E1_AC_080_3_B1(t *testing.T) {
	b1 := r19MakeProductBundle(t, "初始说明。")
	eng := t.TempDir()
	putFile(t, eng, "docs/architecture/overview.md", "# 架构\n- Status: Draft\n\n### MOD-01 m1\n- Status: Active\n- Paths: a/**\n- Public: a/a.go\n- Depends:\n- Interfaces:\n- Covers: FR-001, NFR-001\n- Core: false\n- Coverage: 80\n\n### MOD-02 m2\n- Status: Active\n- Paths: b/**\n- Public: b/b.go\n- Depends:\n- Interfaces:\n- Covers: FR-002\n- Core: false\n- Coverage: 80\n")
	r19OK(t, eng, "sync", "spec", b1)
	if lockRaw, _ := os.ReadFile(filepath.Join(eng, "harness.lock")); !strings.Contains(string(lockRaw), `"source"`) {
		t.Fatalf("harness.lock missing source provenance")
	}
	r19Must(t, app.Approve(eng, "docs/architecture/overview.md", &r17FakeTerm{confirm: true}))
	b2 := r19MakeProductBundle(t, "新版说明。")
	beforePRD, _ := os.ReadFile(filepath.Join(eng, "docs/PRD.md"))
	if outDry := r19OK(t, eng, "sync", "spec", b2, "--dry-run"); !strings.Contains(outDry, "MOD-01") || strings.Contains(outDry, "MOD-02") {
		t.Fatalf("dry-run mismatch: %s", outDry)
	}
	if afterDry, _ := os.ReadFile(filepath.Join(eng, "docs/PRD.md")); !bytes.Equal(beforePRD, afterDry) {
		t.Fatalf("--dry-run modified disk")
	}
	r19OK(t, eng, "sync", "spec", b2)
	pf1, err1 := app.Preflight(eng, "MOD-01", false)
	pf2, err2 := app.Preflight(eng, "MOD-02", false)
	if err1 != nil || err2 != nil || len(pf1.Pending) != 1 || len(pf2.Pending) != 0 {
		t.Fatalf("MOD-01/MOD-02 pending mismatch: %d/%d", len(pf1.Pending), len(pf2.Pending))
	}
	putFile(t, b2, "docs/PRD.md", "# tampered\n")
	beforeTamper, _ := os.ReadFile(filepath.Join(eng, "docs/PRD.md"))
	if _, _, code := runIn(t, eng, "sync", "spec", b2); code == ExitOK {
		t.Fatalf("tampered bundle must fail")
	}
	if afterTamper, _ := os.ReadFile(filepath.Join(eng, "docs/PRD.md")); !bytes.Equal(beforeTamper, afterTamper) {
		t.Fatalf("failed sync spec modified disk")
	}
}

func r19SetupProvider(t *testing.T, dir, sig string, withEvt bool) {
	t.Helper()
	putFile(t, dir, "docs/PRD.md", "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 订单\n- Status: Active\n- Release: 1\n- Priority: P0\n")
	putFile(t, dir, "docs/architecture/overview.md", "# 架构\n- Status: Draft\n\n### MOD-01 api\n- Status: Active\n- Owner: @core\n- Paths: api/**\n- Public: api/api.go\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n")
	putFile(t, dir, "docs/architecture/modules/MOD-01-api.md", "# MOD-01\n- Status: Draft\n\n### IF-001 API\n- Module: MOD-01\n- Covers: FR-001\n\n```go\n// IF-001\n"+sig+"\n```\n")
	putFile(t, dir, "docs/architecture/interfaces.txt", "IF-001\n"+sig+"\n")
	if withEvt {
		putFile(t, dir, "docs/architecture/events.md", "# 事件\n- Status: Draft\n\n### EVT-01 OrderCreated\n- Status: Active\n- Publisher: MOD-01\n- Subscribers: External\n- Covers: FR-001\n\n```go\n// EVT-01\ntype OrderCreated struct { ID string }\n```\n")
		putFile(t, dir, "docs/architecture/events.txt", "EVT-01\ntype OrderCreated struct { ID string }\n")
	}
}

func r19SetupConsumer(t *testing.T, dir, ref string) {
	t.Helper()
	putFile(t, dir, "docs/PRD.md", "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 订单\n- Status: Active\n- Release: 1\n- Priority: P0\n")
	putFile(t, dir, "docs/architecture/overview.md", "# 架构\n- Status: Draft\n\n### MOD-01 web\n- Status: Active\n- Paths: web/**\n- Public: web/a.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n\n"+ref+"\n")
	putFile(t, dir, "harness.json", `{"upstreamContracts":[{"alias":"core","path":"../core/harness-contracts.json"}]}`)
}

func TestRelease19_AC_081_1_N1_AC_081_1_B1_AC_081_1_E1(t *testing.T) {
	p := t.TempDir()
	r19SetupProvider(t, p, "func Create(id string) error", true)
	f1, f2 := filepath.Join(t.TempDir(), "c1.json"), filepath.Join(t.TempDir(), "c2.json")
	r19OK(t, p, "export", "--contracts", "--out", f1)
	r19OK(t, p, "export", "--contracts", "--out", f2)
	b1, _ := os.ReadFile(f1)
	b2, _ := os.ReadFile(f2)
	if !bytes.Equal(b1, b2) || !strings.Contains(string(b1), "IF-001") || !strings.Contains(string(b1), "EVT-01") {
		t.Fatalf("export --contracts must be deterministic")
	}
	pNoEvt := t.TempDir()
	r19SetupProvider(t, pNoEvt, "func Create(id string) error", false)
	r19OK(t, pNoEvt, "export", "--contracts")
	var bundle app.ContractBundle
	raw, _ := os.ReadFile(filepath.Join(pNoEvt, app.DefaultContractsFile))
	if json.Unmarshal(raw, &bundle) != nil || bundle.Commit != "none" || bundle.Events == nil || len(bundle.Events) != 0 {
		t.Fatalf("B1 mismatch: %+v", bundle)
	}
	if _, errs, code := runIn(t, p, "export", "--contracts", "--bad"); code == ExitOK || errs == "" {
		t.Fatalf("unknown flag must fail")
	}
	unwritable := filepath.Join(t.TempDir(), "dir-as-file")
	_ = os.MkdirAll(unwritable, 0o755)
	if _, errs, code := runIn(t, p, "export", "--contracts", "--out", unwritable); code == ExitOK || errs == "" {
		t.Fatalf("unwritable path must fail")
	}
}

func TestRelease19_AC_081_2_N1_AC_081_2_E1_AC_081_2_B1(t *testing.T) {
	ws := t.TempDir()
	prov, cons := filepath.Join(ws, "core"), filepath.Join(ws, "web")
	r19SetupProvider(t, prov, "func Create(id string) error", true)
	r19OK(t, prov, "export", "--contracts")
	plain := t.TempDir()
	putFile(t, plain, "docs/PRD.md", "# PRD\n- Status: Draft\n- Current-Release: 1\n")
	if out := r19OK(t, plain, "check", "ctr.01"); strings.Contains(out, "告警") {
		t.Fatalf("plain repo ctr.01 should have 0 warnings: %s", out)
	}
	r19SetupConsumer(t, cons, "消费 core:IF-001。")
	r19OK(t, cons, "sync", "contracts")
	_ = os.Remove(filepath.Join(prov, app.DefaultContractsFile))
	r19OK(t, cons, "check", "ctr.01")
	r19SetupProvider(t, prov, "func Create(id string, qty int) error", true)
	r19OK(t, prov, "export", "--contracts")
	if outSync := r19OK(t, cons, "sync", "contracts"); !strings.Contains(outSync, "Breaking:") {
		t.Fatalf("sync contracts Breaking missing: %s", outSync)
	}
	r19SetupConsumer(t, cons, "消费 core:IF-999。")
	if _, _, code := runIn(t, cons, "check", "ctr.01"); code != ExitViolated {
		t.Fatalf("core:IF-999 must fail ctr.01: %d", code)
	}
}

func TestRelease19_AC_081_3_N1_AC_081_3_E1_AC_081_3_B1(t *testing.T) {
	empty := t.TempDir()
	if _, errs, code := runIn(t, empty, "workspace", "trace"); code == ExitOK || errs == "" {
		t.Fatalf("workspace trace without manifest must fail")
	}
	if _, errs, code := runIn(t, empty, "workspace", "check"); code == ExitOK || errs == "" {
		t.Fatalf("workspace check without manifest must fail")
	}
	ws := t.TempDir()
	prov, cons := filepath.Join(ws, "core"), filepath.Join(ws, "web")
	r19SetupProvider(t, prov, "func Create(id string) error", true)
	r19OK(t, prov, "export", "--contracts")
	r19SetupConsumer(t, cons, "")
	r19OK(t, cons, "sync", "contracts")
	putFile(t, ws, app.WorkspaceWorkFile, `{"repos":[{"name":"core","path":"core","role":"provider"},{"name":"web","path":"web","role":"consumer"}]}`)
	md := r19OK(t, ws, "workspace", "trace")
	js := r19OK(t, ws, "workspace", "trace", "--format", "json")
	var jObj struct{ Rows []app.TraceRow }
	if json.Unmarshal([]byte(js), &jObj) != nil || len(jObj.Rows) != 1 || !strings.Contains(md, "core:MOD-01") || !strings.Contains(md, "web:MOD-01") {
		t.Fatalf("workspace trace N1 mismatch: md=%s js=%s", md, js)
	}
	r19OK(t, ws, "workspace", "check")
	r19SetupProvider(t, prov, "func Create(id string, v2 bool) error", true)
	jsChk, _, codeChk := runIn(t, ws, "workspace", "check", "--json")
	var chk app.WorkspaceCheckReport
	if codeChk != ExitViolated || json.Unmarshal([]byte(jsChk), &chk) != nil || len(chk.Issues) == 0 {
		t.Fatalf("workspace check drift must exit 1: %d %s", codeChk, jsChk)
	}
	putFile(t, ws, app.WorkspaceWorkFile, `{"repos":[{"name":"ghost","path":"missing-repo"}]}`)
	if _, _, codeMiss := runIn(t, ws, "workspace", "check"); codeMiss != ExitViolated {
		t.Fatalf("workspace check missing repo must exit 1: %d", codeMiss)
	}
}

func TestRelease19_AllAcceptanceCasesCovered(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("无法定位当前测试文件路径")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))
	prdBytes, err := os.ReadFile(filepath.Join(root, "docs", "PRD.md"))
	r19Must(t, err)
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`AC-0(?:79|80|81)-\d+/[NEB]\d+`).FindAllString(string(prdBytes), -1) {
		seen[m] = true
	}
	if len(seen) < 28 {
		t.Fatalf("PRD Release 19 用例不足：%d", len(seen))
	}
	testFuncRe := regexp.MustCompile(`(?m)^func\s+(Test\w+)\s*\(`)
	var testFuncs []string
	r19Must(t, filepath.WalkDir(filepath.Join(root, "internal"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, "_integration_test.go") {
			return err
		}
		b, rerr := os.ReadFile(p)
		for _, m := range testFuncRe.FindAllSubmatch(b, -1) {
			testFuncs = append(testFuncs, string(m[1]))
		}
		return rerr
	}))
	all := "\n" + strings.Join(testFuncs, "\n") + "\n"
	var missing []string
	for c := range seen {
		if !strings.Contains(all, strings.NewReplacer("-", "_", "/", "_").Replace(c)) {
			missing = append(missing, c)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Fatalf("缺少集成测试的 Release 19 验收用例（%d）：%v", len(missing), missing)
	}
}
