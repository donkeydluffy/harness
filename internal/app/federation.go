package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

const (
	DefaultContractsFile = "harness-contracts.json"
	WorkspaceWorkFile    = "harness.work.json"
)

type ContractInterface struct {
	ID        string `json:"id"`
	Module    string `json:"module"`
	Signature string `json:"signature"`
	Owner     string `json:"owner,omitempty"`
}

type ContractEvent struct {
	ID          string   `json:"id"`
	Publisher   []string `json:"publisher"`
	Subscribers []string `json:"subscribers"`
	Signature   string   `json:"signature"`
}

type ContractBundle struct {
	Version    int                 `json:"version"`
	Repo       string              `json:"repo"`
	Commit     string              `json:"commit"`
	Interfaces []ContractInterface `json:"interfaces"`
	Events     []ContractEvent     `json:"events"`
}

type ContractDiff struct {
	Alias    string `json:"alias"`
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Breaking bool   `json:"breaking"`
	Before   string `json:"before,omitempty"`
	After    string `json:"after,omitempty"`
}

type ContractSyncResult struct {
	Aliases  []string       `json:"aliases"`
	Breaking []ContractDiff `json:"breaking,omitempty"`
}

type WorkspaceIssue struct {
	Consumer string `json:"consumer"`
	Provider string `json:"provider"`
	ID       string `json:"id"`
	Message  string `json:"message"`
}

type WorkspaceCheckReport struct {
	Repos  []string         `json:"repos"`
	Issues []WorkspaceIssue `json:"issues,omitempty"`
}

type workRepo struct{ Name, Path, Role string }
type workManifest struct {
	Repos []workRepo `json:"repos"`
}

// ExportContracts 确定性导出当前仓库全部 Active 接口与领域事件快照至 outFile（空时默认 harness-contracts.json，IF-084）。
//
// harness:IF-084
func ExportContracts(root, outFile string) (ContractBundle, error) {
	bundle, err := buildContractBundle(root)
	if err != nil {
		return ContractBundle{}, err
	}
	if strings.TrimSpace(outFile) == "" {
		outFile = DefaultContractsFile
	}
	dst := resolveRel(root, outFile)
	raw, err := marshalDeterministicJSON(bundle)
	if err != nil {
		return ContractBundle{}, err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return ContractBundle{}, fmt.Errorf("创建输出目录失败：%w", err)
	}
	if err := os.WriteFile(dst, raw, 0o644); err != nil {
		return ContractBundle{}, fmt.Errorf("写入契约包 %s 失败：%w", dst, err)
	}
	return bundle, nil
}

func buildContractBundle(root string) (ContractBundle, error) {
	s, err := workspace.Load(root, workspace.LoadOptions{WithSources: true})
	if err != nil {
		return ContractBundle{}, err
	}
	absRoot, _ := filepath.Abs(root)
	if absRoot == "" {
		absRoot = root
	}
	ifSigs, _ := s.Interfaces()
	if len(ifSigs) == 0 {
		ifSigs = s.ExtractInterfaces()
	}
	evtSigs, _ := s.Events()
	if len(evtSigs) == 0 {
		evtSigs = s.ExtractEvents()
	}
	ifaces, events := []ContractInterface{}, []ContractEvent{}
	for _, e := range s.Project.ByKind["IF"] {
		if e.Fields["Status"] == "Removed" {
			continue
		}
		modID, owner, sig := e.Fields["Module"], "", strings.TrimSpace(ifSigs[e.ID])
		if mod := s.Project.ByID[modID]; mod != nil {
			owner = strings.TrimSpace(mod.Fields["Owner"])
		}
		if sig == "" {
			sig = extractDesignSig(e.Raw, e.ID)
		}
		ifaces = append(ifaces, ContractInterface{ID: e.ID, Module: modID, Signature: sig, Owner: owner})
	}
	sort.Slice(ifaces, func(i, j int) bool { return ifaces[i].ID < ifaces[j].ID })
	for _, e := range s.Project.ByKind["EVT"] {
		if e.Fields["Status"] == "Removed" {
			continue
		}
		sig, pub, sub := strings.TrimSpace(evtSigs[e.ID]), e.List("Publisher"), e.List("Subscribers")
		if sig == "" {
			sig = extractDesignSig(e.Raw, e.ID)
		}
		if pub == nil {
			pub = []string{}
		}
		if sub == nil {
			sub = []string{}
		}
		events = append(events, ContractEvent{ID: e.ID, Publisher: pub, Subscribers: sub, Signature: sig})
	}
	sort.Slice(events, func(i, j int) bool { return events[i].ID < events[j].ID })
	return ContractBundle{Version: 1, Repo: filepath.Base(absRoot), Commit: s.HeadCommit(), Interfaces: ifaces, Events: events}, nil
}

