package toolrun

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

const shardDir = ".harness/session/shards"
const shardPrefix = "harness-reports-"

type shipment struct {
	Job, Language, RunID string
	Platform             string `json:"platform,omitempty"`
	Files                []workspace.ReportDigest
}

func freshFile(root *os.Root, p string, b []byte) error {
	if err := root.MkdirAll(path.Dir(p), 0755); err != nil {
		return err
	}
	f, err := root.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	if _, err = f.Write(b); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func shardPath(root *os.Root, p string) error {
	if _, err := filepath.Localize(p); err != nil || !filepath.IsLocal(p) || strings.Contains(p, "\\") {
		return fmt.Errorf("非法分片路径 %s，请使用可移植名称", p)
	}
	for part := p; part != "."; part = path.Dir(part) {
		st, e := root.Lstat(part)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil || st.Mode()&os.ModeSymlink != 0 || part != p && !st.IsDir() {
			return fmt.Errorf("非法分片路径 %s，请使用可移植名称", part)
		}
	}
	return nil
}

// CI 启动的子项目测试可能再次执行 harness，只允许指定检出写分片。
func shardJob(dir string) string {
	if expected := os.Getenv("HARNESS_SHARD_ROOT"); expected != "" {
		a, e := os.Stat(dir)
		b, f := os.Stat(expected)
		if e != nil || f != nil || !os.SameFile(a, b) {
			return ""
		}
	}
	return os.Getenv("HARNESS_SHARD_ID")
}

// 每步只暂存刚刚成功写入的文件。没有流水线编号时不产生传输副本。
func stageCI(root *os.Root, name, kind string, files []workspace.ReportDigest) error {
	return stageCIPlatform(root, name, "", kind, files)
}

func stageCIPlatform(root *os.Root, name, platform, kind string, files []workspace.ReportDigest) error {
	id := shardJob(root.Name())
	if id == "" {
		return nil
	}
	target := targetKey(name, platform)
	dir := path.Join(shardDir, shardPrefix+target)
	if err := shardPath(root, dir); err != nil {
		return err
	}
	rec := workspace.IntegrationPathFor(name, platform)
	data, err := root.ReadFile(rec)
	var r workspace.IntegrationRun
	if err != nil || json.Unmarshal(data, &r) != nil || !r.Complete || r.Language != name || r.Platform != platform || r.RunID == "" {
		return fmt.Errorf("无有效集成记录 %s", rec)
	}
	m := shipment{Job: id, Language: name, Platform: platform, RunID: r.RunID}
	if kind == "integration" {
		s, e := workspace.Load(root.Name(), workspace.LoadOptions{WithSources: true})
		if e != nil {
			return e
		}
		if !slices.Equal(files, r.Reports) {
			return fmt.Errorf("分片文件与运行记录不一致 %s", rec)
		}
		paths := make([]string, len(files))
		for i, f := range files {
			paths[i] = f.Path
		}
		if e := validateReportTargets(s, target, paths); e != nil {
			return e
		}
		files = append(slices.Clone(files), workspace.ReportDigest{Path: rec, Hash: workspace.Digest(data)})
	}
	contents := make([][]byte, len(files))
	for i, f := range files {
		if err := shardPath(root, f.Path); err != nil {
			return err
		}
		p := path.Join(dir, f.Path)
		if err := shardPath(root, p); err != nil {
			return err
		}
		b, e := root.ReadFile(f.Path)
		if e != nil || f.Hash != "" && workspace.Digest(b) != f.Hash {
			return fmt.Errorf("分片文件变化 %s", f.Path)
		}
		contents[i] = b
		m.Files = append(m.Files, workspace.ReportDigest{Path: f.Path, Hash: workspace.Digest(b)})
	}
	if kind == "integration" {
		if err := root.MkdirAll(shardDir, 0700); err != nil {
			return err
		}
		if err := root.Mkdir(dir, 0700); err != nil {
			return fmt.Errorf("分片目录必须为空且未使用 %s: %w", dir, err)
		}
	}
	for i, f := range files {
		if e := freshFile(root, path.Join(dir, f.Path), contents[i]); e != nil {
			return e
		}
	}
	raw, _ := json.Marshal(m)
	if err := freshFile(root, path.Join(dir, kind+".manifest"), raw); err != nil {
		return err
	}
	if kind == "unit" {
		s, e := workspace.Load(root.Name(), workspace.LoadOptions{WithSources: true})
		if e != nil {
			return e
		}
		_, e = verifyShard(root, s, name, map[string][]byte{})
		return e
	}
	return nil
}

func stageTool(s *workspace.Snapshot, only, kind, p string) error {
	if shardJob(s.Root) == "" {
		return nil
	}
	if only == "" {
		if len(s.Config.Languages) != 1 {
			return fmt.Errorf("分片需要 --lang")
		}
		only = s.Config.Languages[0]
	}
	root, e := os.OpenRoot(s.Root)
	if e != nil {
		return e
	}
	defer root.Close()
	return stageCI(root, only, kind, []workspace.ReportDigest{{Path: filepath.ToSlash(p)}})
}

func validateReportTargets(s *workspace.Snapshot, target string, paths []string) error {
	targets, e := s.ReportTargets(paths)
	if e != nil {
		return e
	}
	for _, p := range paths {
		if targets[p] != target {
			return fmt.Errorf("分片归属错误 %s", p)
		}
	}
	return nil
}

func verifyPlatformShard(root *os.Root, s *workspace.Snapshot, name, platform string, out map[string][]byte) (string, error) {
	target := targetKey(name, platform)
	dir := path.Join(shardDir, shardPrefix+target)
	if e := shardPath(root, dir); e != nil {
		return "", e
	}
	files := map[string][]byte{}
	if err := fs.WalkDir(root.FS(), dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil || !d.IsDir() && !d.Type().IsRegular() {
			return fmt.Errorf("缺片或非法文件 %s", p)
		}
		if !d.IsDir() {
			rel := strings.TrimPrefix(p, dir+"/")
			if e := shardPath(root, rel); e != nil {
				return e
			}
			files[rel], e = root.ReadFile(p)
		}
		return e
	}); err != nil {
		return "", err
	}
	rec := workspace.IntegrationPathFor(name, platform)
	current, e := s.IntegrationRunFor(name, platform)
	var r workspace.IntegrationRun
	if e != nil || json.Unmarshal(files[rec], &r) != nil || r.Language != name || r.Platform != platform || r.Version != current.Version || r.CommandHash != current.CommandHash || r.Cwd != current.Cwd || r.IntegrationInputs != current.IntegrationInputs || strings.TrimSpace(r.RunID) == "" || !r.Complete || r.ExitCode == nil || *r.ExitCode != 0 || len(r.Reports) == 0 {
		return "", fmt.Errorf("分片运行记录失效 %s", rec)
	}
	var paths []string
	prev := ""
	for _, f := range r.Reports {
		if f.Path <= prev || workspace.Digest(files[f.Path]) != f.Hash || completeReport(f.Path, files[f.Path]) != nil {
			return "", fmt.Errorf("分片报告不匹配 %s", f.Path)
		}
		paths = append(paths, f.Path)
		prev = f.Path
	}
	if e := validateReportTargets(s, target, paths); e != nil {
		return "", e
	}
	want := append(slices.Clone(paths), rec)
	var m shipment
	if json.Unmarshal(files["integration.manifest"], &m) != nil || m.Job != os.Getenv("HARNESS_SHARD_ID") || m.Language != name || m.Platform != platform || m.RunID != r.RunID || len(m.Files) != len(want) {
		return "", fmt.Errorf("分片清单不匹配 %s/integration.manifest", target)
	}
	delete(files, "integration.manifest")
	for i, p := range want {
		b, ok := files[p]
		if !ok || out[p] != nil || p != m.Files[i].Path || workspace.Digest(b) != m.Files[i].Hash {
			return "", fmt.Errorf("缺失、重复或损坏的分片文件 %s", p)
		}
		out[p] = b
		delete(files, p)
	}
	if len(files) != 0 {
		return "", fmt.Errorf("%s 含未声明的分片文件", dir)
	}
	return r.RunID, nil
}

