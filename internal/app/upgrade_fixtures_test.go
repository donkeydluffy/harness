package app_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

type fixtureTemplate struct {
	dir      string
	approved map[string]bool
}

var (
	fixtureCacheMu  sync.Mutex
	fixtureCache    = map[string]fixtureTemplate{}
	stdReportsMu    sync.Mutex
	stdReportsCache = map[string]map[string][]byte{}
)

func binDigest(bin string) string {
	b, err := os.ReadFile(bin)
	if err != nil {
		return bin
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}

func applyStdReports(t *testing.T, bin, bKey, dir, name string) {
	t.Helper()
	stdFiles := []string{
		"docs/architecture/interfaces.txt",
		".harness/reports/go.jsonl",
		".harness/reports/integration-go.json",
		".harness/reports/lint.json",
		".harness/reports/unit.json",
	}
	stdReportsMu.Lock()
	cached := stdReportsCache[bKey]
	if cached != nil {
		stdReportsMu.Unlock()
		for rel, data := range cached {
			writeFile(t, dir, rel, string(data))
		}
		return
	}
	defer stdReportsMu.Unlock()
	for _, args := range [][]string{{"snapshot"}, {"check", "integration"}, {"check", "lint"}, {"check", "unit"}} {
		if r := r23RunBin(t, bin, dir, "", args...); r.Code != 0 {
			t.Fatalf("fixture %s %v failed: %s%s", name, args, r.Stdout, r.Stderr)
		}
	}
	saved := make(map[string][]byte, len(stdFiles))
	for _, rel := range stdFiles {
		saved[rel] = []byte(readFile(t, dir, rel))
	}
	stdReportsCache[bKey] = saved
}

type upgradeFixtureSpec struct {
	Name            string         `json:"name"`
	Mode            string         `json:"mode"`
	Agents          []string       `json:"agents"`
	CIVersion       string         `json:"ciVersion"`
	LockVersion     int            `json:"lockVersion"`
	OmitManifest    bool           `json:"omitManifest"`
	DropSkills      []string       `json:"dropSkills"`
	DeprecatedSkill string         `json:"deprecatedSkill"`
	CustomSettings  map[string]any `json:"customSettings"`
}

func loadUpgradeFixtures(t *testing.T) []upgradeFixtureSpec {
	t.Helper()
	base := filepath.Join(repoRoot, "internal", "app", "testdata", "upgrade_fixtures")
	entries, err := os.ReadDir(base)
	if err != nil {
		t.Fatalf("read upgrade_fixtures dir: %v", err)
	}
	var out []upgradeFixtureSpec
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(base, e.Name(), "fixture.json"))
		if err != nil {
			t.Fatalf("read fixture %s: %v", e.Name(), err)
		}
		var spec upgradeFixtureSpec
		if err := json.Unmarshal(raw, &spec); err != nil {
			t.Fatalf("parse fixture %s: %v", e.Name(), err)
		}
		out = append(out, spec)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	if len(out) < 3 {
		t.Fatalf("expected >= 3 golden upgrade fixtures, got %d", len(out))
	}
	return out
}

func materializeUpgradeFixture(t *testing.T, bin string, spec upgradeFixtureSpec) (string, map[string]bool) {
	t.Helper()
	bKey := binDigest(bin)
	if testCacheDir == "" {
		dir := t.TempDir()
		return dir, materializeUpgradeFixtureInto(t, bin, bKey, spec, dir)
	}
	specRaw, _ := json.Marshal(spec)
	sum := sha256.Sum256(append([]byte(bKey+"\x00"), specRaw...))
	key := hex.EncodeToString(sum[:8])

	tpl := func() fixtureTemplate {
		fixtureCacheMu.Lock()
		defer fixtureCacheMu.Unlock()
		if cached, ok := fixtureCache[key]; ok {
			return cached
		}
		tplDir := filepath.Join(testCacheDir, "fixtures", key)
		ok := false
		defer func() {
			if !ok {
				os.RemoveAll(tplDir)
			}
		}()
		if err := os.MkdirAll(tplDir, 0o755); err != nil {
			t.Fatal(err)
		}
		approved := materializeUpgradeFixtureInto(t, bin, bKey, spec, tplDir)
		created := fixtureTemplate{dir: tplDir, approved: approved}
		fixtureCache[key] = created
		ok = true
		return created
	}()

	dst := t.TempDir()
	copyTreeWritable(t, tpl.dir, dst)
	return dst, maps.Clone(tpl.approved)
}

