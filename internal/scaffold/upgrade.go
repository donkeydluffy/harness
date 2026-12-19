package scaffold

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/adapter"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/version"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// ActionKind 描述托管资产四态协调规划出的单文件动作（IF-091，ADR-054）。
type ActionKind string

const (
	ActionCreate   ActionKind = "create"
	ActionUpdate   ActionKind = "update"
	ActionMerge    ActionKind = "merge"
	ActionSync     ActionKind = "sync"
	ActionConflict ActionKind = "conflict"
	ActionPrune    ActionKind = "prune"
	ActionOrphan   ActionKind = "orphan"
)

// ManagedAction 是单个托管文件的升级计划项（IF-091，ADR-054、ADR-055）。
type ManagedAction struct {
	Path          string      `json:"path"`
	Action        ActionKind  `json:"action"`
	BaseHash      string      `json:"baseHash,omitempty"`
	CurrentHash   string      `json:"currentHash,omitempty"`
	TargetHash    string      `json:"targetHash,omitempty"`
	Content       []byte      `json:"-"`
	Mode          fs.FileMode `json:"-"`
	Diff          string      `json:"diff,omitempty"`
	SidecarPath   string      `json:"sidecarPath,omitempty"`
	ConflictLines []string    `json:"conflictLines,omitempty"`
	MergeSummary  string      `json:"mergeSummary,omitempty"`
	OwnedHooks    []string    `json:"ownedHooks,omitempty"`
}

// PlanOptions 控制托管资产升级规划的参数（IF-091）。
type PlanOptions struct {
	Binary           string // harness 命令名，空时默认 "harness"
	Version          string // 当前 harness 版本（IF-037）
	CIVersion        string // 可选覆盖 CI 固定版本
	HooksOnly        bool   // 仅规划带生成标记的 .git/hooks/{pre-commit,commit-msg}
	ForceManaged     bool   // 显式强制将冲突托管文件覆盖收敛为新版模板
	ConflictStrategy string // "" / "merge"（默认离线三方合并）或 "sidecar"（回退旁路模式）
}

// ManagedPlan 是托管资产升级的只读规划结果（IF-091）。
type ManagedPlan struct {
	Bootstrap    bool            `json:"bootstrap"`
	FromVersion  string          `json:"fromVersion,omitempty"`
	ToVersion    string          `json:"toVersion"`
	Mode         string          `json:"mode,omitempty"`
	Agents       []string        `json:"agents"`
	CI           string          `json:"ci,omitempty"`
	Actions      []ManagedAction `json:"actions"`
	NextManifest *lock.Manifest  `json:"-"`
}

