package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// IndexEntry 是全项目实体索引中的一条紧凑摘要（IF-077，AC-075-4）。
type IndexEntry struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"`
	Title   string   `json:"title"`
	Status  string   `json:"status,omitempty"`
	Release string   `json:"release,omitempty"`
	File    string   `json:"file"`
	Line    int      `json:"line"`
	Covers  []string `json:"covers,omitempty"`
	Depends []string `json:"depends,omitempty"`
}

// IndexOutput 是 harness index --format json 的顶层结构。
type IndexOutput struct {
	Total    int          `json:"total"`
	Entities []IndexEntry `json:"entities"`
}

// ContextEntity 是最小依赖锥中的一个实体正文记录。
type ContextEntity struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
	File  string `json:"file"`
	Line  int    `json:"line"`
	Raw   string `json:"raw"`
}

// ContextTerm 是正文中命中的统一语言术语定义。
type ContextTerm struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code,omitempty"`
	Def  string `json:"def"`
}

// ContextOutput 是 harness context <ID> 的结构化最小依赖锥输出（IF-077，AC-075-4）。
type ContextOutput struct {
	Target  ContextEntity   `json:"target"`
	Related []ContextEntity `json:"related"`
	Terms   []ContextTerm   `json:"terms,omitempty"`
}

var kindRank = map[string]int{
	"FR": 1, "NFR": 2, "OQ": 3, "MOD": 4, "IF": 5, "EVT": 6, "FLOW": 7, "EXT": 8, "ADR": 9, "T": 10, "DEBT": 11,
}

var (
	entityIDTokenRe = regexp.MustCompile(`\b(?:FR|NFR|OQ|MOD|EXT|IF|EVT|FLOW|ADR|T|DEBT)-\d+\b`)
	refFieldNames   = []string{
		"Covers", "Design", "Depends", "Flow", "Extends", "Relates",
		"Module", "Interfaces", "Interface", "Closed",
		"Publisher", "Subscribers", "Exempt-Cycle", "Replaces", "Replaced-By",
	}
)

type ctxNode struct {
	entity ContextEntity
	refs   []string
}

// Index 输出全项目全部活跃实体的紧凑摘要表（编号、类型、标题、状态、版本、覆盖与依赖边），支持 md 与 json（IF-077）。
//
// harness:IF-077
func Index(root, format string) ([]byte, error) {
	if format != "md" && format != "json" {
		return nil, fmt.Errorf("不支持的格式 %q，支持：md, json", format)
	}
	s, err := workspace.Load(root, workspace.LoadOptions{})
	if err != nil {
		return nil, err
	}
	entries := buildIndexEntries(s)
	if format == "json" {
		return encodeIndentJSON(IndexOutput{Total: len(entries), Entities: entries})
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 活跃实体索引（共 %d 个）\n\n", len(entries))
	b.WriteString("| 编号 | 类型 | 标题 | 状态 | 版本 | 覆盖 | 依赖 |\n|---|---|---|---|---|---|---|\n")
	for _, e := range entries {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s |\n",
			e.ID, e.Kind, escapeMDCell(e.Title), e.Status, e.Release,
			strings.Join(e.Covers, ", "), strings.Join(e.Depends, ", "))
	}
	return []byte(b.String()), nil
}

