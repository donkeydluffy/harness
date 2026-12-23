// Package preview 生成离线单文件 HTML 图文评审页（MOD-24，ADR-042）。
// 只读项目快照与批准状态，仅向 .harness/preview/ 写出自包含 HTML 文件。
package preview

import (
	"encoding/json"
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
	s, err := workspace.Load(root, workspace.LoadOptions{WithSources: true, WithTests: true})
	if err != nil {
		return Result{}, err
	}
	pending, err := resolvePending(s, opt.Target, opt.Cascade)
	if err != nil {
		return Result{}, err
	}
	data := buildPageData(root, s, opt, pending)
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
		out, _, err := approval.HydratePending(s, out)
		return out, err
	}
	if cascade {
		out, err := approval.CascadePendingIn(s, target)
		if err != nil {
			return nil, err
		}
		out, _, err = approval.HydratePending(s, out)
		return out, err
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
	case low == "quality" || strings.HasPrefix(t, "NFR-"):
		return "quality"
	case low == "prd" || strings.HasPrefix(t, "FR-") ||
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
	Title         string
	Target        string
	ActiveTab     string
	ApproveCmd    string
	BatchDigest   string
	PendingList   []pendingItem
	Arch          archView
	Tasks         taskView
	PRD           prdView
	Quality       qualityView
	Evolution     evolutionView
	Events        eventsView
	UI            uiView
	DrawerJSON    template.JS
	ArchJSON      template.JS
	PRDJSON       template.JS
	TasksJSON     template.JS
	QualityJSON   template.JS
	EvolutionJSON template.JS
	EventsJSON    template.JS
	TokensCSS     template.CSS
}

type pendingItem struct {
	ID    string
	File  string
	Line  int
	Kind  string
	State string
	Cause string
}

func buildPageData(root string, s *workspace.Snapshot, opt Options, pending []approval.Pending) pageData {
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
	arch := buildArchView(root, s, states, pMap, opt.Target)
	tasks := buildTaskView(s, states, pMap)
	prd := buildPRDView(s, states, pMap)
	qual := buildQualityView(s)
	evo := buildEvolutionView(s)
	evts := buildEventsView(s, states, pMap, breakingChanges(s))
	ui := buildUIView(root)
	details := map[string]any{}
	for _, m := range arch.Modules {
		details[m.ID] = m
	}
	for _, t := range tasks.Items {
		details[t.ID] = t
	}
	for _, r := range prd.Items {
		details[r.ID] = r
	}
	rawJSON, _ := json.Marshal(details)
	archPayload, _ := json.Marshal(struct {
		ProjectName  string     `json:"projectName"`
		InitialLevel string     `json:"initialLevel"`
		InitialFocus string     `json:"initialFocus"`
		C4           c4Info     `json:"c4"`
		Layers       []c4Layer  `json:"layers"`
		Modules      []modNode  `json:"modules"`
		Interfaces   []ifCard   `json:"interfaces"`
		Flows        []flowCard `json:"flows"`
		Exts         []extCard  `json:"exts"`
		ADRs         []adrCard  `json:"adrs"`
	}{
		ProjectName:  arch.ProjectName,
		InitialLevel: arch.InitialLevel,
		InitialFocus: arch.InitialFocus,
		C4:           arch.C4,
		Layers:       arch.Layers,
		Modules:      arch.Modules,
		Interfaces:   arch.Interfaces,
		Flows:        arch.Flows,
		Exts:         arch.Exts,
		ADRs:         arch.ADRs,
	})
	prdPayload, _ := json.Marshal(prd.Items)
	tasksPayload, _ := json.Marshal(tasks.Items)
	qualPayload, _ := json.Marshal(qual)
	evoPayload, _ := json.Marshal(evo)
	evtPayload, _ := json.Marshal(evts)
	return pageData{
		Title:         "harness preview",
		Target:        opt.Target,
		ActiveTab:     defaultTab(opt.Target),
		ApproveCmd:    cmd,
		BatchDigest:   approval.BatchDigest(s, pending),
		PendingList:   pItems,
		Arch:          arch,
		Tasks:         tasks,
		PRD:           prd,
		Quality:       qual,
		Evolution:     evo,
		Events:        evts,
		UI:            ui,
		DrawerJSON:    template.JS(rawJSON),
		ArchJSON:      template.JS(archPayload),
		PRDJSON:       template.JS(prdPayload),
		TasksJSON:     template.JS(tasksPayload),
		QualityJSON:   template.JS(qualPayload),
		EvolutionJSON: template.JS(evoPayload),
		EventsJSON:    template.JS(evtPayload),
	}
}