func resolveRel(root, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(root, filepath.FromSlash(p))
}

func extractDesignSig(raw, id string) string {
	var body []string
	inCode, matched := false, false
	for _, l := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "```") {
			if inCode && matched {
				break
			}
			inCode, matched, body = !inCode, false, nil
			continue
		}
		if !inCode {
			continue
		}
		if !matched {
			matched = strings.Contains(t, id) && (strings.HasPrefix(t, "//") || strings.HasPrefix(t, "#"))
		} else if t != "" && !strings.HasPrefix(t, "//") && !strings.HasPrefix(t, "#") {
			body = append(body, t)
		}
	}
	return lock.Normalize(strings.Join(body, "\n"))
}

// SyncContracts 校验 harness.json 声明的全部 upstreamContracts 契约包并锁入本地 harness.lock 的 contracts 段，输出破坏性差异（IF-084）。
func SyncContracts(root string) (ContractSyncResult, error) {
	return syncContracts(root, lock.UpdateApproval)
}

func syncContracts(root string, write approvalWriter) (ContractSyncResult, error) {
	s, err := maintenanceView(root, true)
	if err != nil {
		return ContractSyncResult{}, err
	}
	if len(s.Config.UpstreamContracts) == 0 {
		return ContractSyncResult{Aliases: []string{}}, nil
	}
	next := map[string]lock.ContractLock{}
	var aliases []string
	var breaking []ContractDiff
	for _, uc := range s.Config.UpstreamContracts {
		alias := strings.TrimSpace(uc.Alias)
		if alias == "" || strings.TrimSpace(uc.Path) == "" {
			return ContractSyncResult{}, fmt.Errorf("upstreamContracts 条目缺少 alias 或 path")
		}
		raw, err := os.ReadFile(resolveRel(root, uc.Path))
		if err != nil {
			return ContractSyncResult{}, fmt.Errorf("读取上游契约包 %s（%s）失败：%w", alias, uc.Path, err)
		}
		var b ContractBundle
		if err := json.Unmarshal(raw, &b); err != nil || b.Version != 1 {
			return ContractSyncResult{}, fmt.Errorf("上游契约包 %s 格式无效或版本不受支持", alias)
		}
		ifMap, evtMap := bundleMaps(b)
		cl := lock.ContractLock{Repo: b.Repo, Commit: b.Commit, Interfaces: ifMap, Events: evtMap}
		if prev, ok := s.Lock.Contracts[alias]; ok {
			breaking = append(breaking, diffContractLock(alias, prev.Interfaces, cl.Interfaces)...)
			breaking = append(breaking, diffContractLock(alias, prev.Events, cl.Events)...)
		}
		next[alias] = cl
		aliases = append(aliases, alias)
	}
	sort.Strings(aliases)
	sort.Slice(breaking, func(i, j int) bool {
		return breaking[i].Alias+":"+breaking[i].ID < breaking[j].Alias+":"+breaking[j].ID
	})
	err = write(root, "sync contracts", func(l *lock.Lock) (bool, error) {
		cfg, err := workspace.LoadConfig(filepath.Join(root, workspace.ConfigFile))
		if err != nil {
			return false, err
		}
		if !reflect.DeepEqual(cfg.UpstreamContracts, s.Config.UpstreamContracts) {
			return false, fmt.Errorf("sync contracts 复核配置冲突，请重新同步")
		}
		if l.Contracts == nil {
			l.Contracts = map[string]lock.ContractLock{}
		}
		for _, alias := range aliases {
			if !reflect.DeepEqual(l.Contracts[alias], s.Lock.Contracts[alias]) {
				return false, fmt.Errorf("sync contracts 复核冲突：%s 已变化，请重新同步", alias)
			}
			l.Contracts[alias] = next[alias]
		}
		if l.Version < lock.UnitVersion && len(l.Legacy) == 0 {
			l.Version = lock.UnitVersion
		}
		return true, nil
	})
	if err != nil {
		return ContractSyncResult{}, err
	}
	return ContractSyncResult{Aliases: aliases, Breaking: breaking}, nil
}

