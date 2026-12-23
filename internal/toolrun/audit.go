package toolrun

import (
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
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
	// 事务会创建运行目录，不能因此把缺失的项目当作空项目。
	if _, err := os.Stat(s.Root); err != nil {
		return nil, err
	}
	err := lock.UpdateApproval(s.Root, "audit deps", func(current *lock.Lock) (bool, error) {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		fresh, err := workspace.Load(s.Root, workspace.LoadOptions{Current: current})
		if err != nil {
			return false, err
		}
		if !slices.Equal(s.Project.Dependencies, fresh.Project.Dependencies) || fresh.Config.CooldownDays != s.Config.CooldownDays {
			return false, fmt.Errorf("audit deps 复核冲突：白名单或冷却期已变化，请重新审计")
		}
		if len(current.Legacy) > 0 {
			return false, fmt.Errorf("audit deps 发现旧版文件批准，请先运行 harness lock 迁移后重新审计")
		}
		merged := maps.Clone(current.Deps)
		if merged == nil {
			merged = map[string]lock.DepAudit{}
		}
		// 只移除查询开始时已知的过期条目，保留并发新增的其他键。
		for k, prev := range s.Lock.Deps {
			if _, ok := out[k]; ok {
				continue
			}
			if cur, exists := current.Deps[k]; exists && cur != prev {
				return false, auditConflict(k)
			}
			delete(merged, k)
		}
		for k, next := range out {
			prev, known := s.Lock.Deps[k]
			cur, exists := current.Deps[k]
			if (exists != known || prev != cur) && cur != next {
				return false, auditConflict(k)
			}
			merged[k] = next
		}
		if maps.Equal(current.Deps, merged) {
			return false, nil
		}
		current.Deps = merged
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func auditConflict(key string) error {
	return fmt.Errorf("audit deps 复核冲突：%s 已被其他批次修改，保留现有结果，请重新审计", key)
}