// PlanManaged 严格只读规划 root 下的托管资产升级动作（IF-091，AC-089-1、AC-089-2）。
//
// harness:IF-091
func PlanManaged(root string, opt PlanOptions) (*ManagedPlan, error) {
	strategy := strings.TrimSpace(opt.ConflictStrategy)
	if strategy == "" {
		strategy = "merge"
	}
	if strategy != "merge" && strategy != "sidecar" {
		return nil, &UnsupportedError{"冲突策略", strategy, []string{"merge", "sidecar"}}
	}
	cfgPath := filepath.Join(root, workspace.ConfigFile)
	if _, err := os.Stat(cfgPath); errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("项目尚未初始化：缺少 %s，请先运行 harness init", workspace.ConfigFile)
	}
	cfg, err := workspace.LoadConfig(cfgPath)
	if err != nil {
		return nil, err
	}
	curManifest, err := lock.ReadManifest(filepath.Join(root, filepath.FromSlash(lock.ManifestFile)))
	if err != nil {
		return nil, err
	}
	bootstrap := curManifest == nil
	mode := strings.TrimSpace(cfg.Mode)
	if mode == "" && !bootstrap {
		mode = strings.TrimSpace(curManifest.Mode)
	}
	agents := detectAgents(root, curManifest)
	ci := detectCI(root, curManifest)
	binary := strings.TrimSpace(opt.Binary)
	if binary == "" {
		binary = "harness"
	}
	self := selfHosted(root)
	initOpt := InitOptions{
		Languages:  cfg.Languages,
		Agents:     agents,
		CI:         ci,
		Binary:     binary,
		SelfHosted: self,
		Version:    strings.TrimSpace(opt.Version),
		CIVersion:  strings.TrimSpace(opt.CIVersion),
		Mode:       mode,
	}
	if initOpt.Version == "" {
		initOpt.Version = version.Current()
	}
	targetVer := initOpt.pin()
	if !opt.HooksOnly && !self && !version.Release(targetVer) {
		return nil, &VersionError{Version: targetVer}
	}
	fromVer := detectFromVersion(root, curManifest, ci)

	targets := map[string][]byte{}
	modes := map[string]fs.FileMode{}
	if !opt.HooksOnly {
		if err := collectManagedFiles(targets, cfg, initOpt, agents, ci); err != nil {
			return nil, err
		}
		for p := range targets {
			modes[p] = 0o644
		}
	}
	if _, ok := GitHooksDir(root); ok {
		for _, h := range gitHooks {
			tmpl, err := templates.ReadFile("templates/githooks/" + h)
			if err != nil {
				return nil, err
			}
			p := ".git/hooks/" + h
			abs := filepath.Join(root, filepath.FromSlash(p))
			if old, err := os.ReadFile(abs); err == nil && !generatedHook(old) {
				continue // 用户自定义 git hook，保留不动
			}
			targets[p] = render(tmpl, initOpt)
			modes[p] = 0o755
		}
	}

	var paths []string
	seen := map[string]bool{}
	for p := range targets {
		paths = append(paths, p)
		seen[p] = true
	}
	if !bootstrap && !opt.HooksOnly {
		for p := range curManifest.Managed {
			if !seen[p] {
				paths = append(paths, p)
				seen[p] = true
			}
		}
	}
	sort.Strings(paths)

	hookMap := map[string]adapter.Adapter{}
	if !opt.HooksOnly {
		hookMap = hookAdaptersFor(agents, binary)
	}
	hookOwned := map[string][]string{}
	mergedTargets := map[string][]byte{}
	actions := make([]ManagedAction, 0, len(paths))
	for _, p := range paths {
		targetBytes, hasTarget := targets[p]
		baseHash := ""
		var prevOwned []string
		if !bootstrap {
			baseHash = curManifest.Managed[p].SHA256
			prevOwned = curManifest.Managed[p].OwnedHooks
		}
		diskBytes, diskErr := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if diskErr != nil && !errors.Is(diskErr, fs.ErrNotExist) {
			return nil, fmt.Errorf("读取 %s：%w", p, diskErr)
		}
		diskExists := diskErr == nil
		if !hasTarget {
			if !diskExists {
				continue
			}
			curHash := lock.HashContent(diskBytes)
			act := ActionOrphan
			if curHash == baseHash || opt.ForceManaged {
				act = ActionPrune
			}
			actions = append(actions, ManagedAction{Path: p, Action: act, BaseHash: baseHash, CurrentHash: curHash})
			continue
		}
		if ag, isHook := hookMap[p]; isHook {
			actions = append(actions, planHookAction(p, ag, binary, diskBytes, diskExists, targetBytes, modes[p], baseHash, prevOwned, opt.ForceManaged, hookOwned, mergedTargets))
			continue
		}
		targetHash := lock.HashContent(targetBytes)
		if !diskExists {
			actions = append(actions, ManagedAction{Path: p, Action: ActionCreate, TargetHash: targetHash, Content: targetBytes, Mode: modes[p], Diff: unifiedDiff("", string(targetBytes), p)})
			continue
		}
		curHash := lock.HashContent(diskBytes)
		if curHash == targetHash {
			actions = append(actions, ManagedAction{Path: p, Action: ActionSync, BaseHash: baseHash, CurrentHash: curHash, TargetHash: targetHash})
			continue
		}
		if strings.HasPrefix(p, ".git/hooks/") || opt.ForceManaged || bootstrap || (baseHash != "" && curHash == baseHash) {
			actions = append(actions, ManagedAction{Path: p, Action: ActionUpdate, BaseHash: baseHash, CurrentHash: curHash, TargetHash: targetHash, Content: targetBytes, Mode: modes[p], Diff: unifiedDiff(string(diskBytes), string(targetBytes), p)})
			continue
		}
		actions = append(actions, planConflictAction(root, p, strategy, curManifest, diskBytes, targetBytes, modes[p], baseHash, curHash, targetHash))
	}

	nextManifest := buildManifest(curManifest, initOpt, mode, agents, ci, targets, hookOwned, mergedTargets)
	return &ManagedPlan{
		Bootstrap:    bootstrap,
		FromVersion:  fromVer,
		ToVersion:    targetVer,
		Mode:         mode,
		Agents:       agents,
		CI:           ci,
		Actions:      actions,
		NextManifest: nextManifest,
	}, nil
}

func detectAgents(root string, cur *lock.Manifest) []string {
	if cur != nil && len(cur.Agents) > 0 {
		out := append([]string(nil), cur.Agents...)
		sort.Strings(out)
		return out
	}
	var enabled []string
	for _, f := range workspace.Agents() {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(f.HookConfig))); err == nil {
			enabled = append(enabled, f.Name)
		}
	}
	if len(enabled) == 0 {
		enabled = []string{"claudecode"}
	}
	sort.Strings(enabled)
	return enabled
}