func diffContractLock(alias string, oldMap, newMap map[string]string) (out []ContractDiff) {
	for id, oldSig := range oldMap {
		if newSig, ok := newMap[id]; !ok {
			out = append(out, ContractDiff{Alias: alias, ID: id, Kind: "removed", Breaking: true, Before: oldSig})
		} else if newSig != oldSig {
			out = append(out, ContractDiff{Alias: alias, ID: id, Kind: "modified", Breaking: true, Before: oldSig, After: newSig})
		}
	}
	return out
}

func loadWorkManifest(root string) (workManifest, error) {
	raw, err := os.ReadFile(filepath.Join(root, WorkspaceWorkFile))
	if err != nil {
		return workManifest{}, fmt.Errorf("未找到跨仓工作区清单 %s：%w", WorkspaceWorkFile, err)
	}
	var wm workManifest
	if err := json.Unmarshal(raw, &wm); err != nil {
		return workManifest{}, fmt.Errorf("解析 %s 失败：%w", WorkspaceWorkFile, err)
	}
	if len(wm.Repos) == 0 {
		return workManifest{}, fmt.Errorf("%s 中未声明任何成员仓（repos 为空）", WorkspaceWorkFile)
	}
	return wm, nil
}

// WorkspaceTrace 读取顶层 harness.work.json 汇总各成员仓需求到 <repo>:<MOD-n> 的跨仓覆盖矩阵（IF-084，AC-081-3）。
func WorkspaceTrace(root, format string) ([]byte, error) {
	if format != "md" && format != "json" {
		return nil, fmt.Errorf("不支持的格式 %q，支持：md, json", format)
	}
	wm, err := loadWorkManifest(root)
	if err != nil {
		return nil, err
	}
	type aggRow struct {
		title string
		mods  map[string]bool
	}
	agg := map[string]*aggRow{}
	for _, r := range wm.Repos {
		repoDir := resolveRel(root, r.Path)
		if fi, err := os.Stat(repoDir); err != nil || !fi.IsDir() {
			return nil, fmt.Errorf("成员仓 %q 路径不存在：%s", r.Name, r.Path)
		}
		s, err := workspace.Load(repoDir, workspace.LoadOptions{})
		if err != nil {
			return nil, fmt.Errorf("加载成员仓 %q 失败：%w", r.Name, err)
		}
		for _, row := range traceRows(s) {
			a := agg[row.Requirement]
			if a == nil {
				a = &aggRow{title: row.Title, mods: map[string]bool{}}
				agg[row.Requirement] = a
			}
			for _, el := range row.Elements {
				if strings.HasPrefix(el, "MOD-") {
					a.mods[r.Name+":"+el] = true
				}
			}
		}
	}
	rows := make([]TraceRow, 0, len(agg))
	for id, a := range agg {
		els := make([]string, 0, len(a.mods))
		for m := range a.mods {
			els = append(els, m)
		}
		sort.Strings(els)
		rows = append(rows, TraceRow{Requirement: id, Title: a.title, Elements: els})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Requirement < rows[j].Requirement })
	if format == "json" {
		return marshalDeterministicJSON(map[string]any{"rows": rows})
	}
	var b strings.Builder
	b.WriteString("| 需求 | 标题 | 跨仓模块覆盖 |\n|---|---|---|\n")
	for _, row := range rows {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", row.Requirement, row.Title, strings.Join(row.Elements, ", "))
	}
	return []byte(b.String()), nil
}

