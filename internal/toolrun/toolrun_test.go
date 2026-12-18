package toolrun

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func snapshot(t *testing.T, files map[string]string) *workspace.Snapshot {
	t.Helper()
	dir := t.TempDir()
	for rel, c := range files {
		p := filepath.Join(dir, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(c), 0o644)
	}
	s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestLint_IF_030(t *testing.T) {
	files := parse("", ".", lang.Tool{Cmd: "gofmt -l .", Output: "files"}, "./a.go\nWould reformat: b.py\n2 files would be reformatted\n", 0)
	if len(files) != 2 || files[0].File != "a.go" || files[1].File != "b.py" || files[0].Tool != "gofmt" {
		t.Errorf("files 格式：%+v", files)
	}
	lines := parse("", ".", lang.Tool{Cmd: "go vet ./...", Output: "lines"}, "# demo/a\nvet: ./a/c.go:5:2: bad arg\n", 1)
	if len(lines) != 1 || lines[0] != (testreport.LintIssue{File: "a/c.go", Line: 5, Tool: "go vet", Msg: "bad arg"}) {
		t.Errorf("lines 格式：%+v", lines)
	}
	failed := parse("", ".", lang.Tool{Cmd: "eslint .", Output: "lines"}, "Oops! Something went wrong\n", 2)
	if len(failed) != 1 || failed[0].File != "" || !strings.Contains(failed[0].Msg, "退出码 2") || !strings.Contains(failed[0].Msg, "Oops") {
		t.Errorf("退出码非 0 而没有解析出问题时应记一条问题：%+v", failed)
	}
	if ok := parse("", ".", lang.Tool{Cmd: "eslint .", Output: "lines"}, "", 0); len(ok) != 0 {
		t.Errorf("没有输出时没有问题：%+v", ok)
	}
	root := t.TempDir()
	abs := parse(root, ".", lang.Tool{Cmd: "cargo fmt --check --message-format short", Output: "files"}, filepath.Join(root, "src", "main.rs")+"\n/elsewhere/x.rs\n", 1)
	if len(abs) != 2 || abs[0].File != "src/main.rs" || abs[1].File != "/elsewhere/x.rs" {
		t.Errorf("项目根下的绝对路径应转为相对路径，根外的保持原样：%+v", abs)
	}
	absLines := parse(root, ".", lang.Tool{Cmd: "cargo clippy", Output: "lines"}, filepath.Join(root, "src", "a.rs")+":3:1: warning: x\n", 1)
	if len(absLines) != 1 || absLines[0].File != "src/a.rs" || absLines[0].Line != 3 {
		t.Errorf("lines 格式中的绝对路径：%+v", absLines)
	}
	// cwd 换算：相对路径加 cwd 前缀，绝对路径按 root 换算
	cwdOut := parse(root, "crates", lang.Tool{Cmd: "cargo clippy", Output: "lines"}, "src/lib.rs:4:1: warn\n"+filepath.Join(root, "crates", "src", "main.rs")+":2:1: err\n", 1)
	if len(cwdOut) != 2 || cwdOut[0].File != "crates/src/lib.rs" || cwdOut[1].File != "crates/src/main.rs" {
		t.Errorf("cwd 路径换算：%+v", cwdOut)
	}
	// MSBuild 文件(行,列): 级别 代码: 消息 格式（dotnet format / dotnet build，AC-063-2）
	msbOut := parse(root, "apps/win", lang.Tool{Cmd: "dotnet build -warnaserror", Output: "lines"},
		"Program.cs(12,5): error CS0168: unused var\n"+filepath.Join(root, "apps", "win", "App.cs")+"(7,1): warning CA1822: static\n", 1)
	if len(msbOut) != 2 || msbOut[0] != (testreport.LintIssue{File: "apps/win/Program.cs", Line: 12, Tool: "dotnet build", Msg: "error CS0168: unused var"}) ||
		msbOut[1] != (testreport.LintIssue{File: "apps/win/App.cs", Line: 7, Tool: "dotnet build", Msg: "warning CA1822: static"}) {
		t.Errorf("MSBuild 输出解析：%+v", msbOut)
	}
	s := snapshot(t, map[string]string{"harness.json": `{"languages": ["python"], "tools": {"python": {"format": "true", "lint": "no-such-tool-x ."}}}`, "a.py": "x = 1\n"})
	if _, err := Lint(s, ""); err == nil || err.(*MissingTool).Command != "no-such-tool-x" {
		t.Errorf("工具缺失时返回 MissingTool：%v", err)
	}
	if _, err := Lint(s, "rust"); err == nil {
		t.Errorf("未声明的 only 语言应返回错误")
	}
	// cwd 下没有该语言源文件时不运行（AC-061-2/B1），即使工具不存在也不报错
	emptyCwd := snapshot(t, map[string]string{
		"harness.json": `{"languages": ["python"], "tools": {"python": {"cwd": "sub", "format": "no-such-tool-x", "lint": "no-such-tool-y"}}}`,
		"a.py":         "x = 1\n",
		"sub/.keep":    "",
	})
	if rep, err := Lint(emptyCwd, "python"); err != nil || len(rep.Issues) != 0 || rep.SourceHash != emptyCwd.LangSourceHash("python") {
		t.Errorf("cwd 无源文件应跳过并写分语言报告：%v %+v", err, rep)
	}
	if r, _ := testreport.ReadLint(testreport.LintPath(emptyCwd.Root, "python")); r == nil {
		t.Errorf("应写入 lint-python.json")
	}
}

const (
	unitOverview = "# 架构总览\n\n### MOD-01 a\n- Status: Active\n- Paths: internal/a/**\n- Public: internal/a/a.go\n- Depends:\n- Interfaces: IF-001, IF-002\n- Covers: FR-001\n- Core: false\n- Coverage: 60\n"
	unitModules  = "# 模块详细设计\n\n### IF-001 A\n- Module: MOD-01\n- Covers: FR-001\n\n### IF-002 B\n- Module: MOD-01\n- Covers: FR-001\n"
	unitGo       = "package a\n\n// harness:IF-001\nfunc A(x int) int {\n\tif x > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n\n// harness:IF-002\nfunc B() int {\n\treturn 2\n}\n"
	// TestB_IF_002 只调用了 A：IF-002 的入口行（第 13 行）未执行
	unitTest = "package a\n\nimport \"testing\"\n\nfunc TestA_IF_001(t *testing.T) { A(1) }\n\nfunc TestB_IF_002(t *testing.T) { A(0) }\n"
)

func TestUnit_IF_031(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("没有 go")
	}
	s := snapshot(t, map[string]string{
		"harness.json": `{"languages": ["go", "protobuf"], "sourcePaths": ["internal/**"]}`, "go.mod": "module demo\n\ngo 1.21\n",
		"docs/architecture/overview.md": unitOverview, "docs/architecture/modules/a.md": unitModules,
		"internal/a/a.go": unitGo, "internal/a/a_test.go": unitTest, "internal/b/b.proto": "syntax = \"proto3\";\n",
	})
	rep, err := Unit(s, "")
	if err != nil || rep.SourceHash != s.SourceHash() || strings.Join(rep.Skipped, ",") != "protobuf" {
		t.Fatalf("没有 Coverer 的语言记为 Skipped：%v %+v", err, rep)
	}
	want := map[string]testreport.IFCoverage{
		"IF-001": {Tests: []string{"TestA_IF_001"}, Passed: true, EntryHit: true},
		"IF-002": {Tests: []string{"TestB_IF_002"}, Passed: true, EntryHit: false},
	}
	if !reflect.DeepEqual(rep.Interfaces, want) {
		t.Fatalf("接口：%+v", rep.Interfaces)
	}
	// 含语句的行 5、6、8、13，全量运行执行了前 3 行
	if got := rep.Modules["MOD-01"]; got != 75 || rep.Lines["MOD-01"] != (testreport.LineCount{Hit: 3, Total: 4}) {
		t.Fatalf("模块覆盖率与行数：%v %+v", rep.Modules, rep.Lines)
	}
	if r, _ := testreport.ReadUnit(filepath.Join(s.Root, testreport.UnitFile)); r == nil || !reflect.DeepEqual(r.Interfaces, want) {
		t.Fatal("应写入 unit 报告")
	}

	// 子目录 cwd + only="go"：写入 unit-go.json，路径带 cwd 前缀
	subOverview := strings.ReplaceAll(unitOverview, "internal/a", "sub/internal/a")
	sub := snapshot(t, map[string]string{
		"harness.json":                   `{"languages": ["go"], "sourcePaths": ["sub/**"], "tools": {"go": {"cwd": "sub"}}}`,
		"sub/go.mod":                     "module demo\n\ngo 1.21\n",
		"docs/architecture/overview.md":  subOverview,
		"docs/architecture/modules/a.md": unitModules,
		"sub/internal/a/a.go":            unitGo,
		"sub/internal/a/a_test.go":       unitTest,
	})
	subRep, err := Unit(sub, "go")
	if err != nil || subRep.SourceHash != sub.LangSourceHash("go") || !reflect.DeepEqual(subRep.Interfaces, want) || subRep.Modules["MOD-01"] != 75 {
		t.Fatalf("sub cwd unit: %v %+v", err, subRep)
	}
	if r, _ := testreport.ReadUnit(testreport.UnitPath(sub.Root, "go")); r == nil || r.Lines["MOD-01"].Total != 4 {
		t.Fatalf("应写入 unit-go.json 并含 Lines：%+v", r)
	}
	if _, err := Unit(sub, "rust"); err == nil {
		t.Fatal("未声明语言应返回错误")
	}
}