func materializeUpgradeFixtureInto(t *testing.T, bin, bKey string, spec upgradeFixtureSpec, dir string) map[string]bool {
	t.Helper()
	r24GitOut(t, dir, "init", "-q", "-b", "main")
	r24GitOut(t, dir, "config", "user.name", "fixture")
	r24GitOut(t, dir, "config", "user.email", "fixture@example.com")

	initArgs := []string{"init", "--agent", strings.Join(spec.Agents, ","), "--ci-version", spec.CIVersion}
	if spec.Mode == "product" {
		initArgs = append(initArgs, "--mode", "product")
	} else {
		initArgs = append(initArgs, "--lang", "go")
	}
	if r := r23RunBin(t, bin, dir, "", initArgs...); r.Code != 0 {
		t.Fatalf("fixture %s init failed: %d %s%s", spec.Name, r.Code, r.Stdout, r.Stderr)
	}

	if spec.Mode == "product" {
		writeFile(t, dir, "docs/PRD.md", fixtureProductPRD)
	} else {
		// 在标准 Go 夹具的 harness.json 中声明 start: none 以通过 smoke.01
		cfgRaw := readFile(t, dir, "harness.json")
		writeFile(t, dir, "harness.json", strings.Replace(cfgRaw, "{\n", "{\n  \"start\": \"none: fixture library\",\n", 1))
		writeFile(t, dir, "go.mod", "module fixture\n\ngo 1.22\n")
		writeFile(t, dir, "internal/core/core.go", "package core\n\n// harness:IF-001\nfunc Ping() string { return \"ok\" }\n")
		writeFile(t, dir, "internal/core/core_integration_test.go", fixtureGoTests)
		writeFile(t, dir, "docs/PRD.md", fixtureStandardPRD)
		writeFile(t, dir, "docs/architecture/overview.md", fixtureArchOverview)
		writeFile(t, dir, "docs/architecture/modules/MOD-01-core.md", fixtureArchMod01)
		writeFile(t, dir, "docs/tasks.md", fixtureTasks)
		writeFile(t, dir, "docs/progress.md", "# 进度记录\n\n- Status: Draft\n- Updated: 2026-12-01\n\n## 记录\n\n### 2026-12-01 T-001\n- 结论：Done。\n- 遗留：无。\n")
		applyStdReports(t, bin, bKey, dir, spec.Name)
	}

	// 写入全部已批准单位锁文件（按 spec.LockVersion 模拟 v2 或 v3 历史锁）
	snap, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatalf("fixture %s load: %v", spec.Name, err)
	}
	units := approval.Units(snap)
	lk := &lock.Lock{Version: lock.SlimVersion, Items: snap.LockItems(), Units: approval.Record(snap, units, "fixture-reviewer", time.Now())}
	beforeApproved := map[string]bool{}
	for _, u := range units {
		beforeApproved[u.ID] = true
	}
	if spec.LockVersion == lock.UnitVersion {
		lk.Version = lock.UnitVersion
		if err := lk.Write(filepath.Join(dir, lock.File)); err != nil {
			t.Fatal(err)
		}
		os.Remove(r23Path(dir, lock.TextStoreFile))
	} else {
		if err := lk.WriteV3(filepath.Join(dir, lock.File), r23Path(dir, lock.TextStoreFile), nil); err != nil {
			t.Fatal(err)
		}
	}

	// 注入自定义用户 .claude/settings.json 顶层字段
	if len(spec.CustomSettings) > 0 {
		raw, err := os.ReadFile(r23Path(dir, ".claude/settings.json"))
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		for k, v := range spec.CustomSettings {
			doc[k] = v
		}
		b, _ := json.MarshalIndent(doc, "", "  ")
		writeFile(t, dir, ".claude/settings.json", string(b)+"\n")
	}
	for _, sk := range spec.DropSkills {
		os.RemoveAll(filepath.Join(dir, ".claude", "skills", sk))
	}
	if spec.DeprecatedSkill != "" {
		writeFile(t, dir, spec.DeprecatedSkill, "# deprecated skill\n")
		mf := r23ReadManifest(t, dir)
		mf.Managed[spec.DeprecatedSkill] = lock.ManagedFile{Tier: "managed", SHA256: lock.HashContent([]byte("# deprecated skill\n"))}
		if err := mf.WriteManifest(r23Path(dir, lock.ManifestFile)); err != nil {
			t.Fatal(err)
		}
	}
	if spec.OmitManifest {
		os.Remove(r23Path(dir, lock.ManifestFile))
	}
	r23CommitAll(t, dir, "fixture-"+spec.Name)
	return beforeApproved
}

