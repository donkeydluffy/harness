// Package custom 把 harness.json 的 rules 构造为规则（MOD-17，FR-046、FR-046）：required、enum、ref、forbid 四类声明式规则
// 与 command 外部命令规则（ADR-023），校验编号、样本与批准前检查登记。
package custom

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// Def 是一条自定义规则的声明（IF-036）。
type Def struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	Entity     string   `json:"entity"`
	Paths      []string `json:"paths"`
	Field      string   `json:"field"`
	Values     []string `json:"values"`
	Pattern    string   `json:"pattern"`
	Message    string   `json:"message"`
	Samples    string   `json:"samples"`
	ApproveFor []string `json:"approveFor"`
	Command    string   `json:"command"` // command：在项目根以 sh -c 运行
	Files      []string `json:"files"`   // command：命令用到的脚本文件 glob，内容纳入锁文件（AC-046-3）
	Timeout    int      `json:"timeout"` // command：秒，默认 30
}

var (
	Kinds     = []string{"required", "enum", "ref", "forbid", "command"}
	UnitKinds = []string{"requirement", "design", "adr", "task", "body"}
	validID   = regexp.MustCompile(`^[a-z][a-z0-9-]*\.[0-9]{2,}$`)
)

// Rule 是由声明构造的规则。
type Rule struct {
	Def  Def
	re   *regexp.Regexp
	root string // command 规则运行的目录：项目根；运行样本时也在项目根，只换标准输入
}

func (r *Rule) ID() string       { return r.Def.ID }
func (r *Rule) Covers() []string { return nil }
func (r *Rule) describe(message string) string {
	if r.Def.Message == "" {
		return message
	}
	return message + "：" + r.Def.Message
}
func (r *Rule) Fix() string { return r.describe("按项目规则 " + r.ID() + " 修改") }

// Check 按规则类型检查快照。
func (r *Rule) Check(s *workspace.Snapshot) []engine.Violation {
	d := r.Def
	var out []engine.Violation
	add := func(file string, line int, format string, a ...any) {
		msg := fmt.Sprintf(format, a...)
		if d.Message != "" {
			msg += "：" + d.Message
		}
		out = append(out, engine.Violation{File: file, Line: line, Msg: msg})
	}
	if d.Kind == "command" {
		return r.execute(s)
	}
	if d.Kind == "forbid" {
		for _, f := range files(s.Root, d.Paths) {
			b, err := os.ReadFile(filepath.Join(s.Root, f))
			if err != nil {
				continue
			}
			sc := bufio.NewScanner(bytes.NewReader(b))
			sc.Buffer(make([]byte, 1024*1024), 1024*1024)
			for n := 1; sc.Scan(); n++ {
				if r.re.MatchString(sc.Text()) {
					add(f, n, "命中禁用模式 %s", d.Pattern)
				}
			}
		}
		return out
	}
	for _, e := range s.Project.ByKind[d.Entity] {
		v := strings.TrimSpace(e.Fields[d.Field])
		switch d.Kind {
		case "required":
			if v == "" {
				add(e.File, e.Line, "%s 缺少字段 %s", e.ID, d.Field)
			}
		case "enum":
			if v != "" && !contains(d.Values, v) {
				add(e.File, e.Line, "%s 的 %s 为 %s，不在允许的取值 %s 中", e.ID, d.Field, v, strings.Join(d.Values, ", "))
			}
		case "ref":
			for _, id := range e.List(d.Field) {
				if s.Project.ByID[id] == nil {
					add(e.File, e.Line, "%s 的 %s 引用的 %s 不存在", e.ID, d.Field, id)
				}
			}
		}
	}
	return out
}

