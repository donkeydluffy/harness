package golang

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// Tests 返回 func TestX(t *testing.T) 形式的测试函数与参数含 *testing.T 或 testing.TB 的辅助函数
// （IF-041，MOD-14 的识别表）：断言为 t.Error*、t.Fatal*、assert.*、require.* 调用；跳过为 t.Skip*；
// mock 为函数体中用到的、import 路径最后一段以 mock 开头或结尾的包；Calls 为把 t 作为参数调用的同包函数。
func (Lang) Tests(p string, src []byte) []spec.TestFunc {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, p, src, 0)
	if err != nil {
		return nil
	}
	mocks := map[string]string{} // 包名 -> import 路径
	for _, im := range f.Imports {
		ip, _ := strconv.Unquote(im.Path.Value)
		last := path.Base(ip)
		if !strings.HasPrefix(last, "mock") && !strings.HasSuffix(last, "mock") {
			continue
		}
		name := last
		if im.Name != nil {
			name = im.Name.Name
		}
		mocks[name] = ip
	}
	text := func(e ast.Expr) string {
		return strings.Join(strings.Fields(string(src[fset.Position(e.Pos()).Offset:fset.Position(e.End()).Offset])), "")
	}
	var out []spec.TestFunc
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil {
			continue
		}
		t, helper := testingParam(fn)
		if t == "" {
			continue
		}
		tf := spec.TestFunc{Name: fn.Name.Name, Line: fset.Position(fn.Pos()).Line, Helper: helper}
		called := map[string]bool{}
		seen := map[string]bool{}
		var walk func(n ast.Node, trivialCond bool)
		walk = func(n ast.Node, trivialCond bool) {
			ast.Inspect(n, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.IfStmt:
					if x.Init != nil {
						walk(x.Init, trivialCond)
					}
					walk(x.Cond, trivialCond)
					walk(x.Body, trivialCond || isBoolLit(x.Cond))
					if x.Else != nil {
						walk(x.Else, trivialCond || isBoolLit(x.Cond))
					}
					return false
				case *ast.SelectorExpr:
					if id, ok := x.X.(*ast.Ident); ok && mocks[id.Name] != "" && !seen[id.Name] {
						seen[id.Name] = true
						tf.Mocks = append(tf.Mocks, mocks[id.Name])
					}
				case *ast.CallExpr:
					if f, ok := x.Fun.(*ast.Ident); ok && !called[f.Name] {
						for _, a := range x.Args {
							if id, ok := a.(*ast.Ident); ok && id.Name == t {
								called[f.Name] = true
								tf.Calls = append(tf.Calls, f.Name)
								break
							}
						}
					}
					sel, ok := x.Fun.(*ast.SelectorExpr)
					if !ok {
						return true
					}
					id, ok := sel.X.(*ast.Ident)
					if !ok {
						return true
					}
					m := sel.Sel.Name
					line := fset.Position(x.Pos()).Line
					switch {
					case id.Name == t && strings.HasPrefix(m, "Skip"):
						tf.Skipped = true
					case id.Name == t && (strings.HasPrefix(m, "Error") || strings.HasPrefix(m, "Fatal")):
						tf.Assertions = append(tf.Assertions, spec.Assertion{Line: line, Trivial: trivialCond})
					case id.Name == "assert" || id.Name == "require":
						tf.Assertions = append(tf.Assertions, spec.Assertion{Line: line, Trivial: trivialCond || trivialArgs(x.Args, text)})
					}
				}
				return true
			})
		}
		walk(fn.Body, false)
		out = append(out, tf)
	}
	return out
}

// testingParam 返回测试上下文参数名：TestX 的唯一参数为 *testing.T 时 helper 为 false；
// 其他函数的参数含 *testing.T 或 testing.TB 时 helper 为 true。
func testingParam(fn *ast.FuncDecl) (name string, helper bool) {
	isTesting := func(e ast.Expr, names ...string) bool {
		sel, ok := e.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		pk, ok := sel.X.(*ast.Ident)
		return ok && pk.Name == "testing" && (sel.Sel.Name == names[0] || len(names) > 1 && sel.Sel.Name == names[1])
	}
	ps := fn.Type.Params.List
	if strings.HasPrefix(fn.Name.Name, "Test") {
		if len(ps) == 1 && len(ps[0].Names) == 1 {
			if st, ok := ps[0].Type.(*ast.StarExpr); ok && isTesting(st.X, "T") {
				return ps[0].Names[0].Name, false
			}
		}
		return "", false
	}
	for _, p := range ps {
		typ := p.Type
		if st, ok := typ.(*ast.StarExpr); ok {
			typ = st.X
		}
		if isTesting(typ, "T", "TB") && len(p.Names) == 1 {
			return p.Names[0].Name, true
		}
	}
	return "", false
}

func isBoolLit(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && (id.Name == "true" || id.Name == "false")
}

func isLit(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.BasicLit:
		return true
	case *ast.Ident:
		return x.Name == "true" || x.Name == "false" || x.Name == "nil"
	case *ast.ParenExpr:
		return isLit(x.X)
	case *ast.UnaryExpr:
		return isLit(x.X)
	}
	return false
}

// trivialArgs 判断 assert/require 的参数（去掉第一个 t）是否全是字面量，或前两个参数是同一表达式。
func trivialArgs(args []ast.Expr, text func(ast.Expr) string) bool {
	if len(args) < 2 {
		return false
	}
	rest := args[1:]
	all := true
	for _, a := range rest {
		all = all && isLit(a)
	}
	return all || len(rest) >= 2 && text(rest[0]) == text(rest[1])
}
