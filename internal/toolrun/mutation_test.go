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
}