func verifyShard(root *os.Root, s *workspace.Snapshot, name string, out map[string][]byte) (string, error) {
	dir := path.Join(shardDir, shardPrefix+name)
	if e := shardPath(root, dir); e != nil {
		return "", e
	}
	files := map[string][]byte{}
	err := fs.WalkDir(root.FS(), dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil || !d.IsDir() && !d.Type().IsRegular() {
			return fmt.Errorf("缺片或非法文件 %s", p)
		}
		if !d.IsDir() {
			rel := strings.TrimPrefix(p, dir+"/")
			if e := shardPath(root, rel); e != nil {
				return e
			}
			files[rel], e = root.ReadFile(p)
		}
		return e
	})
	if err != nil {
		return "", err
	}
	rec := workspace.IntegrationPath(name)
	current, e := s.IntegrationRun(name)
	var r workspace.IntegrationRun
	if e != nil || json.Unmarshal(files[rec], &r) != nil || r.Language != name || r.Platform != "" || r.Version != current.Version || r.CommandHash != current.CommandHash || r.Cwd != current.Cwd || r.IntegrationInputs != current.IntegrationInputs || strings.TrimSpace(r.RunID) == "" || !r.Complete || r.ExitCode == nil || *r.ExitCode != 0 || len(r.Reports) == 0 {
		return "", fmt.Errorf("分片运行记录失效 %s", rec)
	}
	var paths []string
	prev := ""
	for _, f := range r.Reports {
		p := f.Path
		if p <= prev || workspace.Digest(files[p]) != f.Hash || completeReport(p, files[p]) != nil {
			return "", fmt.Errorf("分片报告不匹配 %s", p)
		}
		paths = append(paths, p)
		prev = p
	}
	if e := validateReportTargets(s, name, paths); e != nil {
		return "", e
	}
	for _, kind := range []string{"integration", "lint", "unit"} {
		want := append(slices.Clone(paths), rec)
		if kind != "integration" {
			p, err := verifyShardToolReport(files, s, name, kind)
			if err != nil {
				return "", err
			}
			want = []string{p}
		}
		key := kind + ".manifest"
		var m shipment
		if json.Unmarshal(files[key], &m) != nil || m.Job != os.Getenv("HARNESS_SHARD_ID") || m.Language != name || m.Platform != "" || m.RunID != r.RunID || len(m.Files) != len(want) {
			return "", fmt.Errorf("分片清单不匹配 %s/%s", name, key)
		}
		delete(files, key)
		for i, p := range want {
			b, ok := files[p]
			if !ok || out[p] != nil || p != m.Files[i].Path || workspace.Digest(b) != m.Files[i].Hash {
				return "", fmt.Errorf("缺失、重复或损坏的分片文件 %s", p)
			}
			out[p] = b
			delete(files, p)
		}
	}
	if len(files) != 0 {
		return "", fmt.Errorf("%s 含未声明的分片文件", dir)
	}
	return r.RunID, nil
}

