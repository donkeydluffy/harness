package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
)

func auditDir(t *testing.T, rows string) string {
	t.Helper()
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "docs"), 0o755)
	os.WriteFile(filepath.Join(dir, "harness.json"), []byte(`{"languages": ["cpp"]}`+"\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "docs/dependencies.md"), []byte("# 依赖白名单\n\n| 包 | 生态 | License | ADR |\n|---|---|---|---|\n"+rows), 0o644)
	return dir
}

func TestAuditDeps_IF_049(t *testing.T) {
	dir := auditDir(t, "| fmt | vcpkg | MIT | ADR-1 |\n")
	var asked []string
	fetch := func(_ context.Context, u string) ([]byte, bool, error) {
		asked = append(asked, u)
		return []byte("{}"), true, nil
	}
	res, err := app.AuditDeps(dir, fetch)
	if err != nil || len(res) != 1 || !res["vcpkg:fmt"].OK || len(asked) != 1 {
		t.Fatalf("经 fetch 审计并返回结果：%+v %v %v", res, err, asked)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "harness.lock")); !strings.Contains(string(b), `"vcpkg:fmt"`) {
		t.Fatalf("写入锁文件：%s", b)
	}
	if _, err := app.AuditDeps(filepath.Join(dir, "missing"), fetch); err == nil {
		t.Fatal("项目不存在时应返回错误")
	}
}

func TestAuditCmd_IF_049(t *testing.T) {
	var out, errb bytes.Buffer
	if code := auditCmd(auditDir(t, ""), []string{"deps"}, &out, &errb); code != ExitOK || !strings.Contains(out.String(), "没有包") {
		t.Fatalf("白名单为空：%d %s %s", code, out.String(), errb.String())
	}
	for _, args := range [][]string{{}, {"pkgs"}, {"deps", "x"}} {
		errb.Reset()
		if code := auditCmd(t.TempDir(), args, &out, &errb); code != ExitInternal || !strings.Contains(errb.String(), "harness audit deps") {
			t.Fatalf("%v 应给出用法：%d %s", args, code, errb.String())
		}
	}
}
