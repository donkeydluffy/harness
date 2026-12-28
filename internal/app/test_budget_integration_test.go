package app_test

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestTestBudget_AC_116_2_N1_AC_116_2_E1_AC_116_2_B1(t *testing.T) {
	t.Parallel()
	start := time.Now()
	flags := ciFixtureFlags + " -X github.com/donkeydluffy/harness/internal/version.injected=v0.25.0"
	binA, err := buildInErr(repoRoot, "-buildvcs=false", "-ldflags", flags)
	if err != nil || binA == "" {
		t.Fatalf("首次构建失败：%v", err)
	}
	if binB, err := buildInErr(repoRoot, "-buildvcs=false", "-ldflags", flags); err != nil || binB != binA {
		t.Fatalf("同快照重复构建应复用缓存：got=%q want=%q err=%v", binB, binA, err)
	}
	dirA, dirB := evidenceProject(t), evidenceProject(t)
	if dirA == dirB {
		t.Fatal("夹具克隆必须落在独立工作目录")
	}
	writeFile(t, dirA, "internal/core/core.go", "package core\nfunc Ping() string { return \"tampered\" }\n")
	if strings.Contains(readFile(t, dirB, "internal/core/core.go"), "tampered") {
		t.Fatal("修改副本 A 污染了副本 B")
	}
	wantPass(t, checkJSON(t, dirB, "test.02", "task.08"))
	t.Logf("cached build + 2x isolated evidenceProject elapsed=%s", time.Since(start))

	// AC-116-2/E1：源码或参数编译失败时必须立即报错，不得静默回退陈旧二进制。
	brokenDir := t.TempDir()
	writeFile(t, brokenDir, "go.mod", "module github.com/donkeydluffy/harness\n\ngo 1.22\n")
	writeFile(t, brokenDir, "cmd/harness/main.go", "package main\nfunc main() { broken syntax }\n")
	if got, err := buildInErr(brokenDir, "-buildvcs=false", "-ldflags", flags); err == nil || got != "" {
		t.Fatalf("编译失败不得回退陈旧二进制：got=%q err=%v", got, err)
	}
	if got, err := buildInErr(repoRoot, "-buildvcs=false", "-ldflags", "-invalid-ldflag-for-ac-116-2"); err == nil || got != "" {
		t.Fatalf("无效构建参数不得复用缓存二进制：got=%q err=%v", got, err)
	}

	// AC-116-2/B1：默认工具配置与两种 CI 模板不依赖隐含 GOFLAGS/timeout 覆盖；空 GOFLAGS 单包稳定通过。
	for _, p := range []string{"harness.json", ".github/workflows/harness.yml"} {
		if body := readFile(t, repoRoot, p); strings.Contains(body, "GOFLAGS") || strings.Contains(body, "-timeout") {
			t.Fatalf("%s 不得依赖隐含超时覆盖参数：\n%s", p, body)
		}
	}
	for ci, file := range map[string]string{"github": ".github/workflows/harness.yml", "gitlab": ".gitlab-ci.yml"} {
		dir := t.TempDir()
		initOK(t, dir, "--lang", "go", "--ci", ci, "--ci-version", "0.2.900")
		if body := readFile(t, dir, file); strings.Contains(body, "GOFLAGS") || strings.Contains(body, "-timeout") {
			t.Fatalf("%s CI 模板不得写入隐含超时覆盖：\n%s", ci, body)
		}
	}
	cmd := exec.Command(goBin(t), "test", "-count=1", "./internal/version/...")
	cmd.Dir, cmd.Env = repoRoot, append(os.Environ(), "GOFLAGS=")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("空 GOFLAGS 定向单包测试失败：%v\n%s", err, out)
	}
}
