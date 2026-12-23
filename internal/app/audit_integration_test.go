package app_test

import (
	"context"
	"errors"
	"github.com/donkeydluffy/harness/internal/lock"
	"os"
	"path/filepath"
	"reflect"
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

func TestAuditMerge_AC_098_1_N1(t *testing.T) {
	dir := dependencyRepo(t, dependencyDoc("Done", "Todo", "T-001"))
	writeFile(t, dir, "docs/dependencies.md", allowlist("old|npm|MIT|ADR-003"))
	editFile(t, dir, "docs/tasks.md", "T-002 某任务", "T-002 变更任务")
	var approved lock.UnitApproval
	fetch := func(ctx context.Context, u string) ([]byte, bool, error) {
		mustApprove(t, dir, "T-002")
		v, e := lock.ReadApprovalView(dir, true)
		if e != nil {
			t.Fatal(e)
		}
		approved = v.Current.Units["T-002"]
		return registry(ctx, u)
	}
	if _, err := app.AuditDeps(dir, fetch); err != nil {
		t.Fatal(err)
	}
	v, e := lock.ReadApprovalView(dir, true)
	if e != nil || approved.By == "" || approved.At.IsZero() || !strings.Contains(approved.Text, "变更任务") || !reflect.DeepEqual(v.Current.Units["T-002"], approved) || !v.Current.Deps["npm:old"].OK {
		t.Fatal("lost approval or audit result", e)
	}
}

func TestAuditConflict_IF_049(t *testing.T) {
	for _, what := range []string{"key", "list", "cooldown"} {
		dir := auditRepo(t, "old|npm|MIT|ADR-003")
		fetch := func(ctx context.Context, u string) ([]byte, bool, error) {
			switch what {
			case "key":
				if e := lock.UpdateApproval(dir, "other", func(l *lock.Lock) (bool, error) {
					l.Deps = map[string]lock.DepAudit{"npm:old": {Reason: "other"}}
					return true, nil
				}); e != nil {
					t.Fatal(e)
				}
			case "list":
				writeFile(t, dir, "docs/dependencies.md", allowlist("fresh|npm|MIT|ADR-003"))
			case "cooldown":
				writeFile(t, dir, "harness.json", `{"languages":["typescript"],"cooldownDays":7}`)
			}
			return registry(ctx, u)
		}
		if _, err := app.AuditDeps(dir, fetch); err == nil || !strings.Contains(err.Error(), "重新审计") {
			t.Errorf("%s: %v", what, err)
		}
		v, e := lock.ReadApprovalView(dir, true)
		if e != nil || v.Current.Deps["npm:old"].OK || what == "key" && v.Current.Deps["npm:old"].Reason != "other" {
			t.Fatal(what, e)
		}
	}
}
