// Package model 把 Markdown 产物解析为实体并组装为项目模型（MOD-03）。
// 格式定义见 docs/architecture/formats.md。只做结构解析，不做规则判断。
package model

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Doc 是一个已解析的 Markdown 文件。
type Doc struct {
	Path     string
	Header   map[string]string // 文件头字段，如 Status、Current-Release
	Entities []*Entity
	Tables   []Table
	Headings []Heading
	Lines    []string // 原始行，规则按行号取文本时使用
}

// Heading 是文件中的任意标题。
type Heading struct {
	Level int
	Text  string
	Line  int
}

// Entity 是带编号的标题及其字段、列表项和代码块。
type Entity struct {
	ID     string // 按书写原样保存，格式是否合法由规则判断
	Kind   string // 编号前缀：FR、NFR、OQ、MOD、EXT、IF、EVT、FLOW、ADR、T、DEBT
	Title  string
	Level  int
	Fields map[string]string
	Order  []string // 字段书写顺序
	Items  []*Item
	Code   []CodeBlock
	File   string
	Line   int
	Raw    string // 标题到实体范围结束的全部文本
}

// Item 是实体内形如 "- AC-001-1: 文字" 的列表项，Children 为其下缩进两格的用例。
type Item struct {
	ID       string
	Text     string
	Line     int
	Children []*Item
}

// CodeBlock 是围栏代码块。
type CodeBlock struct {
	Lang string
	Text string
	Line int // 开始围栏所在行
}

// Table 是 Markdown 表格；Section 为表格所在的最近一级标题。
type Table struct {
	Section string
	Header  []string
	Rows    []Row
	Line    int
}

// Row 是表格的一行数据。
type Row struct {
	Cells []string
	Line  int
}

// Diagnostic 是解析或组装阶段发现的结构问题。
type Diagnostic struct {
	File string
	Line int
	Msg  string
}

// Field 返回字段值及其是否存在。
func (e *Entity) Field(key string) (string, bool) {
	v, ok := e.Fields[key]
	return v, ok
}

// List 把逗号分隔的字段值拆为列表；空值返回空列表。
func (e *Entity) List(key string) []string {
	return SplitList(e.Fields[key])
}

