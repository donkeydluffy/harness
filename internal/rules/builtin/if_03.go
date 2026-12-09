package builtin

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// if03：详细设计中接口代码块里与快照同名的声明，规范化后与快照中的签名一致（AC-009-4）。
type if03 struct{}

func (if03) ID() string       { return "if.03" }
func (if03) Covers() []string { return []string{"AC-009-4"} }
func (if03) Fix() string {
	return "让详细设计的签名与代码一致：改代码后运行 harness snapshot，或改设计（设计改动须由人重新批准）"
}

var declNameRe = regexp.MustCompile(`^(?:func (\([^)]*\) )?|(?:type|var|const) )([A-Za-z_]\w*)`)

func (if03) Check(s *workspace.Snapshot) []engine.Violation {
	sigs, ok := s.Interfaces()
	if !ok {
		return nil
	}
	var out []engine.Violation
	plan := planned(s)
	for _, e := range archEntities(s, "IF") {
		sig := sigs[e.ID]
		block := signatureBlock(e)
		if sig == "" || block == nil || plan[e.ID] {
			continue // 没有快照由 if.01、if.02 报告，没有签名代码块由 arch.01 报告
		}
		if ext, ok := blockLangs[strings.ToLower(block.Lang)]; ok {
			if design, compared := normalizeBlock(e.ID, block, ext); compared && tight(design) != tight(sig) {
				if design == "" {
					design = "（无法解析为声明）"
				}
				out = append(out, engine.Violation{File: e.File, Line: block.Line + 2, Msg: fmt.Sprintf("%s 的设计签名与代码不一致：设计为 %s，代码为 %s", e.ID, design, sig)})
			}
			continue
		}
		m := declNameRe.FindStringSubmatch(sig)
		if m == nil {
			continue
		}
		text, line := designDecl(block, m[1], m[2])
		if text == "" {
			out = append(out, engine.Violation{File: e.File, Line: block.Line, Msg: fmt.Sprintf("%s 的设计签名中没有 %s 的声明；代码签名为 %s", e.ID, m[2], sig)})
			continue
		}
		design := normalizeGo(e.ID, text)
		if design != sig {
			if design == "" {
				design = "（无法按 Go 解析）"
			}
			out = append(out, engine.Violation{File: e.File, Line: line, Msg: fmt.Sprintf("%s 的设计签名与代码不一致：设计为 %s，代码为 %s", e.ID, design, sig)})
		}
	}
	return out
}

// signatureBlock 返回首行为 "// IF-n" 的代码块。
func signatureBlock(e *model.Entity) *model.CodeBlock {
	for i, c := range e.Code {
		first, _, _ := strings.Cut(strings.TrimSpace(c.Text), "\n")
		if strings.TrimSpace(first) == "// "+e.ID {
			return &e.Code[i]
		}
	}
	return nil
}

// designDecl 取出代码块中名为 name 的顶层声明（接收者为 recv）：从声明行起，到下一行不缩进的内容为止，
// 不缩进的 } 或 ) 算作声明的结尾。line 为声明在文档中的行号。
func designDecl(c *model.CodeBlock, recv, name string) (text string, line int) {
	lines := strings.Split(c.Text, "\n")
	for i, l := range lines {
		m := declNameRe.FindStringSubmatch(l)
		if m == nil || m[2] != name || m[1] != recv {
			continue
		}
		j := i + 1
		for j < len(lines) && (strings.HasPrefix(lines[j], "\t") || strings.HasPrefix(lines[j], " ")) {
			j++
		}
		if j < len(lines) && (strings.HasPrefix(lines[j], "}") || strings.HasPrefix(lines[j], ")")) {
			j++
		}
		return strings.Join(lines[i:j], "\n"), c.Line + 1 + i
	}
	return "", 0
}

// normalizeGo 用 Go 分析器规范化一段声明；无法解析时返回空串。
func normalizeGo(id, decl string) string {
	a, ok := lang.AnalyzerFor("design.go")
	if !ok {
		return ""
	}
	ds := a.Anchors("design.go", []byte("package design\n\n// harness:"+id+"\n"+decl+"\n"))
	if len(ds) != 1 {
		return ""
	}
	return ds[0].Signature
}

// blockLangs 是非 Go 设计代码块的语言标注与用于规范化的文件扩展名（AC-009-4）；
// 值为空表示不比较（OpenAPI 契约本身就是接口定义）。不在表中的语言按 Go 处理。
var blockLangs = map[string]string{
	"ts": ".ts", "typescript": ".ts", "js": ".js", "javascript": ".js", "py": ".py", "python": ".py",
	"java": ".java", "kotlin": ".kt", "kt": ".kt", "c": ".c", "cpp": ".cc", "c++": ".cc",
	"rust": ".rs", "rs": ".rs", "swift": ".swift", "csharp": ".cs", "cs": ".cs", "c#": ".cs", "proto": ".proto",
	"yaml": "", "yml": "", "json": "",
}

// normalizeBlock 去掉代码块首行 // IF-n，在前面加该语言的锚点注释，用语言的分析器取第一个锚点的签名；
// compared 为 false 表示该语言不比较。
func normalizeBlock(id string, c *model.CodeBlock, ext string) (sig string, compared bool) {
	a, ok := lang.AnalyzerFor("design" + ext)
	if ext == "" || !ok {
		return "", false
	}
	_, body, _ := strings.Cut(c.Text, "\n")
	mark := "// harness:"
	if ext == ".py" {
		mark = "# harness:"
	}
	ds := a.Anchors("design"+ext, []byte(mark+id+"\n"+body+"\n"))
	if len(ds) == 0 {
		return "", true
	}
	return ds[0].Signature, true
}

var bracketSpaceRe = regexp.MustCompile(`([(\[]) | ([)\],])`)

// tight 去掉 ( [ 之后与 ) ] , 之前的空格，换行位置不同的两段签名比较时视为相同（AC-009-4/B1）。
func tight(sig string) string {
	return bracketSpaceRe.ReplaceAllString(sig, "$1$2")
}
