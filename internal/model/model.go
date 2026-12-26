package model

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

type Doc struct {
	Path     string
	Header   map[string]string
	Entities []*Entity
	Tables   []Table
	Headings []Heading
	Lines    []string
}
type Heading struct {
	Level int
	Text  string
	Line  int
}
type Entity struct {
	ID, Kind, Title string
	Level           int
	Fields          map[string]string
	Order           []string
	Items           []*Item
	Code            []CodeBlock
	File            string
	Line            int
	Raw             string
}
type Item struct {
	ID, Text string
	Line     int
	Children []*Item
}
type CodeBlock struct {
	Lang, Text string
	Line       int
}
type Table struct {
	Section string
	Header  []string
	Rows    []Row
	Line    int
}
type Row struct {
	Cells []string
	Line  int
}
type Diagnostic struct {
	File string
	Line int
	Msg  string
}

func (e *Entity) Field(key string) (string, bool) {
	value, exists := e.Fields[key]
	return value, exists
}
func (e *Entity) List(key string) []string { return SplitList(e.Fields[key]) }
func SplitList(v string) []string {
	var result []string
	for part := range strings.SplitSeq(v, ",") {
		if word := strings.TrimSpace(part); word != "" {
			result = append(result, word)
		}
	}
	return result
}

var (
	commas    = strings.NewReplacer("、", ",", "，", ",")
	heading   = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*$`)
	identity  = regexp.MustCompile(`^((FR|NFR|OQ|MOD|EXT|IF|EVT|FLOW|ADR|T|DEBT)-?[0-9]+)(?:\s+(.*))?$`)
	attribute = regexp.MustCompile(`^- ([a-zA-Z][a-zA-Z-]*):(?:\s(.*))?$`)
	criterion = regexp.MustCompile(`^(  )?- (AC-[^\s:]+):\s*(.*)$`)
	fenced    = regexp.MustCompile("^(" + strings.Repeat("`", 3) + "|~~~)\\s*(\\S*)")
	caseID    = regexp.MustCompile(`^AC-N?\d+-\d+/([NBE])\d+$`)
)

// harness:IF-001
func ParseMarkdown(path string, src []byte) (*Doc, []Diagnostic) {
	lines := strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n")
	doc := &Doc{Path: path, Lines: lines, Header: map[string]string{}}
	var issues []Diagnostic
	var active *Entity
	var table *Table
	var section string
	var attrs, header bool
	finish := func(end int) {
		if active != nil {
			active.Raw = strings.Join(lines[active.Line-1:end], "\n")
			active = nil
		}
	}
	for pos := 0; pos < len(lines); pos++ {
		raw, n := lines[pos], pos+1
		line := strings.TrimSpace(raw)
		if fence := fenced.FindStringSubmatch(line); fence != nil {
			attrs, table = false, nil
			pos++
			for pos < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[pos]), fence[1]) {
				pos++
			}
			if pos == len(lines) {
				issues = append(issues, Diagnostic{path, n, "代码块没有结束围栏"})
			} else if active != nil {
				active.Code = append(active.Code, CodeBlock{fence[2], strings.Join(lines[n:pos], "\n"), n})
			}
			continue
		}
		if h := heading.FindStringSubmatch(raw); h != nil {
			lvl, title := len(h[1]), h[2]
			header = lvl == 1 && len(doc.Headings) == 0
			doc.Headings = append(doc.Headings, Heading{lvl, title, n})
			table = nil
			if active != nil && lvl <= active.Level {
				finish(pos)
			}
			id := identity.FindStringSubmatch(title)
			attrs = id != nil && active == nil && lvl <= 4 && (lvl > 1 || id[2] == "ADR")
			if !attrs {
				section = title
				continue
			}
			active = &Entity{File: path, Line: n, Level: lvl, ID: id[1], Kind: id[2], Title: id[3], Fields: map[string]string{}}
			doc.Entities = append(doc.Entities, active)
			continue
		}
		ac := criterion.FindStringSubmatch(raw)
		if (header || attrs) && ac == nil {
			if match := attribute.FindStringSubmatch(raw); match != nil {
				k, v := match[1], strings.TrimSpace(match[2])
				if header {
					doc.Header[k] = v
				}
				if attrs {
					active.Order = append(active.Order, k)
					active.Fields[k] = v
				}
				continue
			}
		}
		if line == "" {
			table = nil
			header = header && len(doc.Header) == 0
			attrs = attrs && active.Level == 1 && len(active.Fields) == 0
			continue
		}
		header, attrs = false, false
		if line[0] == '|' {
			cells := strings.Split(strings.TrimSuffix(line[1:], "|"), "|")
			divider := true
			for j, s := range cells {
				cells[j] = strings.TrimSpace(s)
				divider = divider && strings.Trim(cells[j], " :-") == ""
			}
			if table == nil {
				doc.Tables = append(doc.Tables, Table{Section: section, Line: n, Header: cells})
				table = &doc.Tables[len(doc.Tables)-1]
			} else if !divider {
				table.Rows = append(table.Rows, Row{cells, n})
			}
			continue
		}
		table = nil
		if ac == nil || active == nil {
			continue
		}
		item := &Item{ID: ac[2], Text: ac[3], Line: n}
		switch {
		case ac[1] == "":
			active.Items = append(active.Items, item)
		case len(active.Items) == 0:
			issues = append(issues, Diagnostic{path, n, "用例 " + item.ID + " 不在任何验收标准之下"})
		default:
			parent := active.Items[len(active.Items)-1]
			parent.Children = append(parent.Children, item)
		}
	}
	finish(len(lines))
	if len(doc.Header) == 0 && len(doc.Entities) > 0 && doc.Entities[0].Level == 1 {
		maps.Copy(doc.Header, doc.Entities[0].Fields)
	}
	return doc, issues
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
