package workspace

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/model"
)

const (
	// EventsDoc 是可选的领域事件设计产物路径（AC-072-1，ADR-044）。
	EventsDoc = "docs/architecture/events.md"
	// EventsFile 是提交到仓库的独立领域事件快照文件（formats.md 第 8 节，ADR-044）。
	EventsFile = "docs/architecture/events.txt"
)

// EventsDoc 返回可选的领域事件产物文档，不存在时返回 nil。
func (s *Snapshot) EventsDoc() *model.Doc {
	return s.Doc(EventsDoc)
}

// Events 读取领域事件快照：事件编号 -> 规范化 Payload 签名。文件不存在时 ok 为 false。
func (s *Snapshot) Events() (sigs map[string]string, ok bool) {
	b, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(EventsFile)))
	if err != nil {
		return nil, false
	}
	return ParseEvents(b), true
}

// ParseEvents 解析领域事件快照：每段第一行为事件编号（EVT- 前缀），第二行为规范化 Payload 签名，段之间空一行。
func ParseEvents(b []byte) map[string]string {
	out := map[string]string{}
	for _, block := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n\n") {
		lines := strings.SplitN(strings.TrimSpace(block), "\n", 2)
		if len(lines) == 2 {
			id := strings.TrimSpace(lines[0])
			if strings.HasPrefix(id, "EVT-") {
				out[id] = strings.TrimSpace(lines[1])
			}
		}
	}
	return out
}

// FormatEvents 按事件编号排序输出领域事件快照；同一输入的输出逐字节一致（ADR-044）。
func FormatEvents(sigs map[string]string) []byte {
	ids := make([]string, 0, len(sigs))
	for id := range sigs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var b strings.Builder
	for i, id := range ids {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(id + "\n" + sigs[id] + "\n")
	}
	return []byte(b.String())
}

// EventAnchors 返回 sourcePaths 内非测试源文件中的全部领域事件锚点（EVT- 前缀），按文件与行排序。
func (s *Snapshot) EventAnchors() []lang.Decl {
	return filterEventAnchors(s.Anchors())
}

// ExtractEvents 从锚点提取领域事件快照：仅处理 EVT- 前缀，每个事件取第一个带非空签名的锚点。
func (s *Snapshot) ExtractEvents() map[string]string {
	return extractEventSigs(s.Anchors())
}

func filterEventAnchors(decls []lang.Decl) []lang.Decl {
	var out []lang.Decl
	for _, d := range decls {
		if strings.HasPrefix(d.ID, "EVT-") {
			out = append(out, d)
		}
	}
	return out
}

func extractEventSigs(decls []lang.Decl) map[string]string {
	sigs := map[string]string{}
	for _, d := range filterEventAnchors(decls) {
		if _, dup := sigs[d.ID]; !dup && d.Signature != "" {
			sigs[d.ID] = d.Signature
		}
	}
	return sigs
}
