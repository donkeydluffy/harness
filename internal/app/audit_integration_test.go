package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/lang/cpp"
	"github.com/donkeydluffy/harness/internal/lang/typescript"
)

// registry 模拟包仓库：npm 包 old 发布于 2020 年，fresh 发布于 10 天前；vcpkg 端口 fmt 存在。
func registry(_ context.Context, u string) ([]byte, bool, error) {
	fresh := time.Now().UTC().AddDate(0, 0, -10).Format(time.RFC3339)
	switch u {
	case typescript.RegistryURL + "/old":
		return []byte(`{"time":{"created":"2020-01-01T00:00:00Z"}}`), true, nil
	case typescript.RegistryURL + "/fresh":
		return []byte(`{"time":{"created":"` + fresh + `"}}`), true, nil
	case cpp.VcpkgPortsURL + "/fmt/vcpkg.json":
		return []byte(`{}`), true, nil
	}
	return nil, false, nil
}

func auditRepo(t *testing.T, rows ...string) string {
	t.Helper()
	return writeTree(t, map[string]string{
		"harness.json":         `{"languages": ["typescript"]}` + "\n",
		"docs/dependencies.md": allowlist(rows...),
	})
}

// ---- AC-026-3 依赖审计 ----

func TestAudit_AC_026_3_E1(t *testing.T) {
	dir := auditRepo(t, "old|npm|MIT|ADR-003", "ghost|npm|MIT|ADR-003")
	res, err := app.AuditDeps(dir, registry)
	if err != nil {
		t.Fatal(err)
	}
	if a := res["npm:ghost"]; a.OK || a.Exists || !strings.Contains(a.Reason, "不存在") {
		t.Fatalf("不存在的包应未通过：%+v", a)
	}
	if !res["npm:old"].OK {
		t.Fatalf("对照：存在且发布已久的包通过：%+v", res["npm:old"])
	}
	b, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))
	if !strings.Contains(string(b), `"npm:ghost"`) || !strings.Contains(string(b), "包仓库中不存在该包") {
		t.Fatalf("结果写入锁文件：%s", b)
	}
}

func TestAudit_AC_026_3_E2(t *testing.T) {
	dir := auditRepo(t, "fresh|npm|MIT|ADR-003")
	res, err := app.AuditDeps(dir, registry)
	if err != nil {
		t.Fatal(err)
	}
	day := time.Now().UTC().AddDate(0, 0, -10).Format("2006-01-02")
	if a := res["npm:fresh"]; a.OK || !strings.Contains(a.Reason, "首次发布于 "+day) || !strings.Contains(a.Reason, "冷却期 30 天") {
		t.Fatalf("应给出发布日期与冷却期：%+v", a)
	}
	writeFile(t, dir, "harness.json", `{"languages": ["typescript"], "cooldownDays": 7}`+"\n")
	if res, _ := app.AuditDeps(dir, registry); !res["npm:fresh"].OK {
		t.Fatalf("cooldownDays 改为 7 后通过：%+v", res["npm:fresh"])
	}
}

func TestAudit_AC_026_3_E4(t *testing.T) {
	dir := auditRepo(t, "old|npm|MIT|ADR-003")
	if _, err := app.AuditDeps(dir, registry); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))
	writeFile(t, dir, "docs/dependencies.md", allowlist("old|npm|MIT|ADR-003", "fresh|npm|MIT|ADR-003"))
	offline := func(context.Context, string) ([]byte, bool, error) {
		return nil, false, errors.New("dial tcp: lookup registry.npmjs.org: no such host")
	}
	_, err := app.AuditDeps(dir, offline)
	if err == nil || !strings.Contains(err.Error(), "no such host") || !strings.Contains(err.Error(), "npm:fresh") {
		t.Fatalf("网络不可用时应失败并给出原因：%v", err)
	}
	if after, _ := os.ReadFile(filepath.Join(dir, "harness.lock")); string(after) != string(before) {
		t.Fatalf("锁文件中已有的结果应不变：\n%s\n%s", before, after)
	}
}

func TestAudit_AC_026_3_B1(t *testing.T) {
	dir := auditRepo(t, "fmt|vcpkg|MIT|ADR-003")
	res, err := app.AuditDeps(dir, registry)
	if err != nil {
		t.Fatal(err)
	}
	if a := res["fmt"]; a.OK {
		t.Fatal("键应为 <生态>:<包>")
	}
	if a := res["vcpkg:fmt"]; !a.OK || !a.Exists || !a.FirstPublished.IsZero() {
		t.Fatalf("vcpkg 包存在，冷却期不适用：%+v", a)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))
	if strings.Contains(string(b), "firstPublished") {
		t.Fatalf("没有发布时间时不写 firstPublished：%s", b)
	}
}
