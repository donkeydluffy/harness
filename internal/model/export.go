package model

import (
	"encoding/json"
	"sort"
)

type exportEntity struct {
	ID     string            `json:"id"`
	Kind   string            `json:"kind"`
	Title  string            `json:"title"`
	Fields map[string]string `json:"fields"`
	File   string            `json:"file"`
	Line   int               `json:"line"`
}

type exportCase struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	File string `json:"file"`
	Line int    `json:"line"`
}

type exportTerm struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Code   string   `json:"code"`
	Def    string   `json:"def"`
	Banned []string `json:"banned"`
	File   string   `json:"file"`
	Line   int      `json:"line"`
}

type exportChange struct {
	ID      string   `json:"id"`
	Date    string   `json:"date"`
	Action  string   `json:"action"`
	Targets []string `json:"targets"`
	Note    string   `json:"note"`
	File    string   `json:"file"`
	Line    int      `json:"line"`
}

type exportDependency struct {
	Package   string `json:"package"`
	Ecosystem string `json:"ecosystem"`
	License   string `json:"license"`
	ADR       string `json:"adr"`
	File      string `json:"file"`
	Line      int    `json:"line"`
}

type export struct {
	Entities     []exportEntity     `json:"entities"`
	Cases        []exportCase       `json:"cases"`
	Terms        []exportTerm       `json:"terms"`
	Changes      []exportChange     `json:"changes"`
	Dependencies []exportDependency `json:"dependencies"`
}

// Export 把项目模型序列化为外部命令规则的标准输入（formats.md 第 11 节，IF-050）。
// 实体按文件与行号排序，依赖白名单按书写顺序，用例按编号排序，map 的键由 encoding/json 排序，同一模型两次输出逐字节一致。
//
// harness:IF-050
func Export(p *Project) ([]byte, error) {
	out := export{Entities: []exportEntity{}, Cases: []exportCase{}, Terms: []exportTerm{}, Changes: []exportChange{}, Dependencies: []exportDependency{}}
	for _, d := range p.Docs {
		for _, e := range d.Entities {
			f := e.Fields
			if f == nil {
				f = map[string]string{}
			}
			out.Entities = append(out.Entities, exportEntity{e.ID, e.Kind, e.Title, f, e.File, e.Line})
		}
	}
	sort.SliceStable(out.Entities, func(i, j int) bool {
		a, b := out.Entities[i], out.Entities[j]
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	for _, c := range p.Cases {
		out.Cases = append(out.Cases, exportCase{c.ID, c.Text, c.File, c.Line})
	}
	sort.Slice(out.Cases, func(i, j int) bool { return out.Cases[i].ID < out.Cases[j].ID })
	for _, t := range p.Terms {
		out.Terms = append(out.Terms, exportTerm{t.ID, t.Name, t.Code, t.Def, nonNil(t.Banned), t.File, t.Line})
	}
	for _, c := range p.Changes {
		out.Changes = append(out.Changes, exportChange{c.ID, c.Date, c.Action, nonNil(c.Targets), c.Note, c.File, c.Line})
	}
	for _, d := range p.Dependencies {
		out.Dependencies = append(out.Dependencies, exportDependency{d.Package, d.Ecosystem, d.License, d.ADR, d.File, d.Line})
	}
	return json.Marshal(out)
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
