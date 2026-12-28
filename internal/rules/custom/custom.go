package custom

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	Kinds     = []string{"required", "enum", "ref", "forbid", "command"}
	UnitKinds = []string{"requirement", "design", "adr", "task", "body"}
	validID   = regexp.MustCompile(`^[a-z][a-z0-9-]*\.[0-9]{2,}$`)
)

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
	Command    string   `json:"command"`
	Files      []string `json:"files"`
	Timeout    int      `json:"timeout"`
}
type Rule struct {
	Def  Def
	re   *regexp.Regexp
	root string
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
func ApproveChecks(rules []engine.Rule, kind string) []string {
	var ids []string
	for _, v := range rules {
		if r, ok := v.(*Rule); ok && slices.Contains(r.Def.ApproveFor, kind) {
			ids = append(ids, r.ID())
		}
	}
	return ids
}
func Verify(root string, rules []engine.Rule) []engine.Violation {
	var problems []engine.Violation
	for _, v := range rules {
		r, ok := v.(*Rule)
		if !ok {
			continue
		}
		var cases []engine.Sample
		var absent []string
		report := func(msg string) { problems = append(problems, issue(r.ID(), msg)) }
		for _, label := range []string{"violation", "ok"} {
			name := r.Def.Samples + "/" + label
			dir := filepath.Join(root, filepath.FromSlash(r.Def.Samples), label)
			if st, e := os.Stat(dir); e != nil || !st.IsDir() {
				absent = append(absent, name)
				continue
			}
			view, e := workspace.Load(dir, workspace.LoadOptions{})
			if e != nil {
				report(fmt.Sprintf("自定义规则 %s 的样本 %s 无法加载：%v", r.ID(), name, e))
			} else {
				cases = append(cases, engine.Sample{Name: label, Snapshot: view, WantViolation: label == "violation"})
			}
		}
		if len(absent) > 0 {
			report("自定义规则 " + r.ID() + " 缺少样本 " + strings.Join(absent, "、") + "，判定规则失效")
		} else if e := engine.Verify(v, cases); e != nil {
			report(e.Error() + "，判定规则失效")
		}
	}
	return problems
}
func files(root string, globs []string) []string {
	var paths []string
	filepath.WalkDir(root, func(path string, f fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name, _ := filepath.Rel(root, path)
		name = filepath.ToSlash(name)
		if f.IsDir() {
			if name == ".harness" || name == ".git" {
				return filepath.SkipDir
			}
		} else if workspace.MatchAny(globs, name) {
			paths = append(paths, name)
		}
		return nil
	})
	slices.Sort(paths)
	return paths
}
func (r *Rule) Check(s *workspace.Snapshot) []engine.Violation {
	d := r.Def
	var result []engine.Violation
	emit := func(path string, line int, text string) {
		result = append(result, engine.Violation{File: path, Line: line, Msg: r.describe(text)})
	}
	switch d.Kind {
	case "command":
		return r.execute(s)
	case "forbid":
		for _, path := range files(s.Root, d.Paths) {
			raw, e := os.ReadFile(filepath.Join(s.Root, path))
			if e != nil {
				continue
			}
			lines := bufio.NewScanner(bytes.NewReader(raw))
			lines.Buffer(nil, 1<<20)
			for n := 1; lines.Scan(); n++ {
				if r.re.Match(lines.Bytes()) {
					emit(path, n, "命中禁用模式 "+d.Pattern)
				}
			}
		}
	default:
		for _, ent := range s.Project.ByKind[d.Entity] {
			value := strings.TrimSpace(ent.Fields[d.Field])
			prefix := ent.ID + " 的 " + d.Field
			switch {
			case d.Kind == "required" && value == "":
				emit(ent.File, ent.Line, ent.ID+" 缺少字段 "+d.Field)
			case d.Kind == "enum" && value != "" && !slices.Contains(d.Values, value):
				emit(ent.File, ent.Line, prefix+" 为 "+value+"，不在允许的取值 "+strings.Join(d.Values, ", ")+" 中")
			case d.Kind == "ref":
				for _, key := range ent.List(d.Field) {
					if s.Project.ByID[key] == nil {
						emit(ent.File, ent.Line, prefix+" 引用的 "+key+" 不存在")
					}
				}
			}
		}
	}
	return result
}