func detectCI(root string, cur *lock.Manifest) string {
	if cur != nil && strings.TrimSpace(cur.CI) != "" {
		return strings.TrimSpace(cur.CI)
	}
	for _, ci := range []string{"github", "gitlab"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(ciFiles[ci]))); err == nil {
			return ci
		}
	}
	return "github"
}

func detectFromVersion(root string, cur *lock.Manifest, ci string) string {
	if cur != nil && strings.TrimSpace(cur.HarnessVersion) != "" {
		return strings.TrimSpace(cur.HarnessVersion)
	}
	if ciPath, ok := ciFiles[ci]; ok {
		if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(ciPath))); err == nil {
			if pin, ok := pinned(b); ok {
				return pin
			}
		}
	}
	return ""
}

func collectManagedFiles(out map[string][]byte, cfg *workspace.Config, opt InitOptions, agents []string, ci string) error {
	productMode := opt.Mode == "product" || (cfg != nil && cfg.IsProductMode())
	if ci != "" {
		ciPath, ok := ciFiles[ci]
		if !ok {
			return &UnsupportedError{"CI", ci, []string{"github", "gitlab"}}
		}
		b, err := ciConfig(ci, cfg, opt)
		if err != nil {
			return err
		}
		out[ciPath] = b
	}
	for _, name := range agents {
		a, ok := adapter.Get(name)
		if !ok {
			return &UnsupportedError{"代理", name, adapter.Names()}
		}
		if err := agentFilesForMode(out, a, opt.Binary, productMode); err != nil {
			return err
		}
	}
	return nil
}

func buildManifest(prev *lock.Manifest, opt InitOptions, mode string, agents []string, ci string, targets map[string][]byte, hookOwned map[string][]string, mergedTargets map[string][]byte) *lock.Manifest {
	ver := opt.pin()
	if ver == "" {
		ver = version.Current()
	}
	minVer := ""
	if prev != nil {
		minVer = strings.TrimSpace(prev.MinHarnessVersion)
	}
	if version.Release(ver) {
		if minVer == "" {
			minVer = ver
		} else if cmp, ok := version.Compare(ver, minVer); ok && cmp > 0 {
			minVer = ver
		}
	}
	managed := map[string]lock.ManagedFile{}
	for p, b := range targets {
		if strings.HasPrefix(p, ".git/hooks/") {
			continue
		}
		if owned, ok := hookOwned[p]; ok && len(owned) > 0 {
			raw := b
			if mb, mok := mergedTargets[p]; mok {
				raw = mb
			}
			managed[p] = lock.ManagedFile{Tier: "merged", SHA256: lock.HashContent(raw), OwnedHooks: owned}
			continue
		}
		managed[p] = lock.ManagedFile{Tier: "managed", SHA256: lock.HashContent(b)}
	}
	sortedAgents := append([]string(nil), agents...)
	sort.Strings(sortedAgents)
	lockVer := lock.SlimVersion
	if prev != nil && prev.LockVersion > lockVer {
		lockVer = prev.LockVersion
	}
	return &lock.Manifest{
		SchemaVersion:     lock.ManifestSchemaVersion,
		HarnessVersion:    ver,
		MinHarnessVersion: minVer,
		Mode:              mode,
		Agents:            sortedAgents,
		CI:                ci,
		LockVersion:       lockVer,
		Managed:           managed,
	}
}

func marshalManifestDeterministic(m *lock.Manifest) ([]byte, error) {
	raw, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	var generic any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&generic); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(generic); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func unifiedDiff(before, after, path string) string {
	norm := func(s string) []string {
		s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
		if s == "" {
			return nil
		}
		return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	}
	a, b := norm(before), norm(after)
	var out strings.Builder
	fmt.Fprintf(&out, "--- a/%s\n+++ b/%s\n", path, path)
	n, m := len(a), len(b)
	// 超长文件采用轻量逐行比较避免 O(n*m) 内存膨胀
	if n*m > 250000 {
		for _, l := range a {
			out.WriteString("-" + l + "\n")
		}
		for _, l := range b {
			out.WriteString("+" + l + "\n")
		}
		return out.String()
	}
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && a[i] == b[j]:
			i, j = i+1, j+1
		case j < m && (i == n || lcs[i][j+1] >= lcs[i+1][j]):
			out.WriteString("+" + b[j] + "\n")
			j++
		default:
			out.WriteString("-" + a[i] + "\n")
			i++
		}
	}
	return out.String()
}
