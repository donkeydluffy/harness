package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// networkPackages 是发起网络请求所需的标准库包。
var networkPackages = map[string]bool{
	"net": true, "net/http": true, "net/rpc": true, "net/smtp": true, "crypto/tls": true,
	"net/http/httptrace": true, "net/http/httputil": true,
}

const (
	auditPkg   = "github.com/donkeydluffy/harness/internal/audit"
	previewPkg = "github.com/donkeydluffy/harness/internal/preview"
)

// mayUseNetPkg 是可以（传递地）依赖 audit 或 preview 回环审批服务的包：
// audit/preview 自身、导入它们的 cli、以及入口（MOD-20/MOD-24，ADR-025、ADR-050）。
var mayUseNetPkg = map[string]bool{
	auditPkg: true, previewPkg: true,
	"github.com/donkeydluffy/harness/internal/cli": true,
	"github.com/donkeydluffy/harness/cmd/harness":  true,
}

// networkDeps 返回包（不含测试）依赖的网络包，按 go list 输出顺序；依赖 audit 或 preview 时另返回 true。
func networkDeps(t *testing.T, pkg string) ([]string, bool) {
	t.Helper()
	cmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", pkg)
	cmd.Dir = "../.."
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list %s：%v", pkg, err)
	}
	var bad []string
	usesAllowed := false
	for _, p := range strings.Fields(string(out)) {
		if networkPackages[p] {
			bad = append(bad, p)
		}
		usesAllowed = usesAllowed || p == auditPkg || p == previewPkg
	}
	return bad, usesAllowed
}

// ---- AC-N001-1 不发起网络请求 ----

func TestCheck_AC_N001_1_E1(t *testing.T) {
	cmd := exec.Command("go", "list", "./...")
	cmd.Dir = "../.."
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	// 只有 audit（FR-026）与隔离的本机 127.0.0.1 回环审批包 preview（FR-083，ADR-050）允许引入网络包；
	// 只有 cli 与入口可间接依赖它们。
	for _, pkg := range strings.Fields(string(out)) {
		bad, usesAllowed := networkDeps(t, pkg)
		switch {
		case usesAllowed && !mayUseNetPkg[pkg]:
			t.Errorf("%s 依赖了 audit/preview；只有 cli 可以导入它们", pkg)
		case !usesAllowed && len(bad) > 0:
			t.Errorf("%s 引入了网络包：%v", pkg, bad)
		}
	}
	// 静态断言 internal/preview 生产代码严禁任何外发客户端调用，仅限本机 127.0.0.1 回环监听（NFR-001，ADR-050）。
	assertPreviewLoopbackOnly(t, filepath.Join("..", "..", "internal", "preview"))
	// 对照：audit 确实引入网络包；引入 net/http 的其他包被识别出来。
	if bad, _ := networkDeps(t, auditPkg); len(bad) == 0 {
		t.Fatal("audit 应引入 net/http")
	}
	if bad, uses := networkDeps(t, "./internal/app/testdata/determinism/netpkg"); len(bad) == 0 || uses {
		t.Fatal("没有识别出引入 net/http 的包")
	}
}

func assertPreviewLoopbackOnly(t *testing.T, dir string) {
	t.Helper()
	forbidden := []string{"http.Get(", "http.Post(", "http.PostForm(", "http.Head(", "http.DefaultClient", "http.Client{", "http.NewRequest", "net.Dial(", "net.DialTimeout(", "net.Dialer{"}
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("读取 preview 目录失败：%v", err)
	}
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		src := string(b)
		for _, tok := range forbidden {
			if strings.Contains(src, tok) {
				t.Errorf("internal/preview/%s 禁止包含外发网络调用 %q（NFR-001）", e.Name(), tok)
			}
		}
		if strings.Contains(src, "net.Listen(") && !strings.Contains(src, `"127.0.0.1:`) {
			t.Errorf("internal/preview/%s 的 net.Listen 必须仅绑定 127.0.0.1 回环地址（NFR-001）", e.Name())
		}
	}
}

func TestCheck_AC_N001_1_N1(t *testing.T) {
	files := traced(t, prd(t, "- AC-001-1: 生成骨架。", "- AC-001-1: 快速生成骨架。"))
	files["docs/tasks.md"] = activeTasks
	dir := writeTree(t, files)
	offline := []string{"HTTP_PROXY=http://127.0.0.1:9", "HTTPS_PROXY=http://127.0.0.1:9", "ALL_PROXY=http://127.0.0.1:9", "NO_PROXY="}
	run := func(env []string, args ...string) string {
		cmd := exec.Command(harnessBin, args...)
		cmd.Dir, cmd.Env = dir, append(os.Environ(), env...)
		out, _ := cmd.CombinedOutput()
		return string(out)
	}
	for _, args := range [][]string{{"check", "--json"}, {"check"}, {"trace", "--format", "json"}} {
		online, off := run(nil, args...), run(offline, args...)
		if online != off || online != run(nil, args...) {
			t.Errorf("harness %s 的结果不一致：\n%s\n----\n%s", strings.Join(args, " "), online, off)
		}
	}
	if !strings.Contains(run(nil, "check"), "prd.") {
		t.Fatal("夹具应含违规，用来比较非空输出")
	}
	// harness lock 两次生成的锁文件逐字节一致。
	edit(t, dir, "- AC-001-1: 快速生成骨架。", "- AC-001-1: 生成骨架。")
	write(t, dir, "docs/tasks.md", taskDoc(task("T-001", "Todo", "FR-001, FR-002", "MOD-01", "internal/api/**", "", "")))
	locks := make([]string, 2)
	for i, env := range [][]string{nil, offline} {
		if out := run(env, "lock"); !strings.Contains(out, "已更新") {
			t.Fatalf("lock：%s", out)
		}
		b, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))
		locks[i] = string(b)
	}
	if locks[0] != locks[1] {
		t.Fatal("两次生成的锁文件不一致")
	}
}
