package workspace

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/donkeydluffy/harness/internal/lang"
)

// metaDirs 是工具与版本控制自身元数据目录，始终忽略。
var metaDirs = map[string]bool{".git": true, ".harness": true}

type ignoreRule struct {
	base     string // 规则所在目录（相对项目根，根为 ""）
	pattern  string // 归一化后的匹配模式（不含前导 ! / 与尾部 /）
	negate   bool
	dirOnly  bool
	anchored bool // 模式含斜杠，相对 base 匹配完整路径
}

// IgnoreMatcher 统一封装仓库 .gitignore（含嵌套 .gitignore 与 .git/info/exclude）、
// 语言配置包声明的构建/依赖缓存目录（IF-065）与工具元数据目录（.git、.harness）的忽略判定（IF-067，ADR-041）。
type IgnoreMatcher struct {
	root      string
	buildDirs map[string]bool

	mu     sync.Mutex
	loaded map[string]bool
	byDir  map[string][]ignoreRule
	excl   []ignoreRule // .git/info/exclude
}

// LoadIgnore 加载项目根下的统一忽略匹配器（IF-067）。
//
// harness:IF-067
func LoadIgnore(root string) *IgnoreMatcher {
	bdirs := map[string]bool{}
	for _, d := range lang.AllBuildDirs() {
		bdirs[d] = true
	}
	m := &IgnoreMatcher{
		root:      root,
		buildDirs: bdirs,
		loaded:    map[string]bool{},
		byDir:     map[string][]ignoreRule{},
	}
	if b, err := os.ReadFile(filepath.Join(root, ".git", "info", "exclude")); err == nil {
		m.excl = parseGitIgnore("", b)
	}
	m.loadDir("")
	return m
}

// Ignored 判断相对项目根的路径 rel（使用 /）是否应被忽略（IF-067）。
func (m *IgnoreMatcher) Ignored(rel string, isDir bool) bool {
	if m == nil {
		return false
	}
	rel = strings.TrimPrefix(path.Clean(strings.ReplaceAll(rel, "\\", "/")), "./")
	if rel == "" || rel == "." {
		return false
	}
	segs := strings.Split(rel, "/")
	// 任一路径段命中元数据目录或语言构建/缓存目录则忽略
	for i, seg := range segs {
		segIsDir := isDir || i < len(segs)-1
		if segIsDir && (metaDirs[seg] || m.buildDirs[seg]) {
			return true
		}
	}
	// 逐级检查祖先目录是否已被 .gitignore 忽略（父目录被忽略时子路径不可被 ! 恢复）
	for i := 0; i < len(segs)-1; i++ {
		anc := strings.Join(segs[:i+1], "/")
		if m.matchGitIgnore(anc, true) {
			return true
		}
	}
	return m.matchGitIgnore(rel, isDir)
}

func (m *IgnoreMatcher) loadDir(dir string) []ignoreRule {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.loaded[dir] {
		return m.byDir[dir]
	}
	m.loaded[dir] = true
	p := filepath.Join(m.root, filepath.FromSlash(dir), ".gitignore")
	if b, err := os.ReadFile(p); err == nil {
		m.byDir[dir] = parseGitIgnore(dir, b)
	}
	return m.byDir[dir]
}

func (m *IgnoreMatcher) matchGitIgnore(rel string, isDir bool) bool {
	ignored := false
	apply := func(rules []ignoreRule) {
		for _, r := range rules {
			if r.match(rel, isDir) {
				ignored = !r.negate
			}
		}
	}
	apply(m.excl)
	apply(m.loadDir(""))
	segs := strings.Split(rel, "/")
	for i := 0; i < len(segs)-1; i++ {
		dir := strings.Join(segs[:i+1], "/")
		apply(m.loadDir(dir))
	}
	return ignored
}

func parseGitIgnore(base string, src []byte) []ignoreRule {
	var out []ignoreRule
	for _, line := range strings.Split(string(src), "\n") {
		line = strings.TrimSuffix(line, "\r")
		line = trimUnescapedSpaces(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		r := ignoreRule{base: base}
		if strings.HasPrefix(line, "!") {
			r.negate = true
			line = line[1:]
		} else if strings.HasPrefix(line, `\#`) || strings.HasPrefix(line, `\!`) {
			line = line[1:]
		}
		if strings.HasSuffix(line, "/") {
			r.dirOnly = true
			line = strings.TrimSuffix(line, "/")
		}
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "/") {
			r.anchored = true
			line = strings.TrimPrefix(line, "/")
		} else if strings.Contains(line, "/") {
			r.anchored = true
		}
		r.pattern = line
		out = append(out, r)
	}
	return out
}

func trimUnescapedSpaces(s string) string {
	for len(s) > 0 && s[len(s)-1] == ' ' {
		if len(s) >= 2 && s[len(s)-2] == '\\' {
			return s[:len(s)-2] + " "
		}
		s = s[:len(s)-1]
	}
	return s
}

func (r ignoreRule) match(rel string, isDir bool) bool {
	if r.dirOnly && !isDir {
		return false
	}
	sub := rel
	if r.base != "" {
		if !strings.HasPrefix(rel, r.base+"/") {
			return false
		}
		sub = strings.TrimPrefix(rel, r.base+"/")
	}
	if !r.anchored {
		return Match(r.pattern, path.Base(sub))
	}
	return Match(r.pattern, sub)
}