// Context 按追溯图提取目标实体的最小上下游依赖锥正文及正文中命中的术语定义，过滤无关历史条目，支持 md 与 json（IF-077）。
func Context(root, id, format string) ([]byte, error) {
	if format != "md" && format != "json" {
		return nil, fmt.Errorf("不支持的格式 %q，支持：md, json", format)
	}
	s, err := workspace.Load(root, workspace.LoadOptions{})
	if err != nil {
		return nil, err
	}
	id = strings.TrimSpace(id)
	if s.Project.ByID[id] == nil {
		return nil, fmt.Errorf("实体 %q 不存在于当前活跃产物中", id)
	}
	out := buildContext(s, id)
	if format == "json" {
		return encodeIndentJSON(out)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 上下文：%s %s\n\n", out.Target.ID, out.Target.Title)
	fmt.Fprintf(&b, "## 目标实体（%s:%d）\n\n%s\n", out.Target.File, out.Target.Line, out.Target.Raw)
	if len(out.Related) > 0 {
		b.WriteString("\n## 直接关联实体\n")
		for _, r := range out.Related {
			fmt.Fprintf(&b, "\n<!-- %s:%d -->\n%s\n", r.File, r.Line, r.Raw)
		}
	}
	if len(out.Terms) > 0 {
		b.WriteString("\n## 命中术语\n\n| 编号 | 术语 | 代码名 | 定义 |\n|---|---|---|---|\n")
		for _, tm := range out.Terms {
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", tm.ID, escapeMDCell(tm.Name), escapeMDCell(tm.Code), escapeMDCell(tm.Def))
		}
	}
	return []byte(b.String()), nil
}

func buildIndexEntries(s *workspace.Snapshot) []IndexEntry {
	out := make([]IndexEntry, 0, len(s.Project.ByID))
	for _, e := range s.Project.ByID {
		out = append(out, IndexEntry{
			ID:      e.ID,
			Kind:    e.Kind,
			Title:   e.Title,
			Status:  e.Fields["Status"],
			Release: e.Fields["Release"],
			File:    e.File,
			Line:    e.Line,
			Covers:  dedupStrings(append(e.List("Covers"), e.List("Relates")...)),
			Depends: dedupStrings(append(e.List("Depends"), e.List("Design")...)),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if ki, kj := kindRank[out[i].Kind], kindRank[out[j].Kind]; ki != kj {
			return ki < kj
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func buildContext(s *workspace.Snapshot, targetID string) ContextOutput {
	acOwner := map[string]string{}
	nodes := make(map[string]ctxNode, len(s.Project.ByID))
	for _, e := range s.Project.ByID {
		for _, it := range e.Items {
			acOwner[it.ID] = e.ID
		}
		var refs []string
		for _, f := range refFieldNames {
			refs = append(refs, e.List(f)...)
		}
		for _, f := range []string{"Steps", "Exempt-Stability"} {
			if v := e.Fields[f]; v != "" {
				refs = append(refs, entityIDTokenRe.FindAllString(v, -1)...)
			}
		}
		nodes[e.ID] = ctxNode{
			entity: ContextEntity{
				ID:    e.ID,
				Kind:  e.Kind,
				Title: e.Title,
				File:  e.File,
				Line:  e.Line,
				Raw:   strings.TrimRight(e.Raw, "\n"),
			},
			refs: dedupStrings(refs),
		}
	}
	target := nodes[targetID]
	relatedMap := map[string]ContextEntity{}
	for _, ref := range target.refs {
		if own, ok := acOwner[ref]; ok {
			ref = own
		}
		if ref != targetID {
			if n, ok := nodes[ref]; ok {
				relatedMap[ref] = n.entity
			}
		}
	}
	// 任务视角仅取自身依赖锥，避免拉入其他无关任务；其他实体取双向直接邻居（AC-075-4/N1、B1）。
	if target.entity.Kind != "T" {
		for id, n := range nodes {
			if id == targetID {
				continue
			}
			for _, ref := range n.refs {
				if own, ok := acOwner[ref]; ok {
					ref = own
				}
				if ref == targetID {
					relatedMap[id] = n.entity
					break
				}
			}
		}
	}
	related := make([]ContextEntity, 0, len(relatedMap))
	for _, ent := range relatedMap {
		related = append(related, ent)
	}
	sort.Slice(related, func(i, j int) bool {
		if ki, kj := kindRank[related[i].Kind], kindRank[related[j].Kind]; ki != kj {
			return ki < kj
		}
		return related[i].ID < related[j].ID
	})
	var corpus strings.Builder
	corpus.WriteString(target.entity.Raw)
	for _, r := range related {
		corpus.WriteString("\n")
		corpus.WriteString(r.Raw)
	}
	text := corpus.String()
	seenTerm := map[string]bool{}
	var terms []ContextTerm
	for _, tm := range s.Project.Terms {
		if seenTerm[tm.ID] {
			continue
		}
		if (tm.ID != "" && strings.Contains(text, tm.ID)) ||
			(tm.Name != "" && strings.Contains(text, tm.Name)) ||
			(tm.Code != "" && strings.Contains(text, tm.Code)) {
			seenTerm[tm.ID] = true
			terms = append(terms, ContextTerm{ID: tm.ID, Name: tm.Name, Code: tm.Code, Def: tm.Def})
		}
	}
	sort.Slice(terms, func(i, j int) bool { return terms[i].ID < terms[j].ID })
	return ContextOutput{Target: target.entity, Related: related, Terms: terms}
}

func dedupStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, v := range in {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func escapeMDCell(s string) string {
	return strings.ReplaceAll(strings.TrimSpace(s), "|", `\|`)
}

func encodeIndentJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
