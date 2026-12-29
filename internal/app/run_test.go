package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/testreport"
)

func TestRun_IF_038(t *testing.T) {
	dir := t.TempDir()
	if _, err := Run(dir, "fuzz", ""); err == nil {
		t.Error("不支持的检查应返回错误")
	}
	if _, err := Run(dir, "smoke", "go"); err == nil {
		t.Error("smoke 不支持 --lang，应返回错误")
	}
	os.WriteFile(filepath.Join(dir, "harness.json"), []byte(`{"languages":["go","rust"],"smoke": "echo boom; exit 4"}`), 0o644)
	if _, err := Run(dir, "lint", "python"); err == nil {
		t.Error("未在 languages 中声明的语言应返回错误")
	}
	rep, err := Run(dir, "smoke", "")
	if err != nil || len(rep.Violations) != 1 || rep.Violations[0].Rule != "smoke" || !strings.Contains(rep.Violations[0].Msg, "boom") {
		t.Fatalf("冒烟测试失败时应报告：%v %+v", err, rep)
	}
	if rep, err := Run(dir, "unit", ""); err != nil || len(rep.Violations) != 0 {
		t.Fatalf("unit：%v %+v", err, rep)
	}
	// --lang 只运行该语言并写分语言报告，且规则只检查该语言
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module demo\n\ngo 1.21\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "a.go"), []byte("package demo\n\nfunc A() {}\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "lib.rs"), []byte("pub fn b() {}\n"), 0o644)
	rep, err = Run(dir, "lint", "go")
	if err != nil || len(rep.Violations) != 0 {
		t.Fatalf("lint --lang go：%v %+v", err, rep)
	}
	if r, _ := testreport.ReadLint(testreport.LintPath(dir, "go")); r == nil {
		t.Fatal("应生成 lint-go.json")
	}
	if r, _ := testreport.ReadLint(testreport.LintPath(dir, "rust")); r != nil {
		t.Fatal("不应生成 lint-rust.json")
	}
	// RunPlatform 参数前置校验（AC-120-2/B1）
	if _, err := RunPlatform(dir, "collect", "", "windows"); err == nil || !strings.Contains(err.Error(), "collect") {
		t.Fatalf("collect 不支持 --platform：%v", err)
	}
	if _, err := RunPlatform(dir, "lint", "go", "windows"); err == nil || !strings.Contains(err.Error(), "--platform") {
		t.Fatalf("lint 不支持 --platform：%v", err)
	}
	if _, err := RunPlatform(dir, "integration", "", "windows"); err == nil || !strings.Contains(err.Error(), "--lang") {
		t.Fatalf("缺少 --lang 应报错：%v", err)
	}
	if _, err := RunPlatform(dir, "integration", "go", "Bad_OS"); err == nil || !strings.Contains(err.Error(), "无效") {
		t.Fatalf("非法平台名应报错：%v", err)
	}
	if _, err := RunPlatform(dir, "integration", "go", "windows"); err == nil || !strings.Contains(err.Error(), "platformTests") {
		t.Fatalf("未配置 platformTests 应报错：%v", err)
	}
}