// files 返回项目中匹配 globs 的文件（不含 .git 与 .harness），按路径排序。
func files(root string, globs []string) []string {
	var out []string
	filepath.WalkDir(root, func(p string, de fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if de.IsDir() {
			if rel == ".git" || rel == ".harness" {
				return filepath.SkipDir
			}
			return nil
		}
		if workspace.MatchAny(globs, rel) {
			out = append(out, rel)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func issue(id, msg string) engine.Violation {
	return engine.Violation{File: workspace.ConfigFile, Line: 1, Rule: cmp.Or(id, "custom"), Msg: msg, Fix: "按 docs/architecture/formats.md 第 6 节修改 harness.json 的 rules，确认后运行 harness lock"}
}
func (r *Rule) validate(reserved, seen map[string]bool) string {
	d := r.Def
	var reasons []string
	reject := func(reason string) { reasons = append(reasons, reason) }
	area, _, _ := strings.Cut(d.ID, ".")
	switch {
	case !validID.MatchString(d.ID):
		reject("编号须为 <项目前缀>.<两位以上序号>，如 acme.01")
	case reserved[area]:
		reject("前缀 " + area + " 与内置规则冲突，换用项目自己的前缀")
	case seen[d.ID]:
		reject("编号重复")
	}
	seen[d.ID] = true
	switch d.Kind {
	case "command":
		if strings.TrimSpace(d.Command) == "" {
			reject("command 规则须写 command")
		}
		if d.Timeout < 0 {
			reject("timeout 不能为负数")
		}
	case "forbid":
		if d.Pattern == "" || len(d.Paths) == 0 {
			reject("forbid 规则须写 paths 与 pattern")
		} else {
			pattern, e := regexp.Compile(d.Pattern)
			if e != nil {
				reject("pattern 不是有效的正则：" + e.Error())
			}
			r.re = pattern
		}
	case "enum", "ref", "required":
		if d.Field == "" || d.Entity == "" {
			reject(d.Kind + " 规则须写 entity 与 field")
		}
		if d.Kind == "enum" && len(d.Values) == 0 {
			reject("enum 规则须写 values")
		}
	default:
		reject(fmt.Sprintf("类型 %q 不支持，可用类型：%s", d.Kind, strings.Join(Kinds, ", ")))
	}
	for _, key := range d.ApproveFor {
		if !slices.Contains(UnitKinds, key) {
			reject(fmt.Sprintf("approveFor 中的批准单位类型 %q 不存在，可用类型：%s", key, strings.Join(UnitKinds, ", ")))
		}
	}
	if d.Samples == "" {
		reject("须写 samples（含 violation/ 与 ok/ 两个样本项目的目录）")
	}
	return strings.Join(reasons, "；")
}

// harness:IF-036
func Load(s *workspace.Snapshot, builtin []string) ([]engine.Rule, []engine.Violation) {
	reserved, seen := map[string]bool{}, map[string]bool{}
	for _, key := range builtin {
		prefix, _, _ := strings.Cut(key, ".")
		reserved[prefix] = true
	}
	var valid []engine.Rule
	var faults []engine.Violation
	for n, data := range s.Config.Rules {
		r := &Rule{root: s.Root}
		if e := json.Unmarshal(data, &r.Def); e != nil {
			faults = append(faults, issue("", fmt.Sprintf("rules 第 %d 项无法解析：%v", n+1, e)))
		} else if why := r.validate(reserved, seen); why != "" {
			label := cmp.Or(r.ID(), fmt.Sprintf("第 %d 项", n+1))
			faults = append(faults, issue(r.ID(), "自定义规则 "+label+" 定义有误："+why))
		} else {
			valid = append(valid, r)
		}
	}
	return valid, faults
}

// Verify 用每条规则的样本运行 IF-013；样本缺失、违规样本未报告或合规样本被报告时返回违规（AC-046-4）。
func Verify(root string, rules []engine.Rule) []engine.Violation {
	var bad []engine.Violation
	for _, r := range rules {
		cr, ok := r.(*Rule)
		if !ok {
			continue
		}
		dir := filepath.Join(root, filepath.FromSlash(cr.Def.Samples))
		var samples []engine.Sample
		var missing []string
		for _, sub := range []string{"violation", "ok"} {
			p := filepath.Join(dir, sub)
			if st, err := os.Stat(p); err != nil || !st.IsDir() {
				missing = append(missing, cr.Def.Samples+"/"+sub)
				continue
			}
			s, err := workspace.Load(p, workspace.LoadOptions{})
			if err != nil {
				bad = append(bad, issue(cr.Def.ID, fmt.Sprintf("自定义规则 %s 的样本 %s/%s 无法加载：%v", cr.Def.ID, cr.Def.Samples, sub, err)))
				continue
			}
			samples = append(samples, engine.Sample{Name: sub, Snapshot: s, WantViolation: sub == "violation"})
		}
		if len(missing) > 0 {
			bad = append(bad, issue(cr.Def.ID, fmt.Sprintf("自定义规则 %s 缺少样本 %s，判定规则失效", cr.Def.ID, strings.Join(missing, "、"))))
			continue
		}
		if err := engine.Verify(r, samples); err != nil {
			bad = append(bad, issue(cr.Def.ID, fmt.Sprintf("%v，判定规则失效", err)))
		}
	}
	return bad
}

// ApproveChecks 返回登记在某类批准单位上的规则编号。
func ApproveChecks(rules []engine.Rule, kind string) []string {
	var out []string
	for _, r := range rules {
		if cr, ok := r.(*Rule); ok && contains(cr.Def.ApproveFor, kind) {
			out = append(out, cr.Def.ID)
		}
	}
	return out
}

func contains(list []string, x string) bool {
	for _, v := range list {
		if v == x {
			return true
		}
	}
	return false
}
