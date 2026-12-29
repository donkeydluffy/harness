package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestFoundationSimplification_AC_119_1_N1_AC_119_1_E1_AC_119_1_B1(t *testing.T) {
	t.Parallel()
	// AC-119-1/N1：底座精简后本仓库接口快照零漂移、静态规则通过、Windows 交叉编译通过且锁文件与 token 输出确定性一致。
	snap, err := workspace.Load(repoRoot, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatalf("load repoRoot: %v", err)
	}
	wantIf := readFile(t, repoRoot, "docs/architecture/interfaces.txt")
	if gotIf := string(workspace.FormatInterfaces(snap.ExtractInterfaces())); gotIf != wantIf {
		t.Fatalf("接口快照存在未登记漂移")
	}
	wantPass(t, checkJSON(t, repoRoot, "if", "pkg", "arch.01", "arch.02", "arch.03", "arch.04", "trace", "adr", "term", "doc"))

	winBin := filepath.Join(t.TempDir(), "harness.exe")
	buildCmd := exec.Command(goBin(t), "build", "-buildvcs=false", "-o", winBin, "./cmd/harness")
	buildCmd.Dir = repoRoot
	buildCmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("Windows 交叉构建失败: %v\n%s", err, out)
	}
	if info, err := os.Stat(winBin); err != nil || info.Size() == 0 {
		t.Fatalf("Windows 产物无效: %v", err)
	}

	dir := goUnitRepo(t, nil)
	snapshotOK(t, dir)
	unitOK(t, dir)
	if r := runHarness(t, dir, "lock"); r.Code != 0 {
		t.Fatalf("first lock failed: %v", r)
	}
	lockA := readFile(t, dir, "harness.lock")
	if r := runHarness(t, dir, "lock"); r.Code != 0 {
		t.Fatalf("second lock failed: %v", r)
	}
	if lockB := readFile(t, dir, "harness.lock"); lockA != lockB {
		t.Fatalf("锁文件同态重算非确定性")
	}
	wantPass(t, checkJSON(t, dir, "if", "unit"))

	// AC-119-1/E1：丢失接口锚点、核心模块覆盖率低于声明阈值、篡改锁文件或单提交超过 400 行上限均须阻断。
	origStore := readFile(t, dir, "internal/store/store.go")
	writeFile(t, dir, "internal/store/store.go", strings.Replace(origStore, "// harness:IF-002\n", "", 1))
	wantViolation(t, checkJSON(t, dir, "if.01"), "if.01", "IF-002")
	writeFile(t, dir, "internal/store/store.go", origStore)

	setModuleCoverage(t, dir, "MOD-01", 50.0)
	wantViolation(t, checkJSON(t, dir, "unit.03"), "unit.03", "MOD-01")
	unitOK(t, dir)

	writeFile(t, dir, "harness.lock", strings.Replace(lockA, "sha256:", "sha256:0000", 1))
	if r := runHarness(t, dir, "check", "lock"); r.Code == 0 {
		t.Fatalf("篡改锁文件摘要后 lock 检查应阻断")
	}
	writeFile(t, dir, "harness.lock", lockA)

	// AC-119-1/E1 & B1：超出单提交 400 行上限、缺少 Task 尾注或超出任务 Scope 均被阻断，合规小切片通过。
	wantViolation(t, checkLast(t, commitRepo(t, map[string]string{"internal/core/big.go": "package core\n" + lines(405)}, "feat: oversize\n\nTask: T-003")), "commit.03", "400")
	wantViolation(t, checkLast(t, commitRepo(t, coreChange, "feat: missing trailer")), "commit.01", "Task")
	wantViolation(t, checkLast(t, commitRepo(t, map[string]string{"internal/plugin/p.go": "package plugin\n"}, "feat: wrong scope\n\nTask: T-003")), "commit.02", "T-003")
	wantPass(t, checkLast(t, commitRepo(t, coreChange, "refactor: valid small slice\n\nTask: T-003")))

	if t401 := snap.Project.ByID["T-401"]; t401 == nil || (t401.Fields["Status"] != "Blocked" && t401.Fields["Status"] != "InProgress" && t401.Fields["Status"] != "Done") {
		t.Fatalf("既有四批原生阻断基线异常: %+v", t401)
	}

	// 六底座联合回归：设计 token 五端确定性生成（design + tokenfmt）与自定义声明式/命令规则自检（custom + model + shell）。
	uiDir := writeTree(t, map[string]string{
		"harness.json": `{"uiFormats":["css","tailwind","swift","compose","xaml"]}`,
		"design/tokens.json": `{
  "color": {
    "primary": {"$type":"color","$value":"#1a56db","$extensions":{"com.harness.dark":"#60a5fa"}},
    "surface": {"$type":"color","$value":"#ffffff","$extensions":{"com.harness.dark":"#0f172a"}}
  },
  "spacing": {"md": {"$type":"dimension","$value":"16px"}},
  "font-size": {"body": {"$type":"dimension","$value":"1rem"}}
}`,
	})
	if r := runHarness(t, uiDir, "ui", "build"); r.Code != 0 {
		t.Fatalf("first ui build failed: %v", r)
	}
	uiFiles := []string{"design/tokens.css", "design/tailwind.theme.js", "design/DesignTokens.swift", "design/DesignTokens.kt", "design/Tokens.xaml", "design/Tokens.xcassets/ColorPrimary.colorset/Contents.json"}
	firstUI := map[string]string{}
	for _, p := range uiFiles {
		firstUI[p] = readFile(t, uiDir, p)
	}
	if r := runHarness(t, uiDir, "ui", "build"); r.Code != 0 {
		t.Fatalf("second ui build failed: %v", r)
	}
	for _, p := range uiFiles {
		if got := readFile(t, uiDir, p); got != firstUI[p] {
			t.Fatalf("ui build 输出 %s 非确定性", p)
		}
	}

	customDir := writeTree(t, map[string]string{
		"harness.json": `{
  "rules": [
    {"id":"acme.01","kind":"required","entity":"FR","field":"Owner","samples":"rules/acme01"},
    {"id":"acme.02","kind":"command","command":"grep -q '\"Owner\"' && printf '[]' || printf '[{\"file\":\"docs/PRD.md\",\"line\":1,\"message\":\"missing owner\"}]'","samples":"rules/acme02"}
  ]
}`,
		"docs/PRD.md":                        "# PRD: ok\n\n### FR-001 特性\n- Status: Active\n- Owner: team-a\n",
		"rules/acme01/ok/docs/PRD.md":        "# PRD: ok\n\n### FR-001 特性\n- Status: Active\n- Owner: team-a\n",
		"rules/acme01/violation/docs/PRD.md": "# PRD: bad\n\n### FR-001 特性\n- Status: Active\n",
		"rules/acme02/ok/docs/PRD.md":        "# PRD: ok\n\n### FR-001 特性\n- Status: Active\n- Owner: team-a\n",
		"rules/acme02/violation/docs/PRD.md": "# PRD: bad\n\n### FR-001 特性\n- Status: Active\n",
	})
	wantPass(t, checkJSON(t, customDir, "acme.01", "acme.02"))
	writeFile(t, customDir, "docs/PRD.md", "# PRD: bad\n\n### FR-001 特性\n- Status: Active\n")
	c := checkJSON(t, customDir, "acme.01", "acme.02")
	wantViolation(t, c, "acme.01", "Owner")
	wantViolation(t, c, "acme.02", "missing owner")
}
