package model

import (
	"cmp"
	"encoding/json"
	"slices"
)

type record struct {
	ID      string             `json:"id"`
	Kind    *string            `json:"kind,omitempty"`
	Title   *string            `json:"title,omitempty"`
	Fields  *map[string]string `json:"fields,omitempty"`
	Text    *string            `json:"text,omitempty"`
	Name    *string            `json:"name,omitempty"`
	Code    *string            `json:"code,omitempty"`
	Def     *string            `json:"def,omitempty"`
	Banned  *[]string          `json:"banned,omitempty"`
	Date    *string            `json:"date,omitempty"`
	Action  *string            `json:"action,omitempty"`
	Targets *[]string          `json:"targets,omitempty"`
	Note    *string            `json:"note,omitempty"`
	File    string             `json:"file"`
	Line    int                `json:"line"`
}
type dep struct {
	Package   string `json:"package"`
	Ecosystem string `json:"ecosystem"`
	License   string `json:"license"`
	ADR       string `json:"adr"`
	File      string `json:"file"`
	Line      int    `json:"line"`
}

func array(list []string) *[]string {
	if list == nil {
		list = []string{}
	}
	return &list
}

// harness:IF-050
func Export(p *Project) ([]byte, error) {
	out := struct {
		Entities     []record `json:"entities"`
		Cases        []record `json:"cases"`
		Terms        []record `json:"terms"`
		Changes      []record `json:"changes"`
		Dependencies []dep    `json:"dependencies"`
	}{[]record{}, []record{}, []record{}, []record{}, []dep{}}
	for _, doc := range p.Docs {
		for _, e := range doc.Entities {
			fields := e.Fields
			if fields == nil {
				fields = map[string]string{}
			}
			out.Entities = append(out.Entities, record{ID: e.ID, Kind: &e.Kind, Title: &e.Title, Fields: &fields, File: e.File, Line: e.Line})
		}
	}
	slices.SortStableFunc(out.Entities, func(a, b record) int { return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line)) })
	for _, v := range p.Cases {
		out.Cases = append(out.Cases, record{ID: v.ID, Text: &v.Text, File: v.File, Line: v.Line})
	}
	slices.SortFunc(out.Cases, func(a, b record) int { return cmp.Compare(a.ID, b.ID) })
	for _, v := range p.Terms {
		out.Terms = append(out.Terms, record{ID: v.ID, Name: &v.Name, Code: &v.Code, Def: &v.Def, Banned: array(v.Banned), File: v.File, Line: v.Line})
	}
	for _, v := range p.Changes {
		out.Changes = append(out.Changes, record{ID: v.ID, Date: &v.Date, Action: &v.Action, Targets: array(v.Targets), Note: &v.Note, File: v.File, Line: v.Line})
	}
	for _, v := range p.Dependencies {
		out.Dependencies = append(out.Dependencies, dep(v))
	}
	return json.Marshal(out)
}
