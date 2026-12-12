// Package preview 生成离线单文件 HTML 图文评审页（MOD-24，ADR-042）。
// 只读项目快照与批准状态，仅向 .harness/preview/ 写出自包含 HTML 文件。
package preview

import (
	"fmt"
	"html/template"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// openURL 供测试替换；默认空实现，T-228 补齐跨平台浏览器打开。
var openURL = func(string) error { return nil }

// Build 加载项目快照与批准状态，按 target/cascade 生成只读离线单文件 HTML 图文评审页并写入 .harness/preview/。
//
// harness:IF-068
func Build(root string, opt Options) (Result, error) {
	s, err := workspace.Load(root, workspace.LoadOptions{})
	if err != nil {
		return Result{}, err
	}
	pending, err := resolvePending(s, opt.Target, opt.Cascade)
	if err != nil {
		return Result{}, err
	}
	data := buildPageData(s, opt, pending)
	htmlBytes, err := renderHTML(data)
	if err != nil {
		return Result{}, err
	}
	rel := filepath.Join(".harness", "preview", slug(opt.Target)+".html")
	abs := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return Result{}, err
	}
	if err := os.WriteFile(abs, htmlBytes, 0o644); err != nil {
		return Result{}, err
	}
	res := Result{Path: abs, Pending: pendingIDs(pending)}
	if opt.Open {
		res.OpenErr = openURL(abs)
	}
	return res, nil
}

func resolvePending(s *workspace.Snapshot, target string, cascade bool) ([]approval.Pending, error) {
	if strings.TrimSpace(target) == "" {
		states := approval.Evaluate(s)
		var out []approval.Pending
		for _, u := range approval.Units(s) {
			if states[u.ID].State != approval.Approved {
				out = append(out, approval.Pending{Unit: u, Before: s.Lock.Units[u.ID].Text})
			}
		}
		return out, nil
	}
	if cascade {
		return approval.CascadePendingIn(s, target)
	}
	return approval.PendingIn(s, target)
}

var slugRe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

func slug(target string) string {
	t := strings.TrimSpace(target)
	if t == "" {
		return "all"
	}
	t = strings.TrimPrefix(path.Clean(t), "./")
	s := strings.Trim(slugRe.ReplaceAllString(t, "-"), "-")
	if s == "" {
		return "all"
	}
	return s
}

func pendingIDs(ps []approval.Pending) []string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Unit.ID)
	}
	return out
}

func defaultTab(target string) string {
	t := strings.TrimSpace(target)
	low := strings.ToLower(t)
	switch {
	case low == "prd" || strings.HasPrefix(t, "FR-") || strings.HasPrefix(t, "NFR-") ||
		strings.HasPrefix(t, "OQ-") || strings.HasPrefix(t, "TERM-") ||
		low == "docs/prd.md" || strings.HasPrefix(low, "docs/prd/"):
		return "prd"
	case low == "docs/tasks.md" || strings.HasPrefix(t, "T-"):
		return "tasks"
	case low == "ui" || low == "design/tokens.json":
		return "ui"
	default:
		return "arch"
	}
}

type pageData struct {
	Title       string
	Target      string
	ActiveTab   string
	ApproveCmd  string
	PendingList []pendingItem
	Arch        archView
}

type pendingItem struct {
	ID    string
	File  string
	Line  int
	Kind  string
	State string
	Cause string
}

func buildPageData(s *workspace.Snapshot, opt Options, pending []approval.Pending) pageData {
	states := approval.Evaluate(s)
	pMap := map[string]approval.Pending{}
	pItems := make([]pendingItem, 0, len(pending))
	for _, p := range pending {
		pMap[p.Unit.ID] = p
		st := states[p.Unit.ID]
		pItems = append(pItems, pendingItem{
			ID:    p.Unit.ID,
			File:  p.Unit.File,
			Line:  p.Unit.Line,
			Kind:  string(p.Unit.Kind),
			State: string(st.State),
			Cause: strings.Join(st.Cause, ", "),
		})
	}
	cmd := "harness approve"
	if opt.Cascade {
		cmd += " --cascade"
	}
	if strings.TrimSpace(opt.Target) != "" {
		cmd += " " + strings.TrimSpace(opt.Target)
	} else if len(pItems) == 1 {
		cmd += " " + pItems[0].ID
	} else {
		cmd += " <产物或单位>"
	}
	return pageData{
		Title:       "harness 批准评审",
		Target:      opt.Target,
		ActiveTab:   defaultTab(opt.Target),
		ApproveCmd:  cmd,
		PendingList: pItems,
		Arch:        buildArchView(s, states, pMap),
	}
}

var baseTmpl = template.Must(template.New("preview").Parse(`<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><title>{{.Title}}</title></head>
<body data-active-tab="{{.ActiveTab}}">
<main>
<h1>{{.Title}}</h1>
<section id="tab-arch">
<div class="c4">{{.Arch.C4.L1}} | {{.Arch.C4.L2}}</div>
<div class="svg-wrap">{{.Arch.GraphSVG}}</div>
{{range .Arch.Interfaces}}<article class="if-card" data-id="{{.ID}}" data-state="{{.State}}"><h3>{{.ID}} {{.Title}}</h3>{{if .Breaking}}<span class="badge-breaking">Breaking</span>{{end}}<pre>{{.Signature}}</pre></article>{{end}}
{{range .Arch.Flows}}<article class="flow-card" data-id="{{.ID}}"><h3>{{.ID}} {{.Title}}</h3><p>{{.StepsText}}</p></article>{{end}}
{{range .Arch.Exts}}<article class="ext-card" data-id="{{.ID}}"><h3>{{.ID}} {{.Title}}</h3><p>{{.Interface}} / {{.Relates}}</p></article>{{end}}
{{range .Arch.ADRs}}<article class="adr-card" data-id="{{.ID}}"><h3>{{.ID}} {{.Title}}</h3></article>{{end}}
</section>
</main>
<footer><code id="approve-cmd">{{.ApproveCmd}}</code></footer>
</body></html>`))

func renderHTML(d pageData) ([]byte, error) {
	var b strings.Builder
	if err := baseTmpl.Execute(&b, d); err != nil {
		return nil, fmt.Errorf("渲染预览页面失败：%w", err)
	}
	return []byte(b.String()), nil
}