// SplitList 按英文逗号拆分并去掉空白与空项。
func SplitList(v string) []string {
	var out []string
	for _, s := range strings.Split(v, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

var (
	headingRe = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*$`)
	// 宽松匹配编号，格式错误（如 FR-3、FR003）也识别为实体，交给规则报告。
	entityRe = regexp.MustCompile(`^(FR|NFR|OQ|MOD|EXT|IF|EVT|FLOW|ADR|T|DEBT)(-?\d+)(?:\s+(.*))?$`)
	fieldRe  = regexp.MustCompile(`^- ([A-Za-z][A-Za-z-]*):(?:\s(.*))?$`)
	itemRe   = regexp.MustCompile(`^- (AC-[^:\s]+):\s*(.*)$`)
	childRe  = regexp.MustCompile(`^  - (AC-[^:\s]+):\s*(.*)$`)
	fenceRe  = regexp.MustCompile("^(```|~~~)\\s*(\\S*)")
)

// ParseMarkdown 把单个 Markdown 文件解析为实体列表，同时保留表格行和代码块（IF-001）。
//
// harness:IF-001
func ParseMarkdown(path string, src []byte) (*Doc, []Diagnostic) {
	text := strings.ReplaceAll(string(src), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	d := &Doc{Path: path, Header: map[string]string{}, Lines: lines}
	var diags []Diagnostic

	var cur *Entity
	var curItem *Item
	var table *Table
	inFields := false
	headerState := 0 // 0 未见标题；1 见到一级标题，等待文件头字段；2 文件头字段中；3 结束
	section := ""
	inCode := false
	var code *CodeBlock
	var codeLines []string
	fence := ""

	closeEntity := func(end int) {
		if cur == nil {
			return
		}
		cur.Raw = strings.Join(lines[cur.Line-1:end], "\n")
		cur = nil
		curItem = nil
	}

	for i, line := range lines {
		ln := i + 1
		if inCode {
			if strings.HasPrefix(strings.TrimSpace(line), fence) {
				inCode = false
				code.Text = strings.Join(codeLines, "\n")
				if cur != nil {
					cur.Code = append(cur.Code, *code)
				}
				code = nil
			} else {
				codeLines = append(codeLines, line)
			}
			continue
		}
		if m := fenceRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			inCode, fence = true, m[1]
			code = &CodeBlock{Lang: m[2], Line: ln}
			codeLines = nil
			inFields, table = false, nil
			continue
		}
		if m := headingRe.FindStringSubmatch(line); m != nil {
			level := len(m[1])
			d.Headings = append(d.Headings, Heading{Level: level, Text: m[2], Line: ln})
			table = nil
			if cur != nil && level <= cur.Level {
				closeEntity(i)
			}
			if level == 1 && headerState == 0 {
				headerState = 1
			} else if headerState < 3 {
				headerState = 3
			}
			// 实体标题为二到四级；一级标题只有 ADR 文件（一文件一条）是实体。
			em := entityRe.FindStringSubmatch(m[2])
			if em != nil && (level > 4 || (level == 1 && em[1] != "ADR")) {
				em = nil
			}
			if em != nil && cur == nil {
				cur = &Entity{
					ID: em[1] + em[2], Kind: em[1], Title: em[3], Level: level,
					Fields: map[string]string{}, File: path, Line: ln,
				}
				d.Entities = append(d.Entities, cur)
				inFields = true
				// 一级标题实体（ADR 文件）的字段同时是文件头。
				if level != 1 {
					headerState = 3
				}
			} else {
				inFields = false
				section = m[2]
			}
			continue
		}
		if fm := fieldRe.FindStringSubmatch(line); fm != nil && (inFields || headerState == 1 || headerState == 2) && !itemRe.MatchString(line) {
			if headerState == 1 || headerState == 2 {
				d.Header[fm[1]] = strings.TrimSpace(fm[2])
				headerState = 2
			}
			if inFields && cur != nil {
				cur.Fields[fm[1]] = strings.TrimSpace(fm[2])
				cur.Order = append(cur.Order, fm[1])
			}
			continue
		}
		if strings.TrimSpace(line) == "" {
			// 一级标题与文件头字段之间允许一个空行。
			if headerState == 2 {
				headerState = 3
			}
			if inFields && cur != nil && (len(cur.Fields) > 0 || cur.Level != 1) {
				inFields = false
			}
			table = nil
			continue
		}
		if headerState == 1 || headerState == 2 {
			headerState = 3
		}
		inFields = false
		if strings.HasPrefix(strings.TrimSpace(line), "|") {
			cells := splitRow(line)
			if table == nil {
				d.Tables = append(d.Tables, Table{Section: section, Header: cells, Line: ln})
				table = &d.Tables[len(d.Tables)-1]
			} else if !isSeparator(cells) {
				table.Rows = append(table.Rows, Row{Cells: cells, Line: ln})
			}
			continue
		}
		table = nil
		if cur != nil {
			if m := itemRe.FindStringSubmatch(line); m != nil {
				curItem = &Item{ID: m[1], Text: m[2], Line: ln}
				cur.Items = append(cur.Items, curItem)
				continue
			}
			if m := childRe.FindStringSubmatch(line); m != nil {
				if curItem == nil {
					diags = append(diags, Diagnostic{path, ln, fmt.Sprintf("用例 %s 不在任何验收标准之下", m[1])})
					continue
				}
				curItem.Children = append(curItem.Children, &Item{ID: m[1], Text: m[2], Line: ln})
				continue
			}
		}
	}
	if inCode {
		diags = append(diags, Diagnostic{path, code.Line, "代码块没有结束围栏"})
	}
	closeEntity(len(lines))
	// 一级标题实体（ADR）的文件头取实体字段。
	if len(d.Header) == 0 && len(d.Entities) > 0 && d.Entities[0].Level == 1 {
		for k, v := range d.Entities[0].Fields {
			d.Header[k] = v
		}
	}
	return d, diags
}

func splitRow(line string) []string {
	s := strings.TrimSpace(line)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	parts := strings.Split(s, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func isSeparator(cells []string) bool {
	for _, c := range cells {
		if strings.Trim(c, "-: ") != "" {
			return false
		}
	}
	return true
}

const DependenciesFile = "docs/dependencies.md"

type Project struct {
	Docs         []*Doc
	ByID         map[string]*Entity
	ByKind       map[string][]*Entity
	Cases        map[string]*Case
	Terms        []Term
	Changes      []Change
	Dependencies []Dependency
}
type Case struct {
	ID                  string
	Category            byte
	AC, Req, Text, File string
	Line                int
}
type Dependency struct {
	Package, Ecosystem, License, ADR, File string
	Line                                   int
}
type Change struct {
	ID, Date, Action string
	Targets          []string
	Note, File       string
	Line             int
}
type Term struct {
	ID, Name, Code, Def string
	Banned              []string
	File                string
	Line                int
}

var (
	commas = strings.NewReplacer("、", ",", "，", ",")
	caseID = regexp.MustCompile(`^AC-N?\d+-\d+/([NBE])\d+$`)
)

func (p *Project) tables(d *Doc) {
	for _, t := range d.Tables {
		if len(t.Header) == 0 {
			continue
		}
		deps := d.Path == DependenciesFile && len(t.Header) >= 4 && t.Header[0] == "包"
		for _, r := range t.Rows {
			var col [5]string
			copy(col[:], r.Cells)
			a, b, c, v, w := col[0], col[1], col[2], col[3], col[4]
			switch {
			case deps:
				p.Dependencies = append(p.Dependencies, Dependency{a, b, c, v, d.Path, r.Line})
			case strings.HasPrefix(a, "TERM"):
				banned := SplitList(commas.Replace(w))
				p.Terms = append(p.Terms, Term{a, b, c, v, banned, d.Path, r.Line})
			case strings.HasPrefix(a, "CHG"):
				p.Changes = append(p.Changes, Change{a, b, c, SplitList(v), w, d.Path, r.Line})
			}
		}
	}
}

// harness:IF-002
func Build(docs []*Doc) (*Project, []Diagnostic) {
	p := &Project{Docs: docs, Cases: make(map[string]*Case), ByKind: make(map[string][]*Entity), ByID: make(map[string]*Entity)}
	var issues []Diagnostic
	for _, doc := range docs {
		p.tables(doc)
		for _, e := range doc.Entities {
			p.ByKind[e.Kind] = append(p.ByKind[e.Kind], e)
			if first := p.ByID[e.ID]; first == nil {
				p.ByID[e.ID] = e
			} else {
				issues = append(issues, Diagnostic{e.File, e.Line, fmt.Sprintf("编号 %s 重复，首次定义在 %s:%d", e.ID, first.File, first.Line)})
			}
			for _, ac := range e.Items {
				for _, item := range ac.Children {
					id := item.ID
					if p.Cases[id] != nil {
						issues = append(issues, Diagnostic{e.File, item.Line, "用例编号 " + id + " 重复"})
						continue
					}
					test := &Case{Req: e.ID, AC: ac.ID, ID: id, File: e.File, Line: item.Line, Text: item.Text}
					if m := caseID.FindStringSubmatch(id); m != nil {
						test.Category = m[1][0]
					}
					p.Cases[id] = test
				}
			}
		}
	}
	for _, group := range p.ByKind {
		slices.SortStableFunc(group, func(a, b *Entity) int { return strings.Compare(a.ID, b.ID) })
	}
	return p, issues
}
