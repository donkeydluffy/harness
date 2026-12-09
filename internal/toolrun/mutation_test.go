package toolrun

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// mutationRepo 建一个已提交 a.go、a_test.go、b.py 的仓库，再在工作区修改 a.go、a_test.go 与 b.py。
func mutationRepo(t *testing.T, config string) *workspace.Snapshot {
	t.Helper()
	dir := t.TempDir()
	write := func(rel, c string) {
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	write("harness.json", config)
	write("go.mod", "module demo\n")
	write("a.go", "package demo\n\nfunc A() int { return 1 }\n")
	write("a_test.go", "package demo\n")
	write("b.py", "x = 1\n")
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "init")
	write("a.go", "package demo\n\nfunc A() int { return 2 }\n")
	write("a_test.go", "package demo\n\n// 改动\n")
	write("b.py", "x = 2\n")
	s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestMutation_IF_043(t *testing.T) {
	s := mutationRepo(t, `{"languages": ["go", "python"], "baseline": "HEAD",
		"tools": {"go": {"mutation": "echo mutate {files}"}, "python": {"mutation": "no-such-mutator-x {files}"}}}`)
	rep, err := Mutation(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Results) != 1 {
		t.Fatalf("只有 go 运行了工具：%+v", rep.Results)
	}
	r := rep.Results[0]
	if r.Language != "go" || !reflect.DeepEqual(r.Files, []string{"a.go"}) || r.Exit != 0 ||
		!reflect.DeepEqual(r.Output, []string{"mutate a.go"}) {
		t.Errorf("只传入改动的非测试源文件：%+v", r)
	}
	if len(rep.Skipped) != 1 || !strings.HasPrefix(rep.Skipped[0], "python: 未安装 no-such-mutator-x") {
		t.Errorf("未安装的工具记为跳过：%v", rep.Skipped)
	}
	saved, err := testreport.ReadMutation(filepath.Join(s.Root, testreport.MutationFile))
	if err != nil || !reflect.DeepEqual(saved.Results, rep.Results) {
		t.Errorf("报告写入 %s：%v %+v", testreport.MutationFile, err, saved)
	}

	bad := mutationRepo(t, `{"languages": ["go"], "baseline": "no-such-branch"}`)
	var be *BaselineError
	if _, err := Mutation(bad); !errors.As(err, &be) || be.Baseline != "no-such-branch" {
		t.Errorf("基线不存在时返回 BaselineError：%v", err)
	}
	if _, err := Mutation(snapshot(t, map[string]string{"a.go": "package a\n"})); err != errNotRepo {
		t.Errorf("不是 git 仓库：%v", err)
	}

	// 空仓库（无提交）：按没有改动处理（ADR-032）
	emptyDir := t.TempDir()
	cmd := exec.Command("git", "init", "-q", "-b", "main")
	cmd.Dir = emptyDir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	os.WriteFile(filepath.Join(emptyDir, "harness.json"), []byte(`{"languages":["go"],"baseline":"origin/main"}`), 0o644)
	emptySnap, err := workspace.Load(emptyDir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	if rep, err := Mutation(emptySnap); err != nil || len(rep.Results) != 0 || rep.Base != "" {
		t.Fatalf("空仓库 mutation 应返回空结果：%v %+v", err, rep)
	}

	// cwd 子目录：{files} 传相对 cwd 的路径，在 cwd 下运行
	cwdDir := t.TempDir()
	os.MkdirAll(filepath.Join(cwdDir, "sub"), 0o755)
	os.WriteFile(filepath.Join(cwdDir, "harness.json"), []byte(`{"languages":["go"],"baseline":"HEAD","tools":{"go":{"cwd":"sub","mutation":"pwd -P && echo {files}"}}}`), 0o644)
	os.WriteFile(filepath.Join(cwdDir, "sub/a.go"), []byte("package sub\nfunc A() int { return 1 }\n"), 0o644)
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"commit", "-q", "-m", "init"}} {
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		c.Dir = cwdDir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	os.WriteFile(filepath.Join(cwdDir, "sub/a.go"), []byte("package sub\nfunc A() int { return 2 }\n"), 0o644)
	cwdSnap, err := workspace.Load(cwdDir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	cwdRep, err := Mutation(cwdSnap)
	if err != nil || len(cwdRep.Results) != 1 || !reflect.DeepEqual(cwdRep.Results[0].Files, []string{"sub/a.go"}) ||
		len(cwdRep.Results[0].Output) < 2 || cwdRep.Results[0].Output[len(cwdRep.Results[0].Output)-1] != "a.go" {
		t.Fatalf("cwd mutation: %v %+v", err, cwdRep)
	}
}