// runUpgradeFixtureRegression 对单个历史夹具执行升级与全套不变量回归校验；
// 任意不变量失败均在错误消息中携带夹具名称（AC-091-2/E1）。
func runUpgradeFixtureRegression(t *testing.T, bin string, spec upgradeFixtureSpec, targetVer string, tamper func(dir string)) error {
	t.Helper()
	dir, beforeApproved := materializeUpgradeFixture(t, bin, spec)
	if r := r23RunBin(t, bin, dir, "", "upgrade", "--ci-version", targetVer); r.Code != 0 {
		return fmt.Errorf("[fixture:%s] harness upgrade 失败（code=%d）：%s%s", spec.Name, r.Code, r.Stdout, r.Stderr)
	}
	if tamper != nil {
		tamper(dir)
	}

	// 1. 零新增失效批准单位
	afterSnap, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		return fmt.Errorf("[fixture:%s] 升级后加载快照失败：%v", spec.Name, err)
	}
	afterStates := approval.Evaluate(afterSnap)
	for id := range beforeApproved {
		if st, ok := afterStates[id]; !ok || st.State != approval.Approved {
			return fmt.Errorf("[fixture:%s] 升级后已批准单位 %s 意外失效（state=%v）", spec.Name, id, st.State)
		}
	}

	// 2. 清单与托管资产对齐 + v3 锁文件
	mf, err := lock.ReadManifest(r23Path(dir, lock.ManifestFile))
	if err != nil || mf == nil || mf.HarnessVersion != targetVer {
		return fmt.Errorf("[fixture:%s] 升级清单未对齐目标版本 %s：mf=%+v err=%v", spec.Name, targetVer, mf, err)
	}
	lk, err := lock.Read(filepath.Join(dir, lock.File))
	if err != nil || lk.Version != lock.SlimVersion {
		return fmt.Errorf("[fixture:%s] 锁文件未升级至 v3：v=%v err=%v", spec.Name, lk, err)
	}
	if spec.DeprecatedSkill != "" {
		if _, err := os.Stat(r23Path(dir, spec.DeprecatedSkill)); !os.IsNotExist(err) {
			return fmt.Errorf("[fixture:%s] 废弃 skill %s 未被清理", spec.Name, spec.DeprecatedSkill)
		}
	}

	// 3. 模式边界隔离（标准模式与产品模式互不误写专属资产，AC-091-2/B1）
	if spec.Mode == "product" {
		for _, forbid := range []string{".claude/skills/implement/SKILL.md", ".claude/skills/architect/SKILL.md", ".claude/skills/migrate/SKILL.md", "docs/tasks.md"} {
			if _, err := os.Stat(r23Path(dir, forbid)); !os.IsNotExist(err) {
				return fmt.Errorf("[fixture:%s] 产品模式误写入标准模式资产 %s", spec.Name, forbid)
			}
		}
		for _, need := range []string{".claude/skills/clarify/SKILL.md", ".claude/skills/change/SKILL.md", ".claude/skills/ui/SKILL.md"} {
			if _, err := os.Stat(r23Path(dir, need)); err != nil {
				return fmt.Errorf("[fixture:%s] 产品模式缺少核心 skill %s", spec.Name, need)
			}
		}
	} else {
		for _, need := range []string{".claude/skills/implement/SKILL.md", ".claude/skills/evolve/SKILL.md", ".claude/skills/migrate/SKILL.md"} {
			if _, err := os.Stat(r23Path(dir, need)); err != nil {
				return fmt.Errorf("[fixture:%s] 标准模式缺少托管 skill %s", spec.Name, need)
			}
		}
		if strings.Contains(readFile(t, dir, "harness.json"), `"product"`) {
			return fmt.Errorf("[fixture:%s] 标准模式不应误写 product 模式配置", spec.Name)
		}
	}

	// 4. cfg.02、全量 harness check（退出码 0）与 harness doctor 全部通过
	if r := r23RunBin(t, bin, dir, "", "check", "cfg.02"); r.Code != 0 {
		return fmt.Errorf("[fixture:%s] cfg.02 失败（code=%d）：%s%s", spec.Name, r.Code, r.Stdout, r.Stderr)
	}
	if r := r23RunBin(t, bin, dir, "", "check"); r.Code != 0 {
		return fmt.Errorf("[fixture:%s] 全量 harness check 失败（code=%d）：%s%s", spec.Name, r.Code, r.Stdout, r.Stderr)
	}
	if r := r23RunBin(t, bin, dir, "", "doctor"); r.Code != 0 {
		return fmt.Errorf("[fixture:%s] harness doctor 失败（code=%d）：%s%s", spec.Name, r.Code, r.Stdout, r.Stderr)
	}
	return nil
}