func shardToolPath(kind, only string) string {
	if kind == "unit" {
		return filepath.ToSlash(testreport.UnitPath("", only))
	}
	return filepath.ToSlash(testreport.LintPath("", only))
}

func verifyShardToolReport(files map[string][]byte, s *workspace.Snapshot, name, kind string) (string, error) {
	p, hash := shardToolPath(kind, name), s.LangSourceHash(name)
	if len(s.Config.Languages) == 1 {
		plain := shardToolPath(kind, "")
		_, hasPlain := files[plain]
		_, hasLang := files[p]
		if hasPlain && hasLang {
			return "", fmt.Errorf("分片含冲突报告 %s 与 %s", plain, p)
		}
		if !hasLang {
			p, hash = plain, s.SourceHash()
		}
	}
	var header struct{ SourceHash string }
	if json.Unmarshal(files[p], &header) != nil || header.SourceHash != hash {
		return "", fmt.Errorf("分片过期 %s", p)
	}
	return p, nil
}

// Collect 在所有分片通过检查后才向干净检出写入，拒绝覆盖已有路径。
func Collect(s *workspace.Snapshot) error {
	if os.Getenv("HARNESS_SHARD_ID") == "" || len(s.Config.Languages) == 0 {
		return fmt.Errorf("缺少 HARNESS_SHARD_ID 或 languages")
	}
	root, e := os.OpenRoot(s.Root)
	if e != nil {
		return e
	}
	defer root.Close()
	entries, e := fs.ReadDir(root.FS(), shardDir)
	if e != nil {
		return e
	}
	type platShard struct{ lang, plat string }
	var extra []platShard
	for _, d := range entries {
		if !d.IsDir() || !strings.HasPrefix(d.Name(), shardPrefix) {
			return fmt.Errorf("未知分片 %s", d.Name())
		}
		suffix := strings.TrimPrefix(d.Name(), shardPrefix)
		if l, p, hasPlat := strings.Cut(suffix, "--"); hasPlat {
			if !slices.Contains(s.Config.Languages, l) || !workspace.ValidPlatform(p) {
				return fmt.Errorf("未知分片 %s", d.Name())
			}
			extra = append(extra, platShard{l, p})
			continue
		}
		if !slices.Contains(s.Config.Languages, suffix) {
			return fmt.Errorf("未知分片 %s", d.Name())
		}
	}
	out := map[string][]byte{}
	seen := map[string]bool{}
	for _, name := range s.Config.Languages {
		if _, ok := lang.PackFor(name); !ok {
			return fmt.Errorf("未知语言 %s", name)
		}
		id, err := verifyShard(root, s, name, out)
		if err != nil {
			return err
		}
		if seen[id] {
			return fmt.Errorf("重复运行 %s", name)
		}
		seen[id] = true
	}
	for _, ep := range extra {
		id, err := verifyPlatformShard(root, s, ep.lang, ep.plat, out)
		if err != nil {
			return err
		}
		if seen[id] {
			return fmt.Errorf("重复运行 %s", targetKey(ep.lang, ep.plat))
		}
		seen[id] = true
	}
	var reports []string
	for p := range out {
		if !strings.HasPrefix(p, ".harness/reports/") {
			reports = append(reports, p)
		}
	}
	if _, err := s.ReportOwners(reports); err != nil {
		return err
	}
	// 即使与分片没有同名冲突，干净检出也不能残留额外的匹配报告。
	existing, e := s.ReportPaths()
	if e != nil {
		return e
	}
	for _, p := range existing {
		if _, ok := out[p]; !ok {
			return fmt.Errorf("检出含额外报告 %s，请换干净检出", p)
		}
	}
	if len(s.Config.Languages) > 1 {
		for _, p := range []string{".harness/reports/lint.json", ".harness/reports/unit.json"} {
			if _, e := root.Lstat(p); !os.IsNotExist(e) {
				return fmt.Errorf("已有全量报告 %s", p)
			}
		}
	}
	if err := validateCollectTargets(root, out); err != nil {
		return err
	}
	for _, p := range slices.Sorted(maps.Keys(out)) {
		if err := freshFile(root, p, out[p]); err != nil {
			return err
		}
	}
	return nil
}

