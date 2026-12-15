package builtin

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// evt04：校验纳入范围且非计划中的领域事件 EVT-n 在所属发布方模块源码中存在唯一有效 harness:EVT-n 锚点，
// 且独立事件快照 docs/architecture/events.txt 与源码、设计文档 Payload 签名规范化一致；
// 沿用未来版本（Release > Current-Release）与 Todo 任务计划中豁免策略（AC-072-4，ADR-044）。
type evt04 struct{}

func (evt04) ID() string          { return "evt.04" }
func (evt04) Covers() []string    { return []string{"AC-072-4"} }
func (evt04) Needs() engine.Input { return engine.InputSources }
func (evt04) Fix() string {
	return "在发布方模块源码中为领域事件添加唯一 // harness:EVT-n（Python 为 # harness:EVT-n）锚点，运行 harness snapshot 更新 docs/architecture/events.txt，并保持与 docs/architecture/events.md 的 Payload 签名一致"
}

func (evt04) Check(s *workspace.Snapshot) []engine.Violation {
	evts := archEntities(s, "EVT")
	anchorsList := s.EventAnchors()
	snap, snapOK := s.Events()
	if s.EventsDoc() == nil && len(evts) == 0 && len(anchorsList) == 0 && !snapOK {
		return nil
	}

	anchors := map[string][]lang.Decl{}
	for _, d := range anchorsList {
		anchors[d.ID] = append(anchors[d.ID], d)
	}
	var out []engine.Violation
	design := map[string]*model.Entity{}
	plan := planned(s)

	// 1. 源码锚点存在性、唯一性与发布方路径归属
	for _, e := range evts {
		design[e.ID] = e
		if !effective(e) {
			continue
		}
		var pubMods []*model.Entity
		hasAnalyzable := false
		for _, pid := range e.List("Publisher") {
			if m := s.Project.ByID[pid]; m != nil && effective(m) {
				pubMods = append(pubMods, m)
				if analyzable(s, m) {
					hasAnalyzable = true
				}
			}
		}
		if len(pubMods) == 0 || !hasAnalyzable || plan[e.ID] || futureReleaseOnly(s, e) {
			continue
		}
		ds := anchors[e.ID]
		switch {
		case len(ds) == 0:
			out = append(out, at(e, "%s 在代码中没有锚点 harness:%s", e.ID, e.ID))
		case len(ds) > 1:
			var where []string
			for _, d := range ds {
				where = append(where, fmt.Sprintf("%s:%d", d.File, d.Line))
			}
			for _, d := range ds {
				out = append(out, engine.Violation{File: d.File, Line: d.Line, Msg: fmt.Sprintf("%s 有 %d 个锚点：%s", e.ID, len(ds), strings.Join(where, "、"))})
			}
		default:
			inPub := false
			for _, m := range pubMods {
				if workspace.MatchAny(m.List("Paths"), ds[0].File) {
					inPub = true
					break
				}
			}
			if !inPub {
				out = append(out, engine.Violation{File: ds[0].File, Line: ds[0].Line,
					Msg: fmt.Sprintf("%s 的发布方为 %s，锚点却位于发布方路径之外", e.ID, e.Fields["Publisher"])})
			}
		}
	}

	// 2. 未知或无效的事件锚点
	var anchorIDs []string
	for id := range anchors {
		anchorIDs = append(anchorIDs, id)
	}
	sort.Strings(anchorIDs)
	for _, id := range anchorIDs {
		for _, d := range anchors[id] {
			switch {
			case design[id] == nil:
				out = append(out, engine.Violation{File: d.File, Line: d.Line, Msg: "锚点引用的 " + id + " 不在领域事件设计中"})
			case d.Signature == "":
				out = append(out, engine.Violation{File: d.File, Line: d.Line, Msg: id + " 的锚点下一行不是有效的事件类型声明"})
			}
		}
	}

	// 3. 独立快照 docs/architecture/events.txt 与源码提取结果一致
	want := s.ExtractEvents()
	if !snapOK {
		if len(want) > 0 {
			out = append(out, engine.Violation{File: workspace.EventsFile, Line: 1, Msg: "源码中有领域事件锚点，但没有事件快照文件 " + workspace.EventsFile})
		}
	} else {
		ids := map[string]bool{}
		for id := range want {
			ids[id] = true
		}
		for id := range snap {
			ids[id] = true
		}
		var sorted []string
		for id := range ids {
			sorted = append(sorted, id)
		}
		sort.Strings(sorted)
		for _, id := range sorted {
			code, recorded := want[id], snap[id]
			msg := ""
			switch {
			case code == recorded:
				continue
			case recorded == "":
				msg = id + " 在源码中有锚点，事件快照中没有"
			case code == "":
				msg = id + " 在事件快照中，源码中已没有它的锚点"
			default:
				msg = id + " 的事件快照与源码不一致：快照为 " + recorded + "，源码为 " + code
			}
			out = append(out, engine.Violation{File: workspace.EventsFile, Line: eventSnapshotLine(s, id), Msg: msg})
		}
	}

	// 4. 设计文档 Payload 签名与源码/快照签名规范化一致
	for _, e := range evts {
		if !effective(e) || plan[e.ID] || futureReleaseOnly(s, e) {
			continue
		}
		codeSig := want[e.ID]
		if codeSig == "" && snapOK {
			codeSig = snap[e.ID]
		}
		block := signatureBlock(e)
		if codeSig == "" || block == nil {
			continue
		}
		if ext, ok := blockLangs[strings.ToLower(block.Lang)]; ok {
			if designSig, compared := normalizeBlock(e.ID, block, ext); compared && tight(designSig) != tight(codeSig) {
				if designSig == "" {
					designSig = "（无法解析为声明）"
				}
				out = append(out, engine.Violation{File: e.File, Line: block.Line + 2,
					Msg: fmt.Sprintf("%s 的设计 Payload 签名与代码不一致：设计为 %s，代码为 %s", e.ID, designSig, codeSig)})
			}
			continue
		}
		designSig, line := normalizeGoEventBlock(e.ID, block, codeSig)
		if tight(designSig) != tight(codeSig) {
			if designSig == "" {
				designSig = "（无法按 Go 解析）"
			}
			out = append(out, engine.Violation{File: e.File, Line: line,
				Msg: fmt.Sprintf("%s 的设计 Payload 签名与代码不一致：设计为 %s，代码为 %s", e.ID, designSig, codeSig)})
		}
	}
	return out
}

func normalizeGoEventBlock(id string, block *model.CodeBlock, codeSig string) (string, int) {
	_, body, _ := strings.Cut(strings.TrimSpace(block.Text), "\n")
	body = strings.TrimLeft(body, " \t\r\n")
	if sig := normalizeGo(id, body); sig != "" && tight(sig) == tight(codeSig) {
		return sig, block.Line + 2
	}
	if m := declNameRe.FindStringSubmatch(codeSig); m != nil {
		if text, line := designDecl(block, m[1], m[2]); text != "" {
			return normalizeGo(id, text), line
		}
	}
	return normalizeGo(id, body), block.Line + 2
}

func eventSnapshotLine(s *workspace.Snapshot, id string) int {
	src, _ := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(workspace.EventsFile)))
	for i, l := range strings.Split(string(src), "\n") {
		if strings.TrimSpace(l) == id {
			return i + 1
		}
	}
	return 1
}