func TestUpgradeFixtures_GoldenRegression(t *testing.T) {
	t.Parallel()
	bin25 := buildIn(t, repoRoot, "-buildvcs=false", "-ldflags", ciFixtureFlags+" -X github.com/donkeydluffy/harness/internal/version.injected=v0.25.0")
	for _, spec := range loadUpgradeFixtures(t) {
		t.Run(spec.Name, func(t *testing.T) {
			t.Parallel()
			if err := runUpgradeFixtureRegression(t, bin25, spec, "0.25.0", nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

const fixtureGoTests = `package core_test

import (
	"fixture/internal/core"
	"testing"
)

func assertPing(t *testing.T) {
	if core.Ping() != "ok" {
		t.Fatal("bad")
	}
}
func TestPing_IF_001(t *testing.T)       { assertPing(t) }
func TestPing_AC_001_1_N1(t *testing.T)  { assertPing(t) }
func TestPing_AC_001_1_E1(t *testing.T)  { assertPing(t) }
func TestPing_AC_N001_1_N1(t *testing.T) { assertPing(t) }
func TestPing_AC_N001_1_E1(t *testing.T) { assertPing(t) }
`

const fixtureProductPRD = `# PRD: demo
- Status: Approved
- Version: 1.0
- Current-Release: 1
- Updated: 2026-12-01

## 2. 统一语言（Glossary）
| ID | 术语 | 代码名 | 定义 | 禁用别名 |
|---|---|---|---|---|
| TERM-001 | 探针 | Ping | 健康探测 | |

## 3. 功能需求
### FR-001 健康探测
- Status: Active
- Release: 1
- Priority: P0
提供基础探针。
- AC-001-1: 返回非空状态。
  - AC-001-1/N1: 正常返回 ok
  - AC-001-1/E1: 异常返回非空

## 4. 非功能需求
Release 1 不预留扩展。
### NFR-001 离线运行
- Status: Active
- Release: 1
- Priority: P0
- Type: Constraint
不依赖外网。
- AC-N001-1: 全程离线运行。
  - AC-N001-1/N1: 离线返回正常
  - AC-N001-1/E1: 离线不返回空值

## 5. 变更日志
| ID | 日期 | 类型 | 涉及 | 原因 |
|---|---|---|---|---|
| CHG-001 | 2026-12-01 | 新增 | FR-001, NFR-001, harness.json | 初始需求 |
`

const fixtureStandardPRD = fixtureProductPRD

const fixtureArchOverview = `# 架构总览：demo

- Status: Approved
- Updated: 2026-12-01
- PRD: 1.0

## 2. 模块

### MOD-01 core
- Status: Active
- Paths: internal/core/**
- Public: internal/core/core.go
- Depends:
- Interfaces: IF-001
- Covers: FR-001, NFR-001
- Core: true
- Coverage: 80

核心探针模块。
`

const fixtureArchMod01 = "# MOD-01 core 详细设计\n\n- Status: Approved\n\n## 接口\n\n### IF-001 Ping\n- Module: MOD-01\n- Covers: FR-001, NFR-001\n\n```go\n// IF-001\nfunc Ping() string\n```\n"

const fixtureTasks = `# 任务列表

- Status: Approved
- Updated: 2026-12-01

### T-001 实现核心探针
- Status: Done
- Covers: AC-001-1, AC-N001-1
- Design: MOD-01, IF-001
- Scope: internal/core/**
- Depends:

实现 Ping 接口与集成测试。
`