func shardPathKey(p string, ci bool) string {
	if ci {
		return strings.ToLower(p)
	}
	return p
}

func collectCaseInsensitive(root *os.Root) bool {
	flip := func(s string) (string, bool) {
		b := []byte(s)
		changed := false
		for i, c := range b {
			switch {
			case c >= 'a' && c <= 'z':
				b[i] = c - ('a' - 'A')
				changed = true
			case c >= 'A' && c <= 'Z':
				b[i] = c + ('a' - 'A')
				changed = true
			}
		}
		return string(b), changed
	}
	probe := func(name string) (bool, bool) {
		flipped, ok := flip(name)
		if !ok {
			return false, false
		}
		st1, e1 := root.Lstat(name)
		if e1 != nil {
			return false, false
		}
		st2, e2 := root.Lstat(flipped)
		if e2 == nil {
			return os.SameFile(st1, st2), true
		}
		if os.IsNotExist(e2) {
			return false, true
		}
		return false, false
	}
	for _, cand := range []string{"harness.json", ".harness", "docs"} {
		if ci, ok := probe(cand); ok {
			return ci
		}
	}
	if entries, err := os.ReadDir(root.Name()); err == nil {
		for _, ent := range entries {
			if ci, ok := probe(ent.Name()); ok {
				return ci
			}
		}
	}
	return runtime.GOOS == "windows" || runtime.GOOS == "darwin"
}

// validateCollectTargets 在创建任何目录或文件前，整组核对全部目标、祖先目录与内部记录之间的等价冲突。
func validateCollectTargets(root *os.Root, out map[string][]byte) error {
	ci := collectCaseInsensitive(root)
	keys := slices.Sorted(maps.Keys(out))
	targets := make(map[string]string, len(keys))
	parents := map[string]string{}
	for _, p := range keys {
		if err := shardPath(root, p); err != nil {
			return err
		}
		if _, err := root.Lstat(p); !os.IsNotExist(err) {
			return fmt.Errorf("分片目标冲突 %s", p)
		}
		k := shardPathKey(p, ci)
		if other, ok := targets[k]; ok && other != p {
			return fmt.Errorf("分片目标冲突 %s 与 %s", p, other)
		}
		targets[k] = p
		for parent := path.Dir(p); parent != "." && parent != ""; parent = path.Dir(parent) {
			parents[shardPathKey(parent, ci)] = p
		}
	}
	for _, p := range keys {
		if child, ok := parents[shardPathKey(p, ci)]; ok {
			return fmt.Errorf("分片路径冲突 %s 与 %s", p, child)
		}
	}
	return nil
}