func TestTestPattern(t *testing.T) {
	re := regexp.MustCompile(testPattern("IF-002"))
	for name, want := range map[string]bool{"TestSave_IF_002": true, "TestSave_IF_002_Empty": true, "TestSave_IF_0021": false, "TestSave_IF_001": false} {
		if re.MatchString(name) != want {
			t.Errorf("%s 应为 %v", name, want)
		}
	}
}

func TestSmoke_IF_032(t *testing.T) {
	if _, _, err := Smoke(snapshot(t, map[string]string{})); err == nil {
		t.Error("没有声明冒烟命令时返回错误")
	}
	code, tail, err := Smoke(snapshot(t, map[string]string{"harness.json": `{"smoke": "for i in $(seq 1 60); do echo line$i; done; exit 3"}`}))
	if err != nil || code != 3 || len(tail) != 50 || tail[49] != "line60" {
		t.Fatalf("应返回退出码与最后 50 行：%v %d %v", err, code, tail)
	}
	// start 为 none: 时直接运行 smoke，不启动后台进程
	code, tail, err = Smoke(snapshot(t, map[string]string{"harness.json": `{"start": "none: CLI tool", "smoke": "echo ok"}`}))
	if err != nil || code != 0 || len(tail) == 0 || tail[len(tail)-1] != "ok" {
		t.Fatalf("start=none: 应直接运行 smoke：%v %d %v", err, code, tail)
	}
	if runtime.GOOS == "windows" {
		return
	}

	origTimeout, origInterval, origGrace := smokeTimeout, smokeRetryInterval, smokeStopGrace
	smokeTimeout = 2 * time.Second
	smokeRetryInterval = 40 * time.Millisecond
	smokeStopGrace = 200 * time.Millisecond
	t.Cleanup(func() {
		smokeTimeout, smokeRetryInterval, smokeStopGrace = origTimeout, origInterval, origGrace
	})

	// 1. 后台常驻 start（含子进程）延迟就绪后 smoke 成功，退出前终止整个进程组
	s1 := snapshot(t, map[string]string{
		"harness.json": `{"start": "sleep 30 & echo $! > child.pid; sleep 0.12; touch ready; wait", "smoke": "test -f ready && echo ready-ok"}`,
	})
	code, tail, err = Smoke(s1)
	if err != nil || code != 0 || len(tail) == 0 || tail[len(tail)-1] != "ready-ok" {
		t.Fatalf("常驻 start 重试后应成功：%v %d %v", err, code, tail)
	}
	assertPIDDead(t, filepath.Join(s1.Root, "child.pid"))

	// 2. smoke 超时始终失败，退出前同样终止整个进程组
	smokeTimeout = 250 * time.Millisecond
	s2 := snapshot(t, map[string]string{
		"harness.json": `{"start": "sleep 30 & echo $! > child.pid; wait", "smoke": "test -f never-ready"}`,
	})
	code, _, err = Smoke(s2)
	if err != nil || code == 0 {
		t.Fatalf("smoke 超时应返回非 0：%v %d", err, code)
	}
	assertPIDDead(t, filepath.Join(s2.Root, "child.pid"))
}

func assertPIDDead(t *testing.T, pidFile string) {
	t.Helper()
	b, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("读取子进程 PID 失败：%v", err)
	}
	pid := strings.TrimSpace(string(b))
	if pid == "" {
		t.Fatal("子进程 PID 为空")
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if exec.Command("kill", "-0", pid).Run() != nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("进程组子进程 %s 在 Smoke 退出后仍存活", pid)
}
