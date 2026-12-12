package golang

import (
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// Exports 提取 Go 源文件中所有导出的顶层函数、方法（导出接收者）、类型、常量与变量及其紧邻上方的 harness:IF-n 锚点（IF-064）。
func (Lang) Exports(_ string, src []byte) []spec.Export {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	anchorAt := map[int]string{}
	for _, g := range f.Comments {
		for _, c := range g.List {
			if m := anchorRe.FindStringSubmatch(c.Text); m != nil {
				anchorAt[fset.Position(c.Pos()).Line] = m[1]
			}
		}
	}
	var out []spec.Export
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if !ast.IsExported(d.Name.Name) {
				continue
			}
			name := d.Name.Name
			if d.Recv != nil && len(d.Recv.List) > 0 {
				recv := recvTypeName(d.Recv.List[0].Type)
				if recv == "" || !ast.IsExported(recv) {
					continue
				}
				name = recv + "." + name
			}
			line := fset.Position(d.Pos()).Line
			out = append(out, spec.Export{
				Name:   name,
				Kind:   "fn",
				Line:   line,
				Anchor: anchorAt[line-1],
			})
		case *ast.GenDecl:
			declLine := fset.Position(d.Pos()).Line
			declAnchor := anchorAt[declLine-1]
			kind := ""
			switch d.Tok {
			case token.TYPE:
				kind = "type"
			case token.CONST:
				kind = "const"
			case token.VAR:
				kind = "var"
			default:
				continue
			}
			for _, sp := range d.Specs {
				switch sp := sp.(type) {
				case *ast.TypeSpec:
					if !ast.IsExported(sp.Name.Name) {
						continue
					}
					line := fset.Position(sp.Pos()).Line
					anc := anchorAt[line-1]
					if anc == "" {
						anc = declAnchor
					}
					out = append(out, spec.Export{Name: sp.Name.Name, Kind: kind, Line: line, Anchor: anc})
				case *ast.ValueSpec:
					line := fset.Position(sp.Pos()).Line
					anc := anchorAt[line-1]
					if anc == "" {
						anc = declAnchor
					}
					for _, id := range sp.Names {
						if !ast.IsExported(id.Name) {
							continue
						}
						out = append(out, spec.Export{Name: id.Name, Kind: kind, Line: line, Anchor: anc})
					}
				}
			}
		}
	}
	return out
}

func recvTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return recvTypeName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return recvTypeName(t.X)
	case *ast.IndexListExpr:
		return recvTypeName(t.X)
	}
	return ""
}
