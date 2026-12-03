package toolrun

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/lang/cpp"
	"github.com/donkeydluffy/harness/internal/lang/typescript"
	"github.com/donkeydluffy/harness/internal/lock"
)

const auditList = "# 依赖白名单\n\n| 包 | 生态 | License | ADR |\n|---|---|---|---|\n" +
	"| old | npm | MIT | ADR-1 |\n| fresh | npm | MIT | ADR-1 |\n| ghost | npm | MIT | ADR-1 |\n| fmt | vcpkg | MIT | ADR-1 |\n| x | cargo | MIT | ADR-1 |\n"

func TestAuditDeps_IF_047(t *testing.T) {
	now := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	var asked []string
	fetch := func(_ context.Context, u string) ([]byte, bool, error) {
		asked = append(asked, u)
		switch u {
		case typescript.RegistryURL + "/old":
			return []byte(`{"time":{"created":"2020-01-01T00:00:00Z"}}`), true, nil
		case typescript.RegistryURL + "/fresh":
			return []byte(`{"time":{"created":"2026-11-23T00:00:00Z"}}`), true, nil
		case cpp.VcpkgPortsURL + "/fmt/vcpkg.json":
			return []byte(`{}`), true, nil
		}
		return nil, false, nil
	}
	s := snapshot(t, map[string]string{"docs/dependencies.md": auditList})
	s.Lock.Deps = map[string]lock.DepAudit{"npm:removed": {OK: true}}
	got, err := AuditDeps(context.Background(), s, fetch, now)
	if err != nil {
		t.Fatal(err)
	}
	if a := got["npm:old"]; !a.OK || !a.Exists || a.FirstPublished.Year() != 2020 || !a.At.Equal(now) {
		t.Errorf("发布早于冷却期：%+v", a)
	}
	if a := got["npm:fresh"]; a.OK || !strings.Contains(a.Reason, "2026-11-23") || !strings.Contains(a.Reason, "10 天") || !strings.Contains(a.Reason, "冷却期 30 天") {
		t.Errorf("发布于 10 天前：%+v", a)
	}
	if a := got["npm:ghost"]; a.OK || a.Exists || !strings.Contains(a.Reason, "不存在") {
		t.Errorf("不存在的包：%+v", a)
	}
	if a := got["vcpkg:fmt"]; !a.OK || !a.FirstPublished.IsZero() {
		t.Errorf("vcpkg 冷却期不适用：%+v", a)
	}
	if a := got["cargo:x"]; a.OK || !strings.Contains(a.Reason, "不支持的生态") {
		t.Errorf("不支持的生态：%+v", a)
	}
	if _, ok := got["npm:removed"]; ok || len(got) != 5 {
		t.Errorf("不在白名单中的旧结果应删除：%+v", got)
	}
	l, _ := lock.Read(filepath.Join(s.Root, lock.File))
	if len(l.Deps) != 5 || !l.Deps["npm:old"].OK {
		t.Fatalf("结果写入锁文件：%+v", l.Deps)
	}

	// 再次审计：通过的不再查询，未通过的重新查询。
	asked = nil
	s.Lock = l
	if _, err := AuditDeps(context.Background(), s, fetch, now.AddDate(0, 0, 30)); err != nil {
		t.Fatal(err)
	}
	if strings.Join(asked, " ") != typescript.RegistryURL+"/fresh "+typescript.RegistryURL+"/ghost" {
		t.Errorf("只重新查询未通过的包：%v", asked)
	}
	l, _ = lock.Read(filepath.Join(s.Root, lock.File))
	if !l.Deps["npm:fresh"].OK {
		t.Errorf("冷却期过后通过：%+v", l.Deps["npm:fresh"])
	}

	// 网络错误：返回错误，锁文件不变。
	before, _ := os.ReadFile(filepath.Join(s.Root, lock.File))
	s.Lock.Deps = nil
	broken := func(context.Context, string) ([]byte, bool, error) {
		return nil, false, errors.New("dial tcp: no route to host")
	}
	if _, err := AuditDeps(context.Background(), s, broken, now); err == nil || !strings.Contains(err.Error(), "no route to host") || !strings.Contains(err.Error(), "锁文件未改动") {
		t.Fatalf("网络错误：%v", err)
	}
	if after, _ := os.ReadFile(filepath.Join(s.Root, lock.File)); string(after) != string(before) {
		t.Fatal("网络错误时锁文件不应改动")
	}
}
