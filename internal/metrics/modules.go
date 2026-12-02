package metrics

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// ModuleHealth 是一个模块的健康报告（AC-032-1）。只列事实，不打分。
type ModuleHealth struct {
	Module           string   `json:"module"`
	Coverage         *float64 `json:"coverage"` // 行覆盖率；没有 unit 报告时为 nil
	Threshold        float64  `json:"threshold"`
	DepViolations    int      `json:"depViolations"`    // deps.* 的违规
	IneffectiveTests int      `json:"ineffectiveTests"` // test.04、test.05 的违规
	OpenDebts        int      `json:"openDebts"`
	FailingCases     int      `json:"failingCases"` // 模块覆盖的需求下没有通过的集成测试的验收用例
	Blocks           int      `json:"blocks"`       // 近 30 天事件日志中文件属于该模块的拦截
}

var (
	modRe  = regexp.MustCompile(`\bMOD-\d+\b`)
	caseRe = regexp.MustCompile(`\bAC-N?\d+-\d+/[NBE]\d+\b`)
)

// Modules 按模块编号返回健康报告（AC-032-1）。经 IF-009 加载快照、经 IF-012 运行 deps.*、test.02、test.04、test.05；
// 内置规则须由调用方先注册到 engine。
func Modules(root string, now time.Time) ([]ModuleHealth, error) {
	s, err := workspace.Load(root, workspace.LoadOptions{WithSources: true, WithTests: true})
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range s.Project.ByKind["MOD"] {
		if e.Fields["Status"] != "Removed" && strings.HasPrefix(e.File, "docs/architecture/") {
			ids = append(ids, e.ID)
		}
	}
	sort.Strings(ids)
	out := make([]ModuleHealth, len(ids))
	idx := map[string]*ModuleHealth{}
	for i, id := range ids {
		m := s.Project.ByID[id]
		h := &out[i]
		h.Module = m.ID
		h.Threshold, _ = strconv.ParseFloat(strings.TrimSpace(m.Fields["Coverage"]), 64)
		if s.Unit != nil {
			if c, ok := s.Unit.Modules[m.ID]; ok {
				h.Coverage = &c
			}
		}
		idx[m.ID] = h
	}
	owner := func(file, msg string) *ModuleHealth {
		for _, id := range ids {
			if m := s.Project.ByID[id]; workspace.MatchAny(m.List("Paths"), file) {
				return idx[m.ID]
			}
		}
		if id := modRe.FindString(msg); id != "" {
			return idx[id]
		}
		return nil
	}
	rep := engine.Run(s, engine.Selector{Prefixes: []string{"deps"}, IDs: []string{"test.02", "test.04", "test.05"}})
	failing := map[string]bool{}
	missing := false
	for _, v := range rep.Violations {
		switch {
		case strings.HasPrefix(v.Rule, "deps."):
			if h := owner(v.File, v.Msg); h != nil {
				h.DepViolations++
			}
		case v.Rule == "test.04" || v.Rule == "test.05":
			if h := owner(v.File, v.Msg); h != nil {
				h.IneffectiveTests++
			}
		case v.Rule == "test.02":
			if c := caseRe.FindString(v.Msg); c != "" {
				failing[c] = true
			} else if strings.HasPrefix(v.Msg, "输入缺失") {
				missing = true // 没有测试报告：模块覆盖的需求下的用例都没有通过的集成测试
			}
		}
	}
	for _, id := range ids {
		covers := map[string]bool{}
		for _, r := range s.Project.ByID[id].List("Covers") {
			covers[r] = true
		}
		for cid, c := range s.Project.Cases {
			if covers[c.Req] && (failing[cid] || missing && active(s, c.Req, c.Text)) {
				idx[id].FailingCases++
			}
		}
	}
	for _, d := range s.Project.ByKind["DEBT"] {
		if d.Fields["Status"] == "Open" && idx[d.Fields["Module"]] != nil {
			idx[d.Fields["Module"]].OpenDebts++
		}
	}
	events, err := Read(root, now.Add(-30*24*time.Hour))
	if err != nil {
		return nil, err
	}
	for _, e := range events {
		if !e.Blocked {
			continue
		}
		hit := map[*ModuleHealth]bool{}
		for _, f := range e.Files {
			if h := owner(f, ""); h != nil && !hit[h] {
				hit[h] = true
				h.Blocks++
			}
		}
	}
	return out, nil
}

// active 判断用例是否仍有效：所属需求 Active、用例未删除。
func active(s *workspace.Snapshot, req, text string) bool {
	r := s.Project.ByID[req]
	return r != nil && r.Fields["Status"] == "Active" && !workspace.CaseRemoved(text)
}