// WorkspaceCheck 读取顶层 harness.work.json 校验全部消费方成员仓已锁定契约与提供方当前 Active 快照的一致性（IF-084，AC-081-3）。
func WorkspaceCheck(root string) (WorkspaceCheckReport, error) {
	wm, err := loadWorkManifest(root)
	if err != nil {
		return WorkspaceCheckReport{}, err
	}
	var repos []string
	var issues []WorkspaceIssue
	live, snaps := map[string]ContractBundle{}, map[string]*workspace.Snapshot{}
	for _, r := range wm.Repos {
		repos = append(repos, r.Name)
		repoDir := resolveRel(root, r.Path)
		if fi, err := os.Stat(repoDir); err != nil || !fi.IsDir() {
			issues = append(issues, WorkspaceIssue{Consumer: r.Name, Provider: r.Name, ID: "PATH", Message: fmt.Sprintf("成员仓 %q 路径不存在：%s", r.Name, r.Path)})
			continue
		}
		s, err := workspace.Load(repoDir, workspace.LoadOptions{WithSources: true})
		if err != nil {
			issues = append(issues, WorkspaceIssue{Consumer: r.Name, Provider: r.Name, ID: "LOAD", Message: err.Error()})
			continue
		}
		snaps[r.Name] = s
		if b, err := buildContractBundle(repoDir); err == nil {
			live[r.Name] = b
		}
	}
	for _, r := range wm.Repos {
		s := snaps[r.Name]
		if s == nil {
			continue
		}
		for alias, locked := range s.Lock.Contracts {
			provName, prov, ok := findProvider(live, alias, locked.Repo)
			if !ok {
				issues = append(issues, WorkspaceIssue{Consumer: r.Name, Provider: alias, ID: alias, Message: fmt.Sprintf("消费方 %s 锁定了上游别名 %q，但工作区清单中未找到对应提供方仓", r.Name, alias)})
				continue
			}
			ifMap, evtMap := bundleMaps(prov)
			issues = append(issues, compareLockedMap(r.Name, provName, alias, "接口", locked.Interfaces, ifMap)...)
			issues = append(issues, compareLockedMap(r.Name, provName, alias, "事件", locked.Events, evtMap)...)
		}
	}
	sort.Strings(repos)
	sort.Slice(issues, func(i, j int) bool { return issues[i].Consumer+":"+issues[i].ID < issues[j].Consumer+":"+issues[j].ID })
	return WorkspaceCheckReport{Repos: repos, Issues: issues}, nil
}

func findProvider(live map[string]ContractBundle, alias, repo string) (string, ContractBundle, bool) {
	if p, ok := live[alias]; ok {
		return alias, p, true
	}
	if p, ok := live[repo]; repo != "" && ok {
		return repo, p, true
	}
	return "", ContractBundle{}, false
}

func bundleMaps(b ContractBundle) (map[string]string, map[string]string) {
	ifm, evm := make(map[string]string, len(b.Interfaces)), make(map[string]string, len(b.Events))
	for _, it := range b.Interfaces {
		ifm[it.ID] = it.Signature
	}
	for _, ev := range b.Events {
		evm[ev.ID] = ev.Signature
	}
	return ifm, evm
}

func compareLockedMap(consumer, provider, alias, label string, locked, live map[string]string) (out []WorkspaceIssue) {
	for id, wantSig := range locked {
		if gotSig, ok := live[id]; !ok {
			out = append(out, WorkspaceIssue{Consumer: consumer, Provider: provider, ID: alias + ":" + id, Message: fmt.Sprintf("提供方 %s 已不存在 Active %s %s", provider, label, id)})
		} else if gotSig != wantSig {
			out = append(out, WorkspaceIssue{Consumer: consumer, Provider: provider, ID: alias + ":" + id, Message: fmt.Sprintf("%s %s 签名漂移：消费方锁定 %q，提供方当前 %q", label, id, wantSig, gotSig)})
		}
	}
	return out
}
