package app_test

import (
	"strings"
	"testing"
)

const marker = "# 由 harness codeowners 根据架构声明中模块的 Owner 生成，请勿手改"

// 示例项目中 MOD-01 api 依赖 MOD-02 store，IF-002 在 store 中：store 的 Owner 为 @a，api 的 Owner 为 @b。
func ownedRepo(t *testing.T) string {
	dir := anchorRepo(t, nil)
	editFile(t, dir, "docs/architecture/overview.md", "- Paths: internal/store/**\n", "- Paths: internal/store/**\n- Owner: @a\n")
	editFile(t, dir, "docs/architecture/overview.md", "- Paths: internal/api/**\n", "- Paths: internal/api/**\n- Owner: @b\n")
	return dir
}

func TestCodeowners_AC_009_6_N1(t *testing.T) {
	dir := ownedRepo(t)
	if r := runHarness(t, dir, "codeowners"); r.Code != 0 {
		t.Fatalf("退出码 %d：%s%s", r.Code, r.Stdout, r.Stderr)
	}
	got := readFile(t, dir, ".github/CODEOWNERS")
	for _, want := range []string{marker + "\n", "/internal/api/** @b\n", "/internal/store/** @a\n", "/internal/store/store.go @a @b\n", "/internal/api/api.go @b\n"} {
		if !strings.Contains(got, want) {
			t.Fatalf("缺少 %q：\n%s", want, got)
		}
	}
	if !strings.HasPrefix(got, marker) || strings.Index(got, "/internal/store/** @a") > strings.Index(got, "/internal/store/store.go") {
		t.Fatalf("标记行在首行，接口文件排在模块路径之后：\n%s", got)
	}
}

func TestCodeowners_AC_009_6_E1(t *testing.T) {
	dir := ownedRepo(t)
	writeFile(t, dir, ".github/CODEOWNERS", "* @someone\n")
	r := runHarness(t, dir, "codeowners")
	if r.Code == 0 || !strings.Contains(r.Stderr, "不是 harness 生成的") {
		t.Fatalf("应失败：%d %s", r.Code, r.Stderr)
	}
	if readFile(t, dir, ".github/CODEOWNERS") != "* @someone\n" {
		t.Fatal("不应覆盖")
	}
}

func TestCodeowners_AC_009_6_B1(t *testing.T) {
	dir := anchorRepo(t, nil)
	r := runHarness(t, dir, "codeowners")
	if r.Code != 0 || !strings.Contains(r.Stdout, "没有模块声明 Owner") {
		t.Fatalf("应成功并提示：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	if got := readFile(t, dir, ".github/CODEOWNERS"); got != marker+"\n" {
		t.Fatalf("只应有生成标记行：%q", got)
	}
}

func TestCodeowners_AC_009_6_B2(t *testing.T) {
	dir := ownedRepo(t)
	runHarness(t, dir, "codeowners")
	first := readFile(t, dir, ".github/CODEOWNERS")
	if r := runHarness(t, dir, "codeowners"); r.Code != 0 {
		t.Fatalf("第二次失败：%s", r.Stderr)
	}
	if readFile(t, dir, ".github/CODEOWNERS") != first {
		t.Fatal("两次生成不一致")
	}
}
