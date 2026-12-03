package toolrun

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// AuditDeps 对依赖白名单中的每个包经 IF-046 的 Lookup 查询包仓库，按冷却期（项目配置 cooldownDays，默认 30）判定，
// 结果写入锁文件的 Deps 并返回（AC-026-3）。任一查询出现网络错误时返回错误，锁文件不变（AC-026-3/E4）。
// 已审计通过的包不再查询；未通过的重新查询（冷却期可能已过）；不在白名单中的旧结果删除。
//
// harness:IF-047
func AuditDeps(ctx context.Context, s *workspace.Snapshot, fetch lang.Fetch, now time.Time) (map[string]lock.DepAudit, error) {
	now = now.UTC()
	cooldown := time.Duration(s.Config.CooldownDays) * 24 * time.Hour
	out := map[string]lock.DepAudit{}
	for _, d := range s.Project.Dependencies {
		key := d.Ecosystem + ":" + d.Package
		if _, done := out[key]; done {
			continue
		}
		if prev, ok := s.Lock.Deps[key]; ok && prev.OK {
			out[key] = prev
			continue
		}
		m, ok := lang.ManifesterForEcosystem(d.Ecosystem)
		if !ok {
			out[key] = lock.DepAudit{Reason: fmt.Sprintf("不支持的生态 %q，生态取 go、npm、pypi、maven、vcpkg、conan", d.Ecosystem), At: now}
			continue
		}
		info, err := m.Lookup(ctx, fetch, d.Ecosystem, d.Package)
		if err != nil {
			return nil, fmt.Errorf("查询 %s 失败，锁文件未改动：%w", key, err)
		}
		a := lock.DepAudit{Exists: info.Exists, FirstPublished: info.FirstPublished.UTC(), At: now}
		switch {
		case !info.Exists:
			a.Reason = "包仓库中不存在该包"
		case !info.FirstPublished.IsZero() && now.Sub(info.FirstPublished) < cooldown:
			a.Reason = fmt.Sprintf("首次发布于 %s，距今 %d 天，不足冷却期 %d 天",
				info.FirstPublished.UTC().Format("2006-01-02"), int(now.Sub(info.FirstPublished).Hours()/24), s.Config.CooldownDays)
		default:
			a.OK = true // 没有发布时间（vcpkg、conan）时冷却期不适用（AC-026-3/B1）
		}
		out[key] = a
	}
	l := s.Lock
	l.Deps = out
	return out, l.Write(filepath.Join(s.Root, lock.File))
}
