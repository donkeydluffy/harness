package java

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
	"github.com/donkeydluffy/harness/internal/lang/textscan"
)

// 手写的轻量扫描（ADR-019）：在去掉注释与字符串的源码上逐行识别 import 语句。
var importRe = regexp.MustCompile(`(?m)^[ \t]*import[ \t]+(?:static[ \t]+)?(\w+(?:\.\w+)*(?:\.\*)?)`)

// Imports 返回 import a.b.C、import a.b.*、import static a.b.C.m 与 Kotlin import a.b.C as D 中的路径。
func (Lang) Imports(src []byte) []spec.Import {
	s := syntax.Code(src)
	var out []spec.Import
	for _, m := range importRe.FindAllStringSubmatchIndex(s, -1) {
		out = append(out, spec.Import{Path: s[m[2]:m[3]], Line: textscan.Line(s, m[2])})
	}
	return out
}

func (Lang) ModuleDecl(string, []byte) (string, int, bool) { return "", 0, false }

// srcDirs 是包名的查找根：Maven/Gradle 的源码目录，其次项目根。
var srcDirs = []string{"src/main/java", "src/main/kotlin", "."}

// Resolve 把 import 解析为包所在的仓库相对目录：通配 import 找包目录；其余找最长的 a/b/C.java 或 C.kt
// （含内部类与静态成员），找不到时取直接含源文件的包目录（Kotlin 顶层函数）。找不到的视为第三方包。
func (Lang) Resolve(root, _, importPath string) (string, bool) {
	isDir := func(rel string) bool {
		fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
		return err == nil && fi.IsDir()
	}
	isFile := func(rel string) bool {
		fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
		return err == nil && !fi.IsDir()
	}
	if pkg, ok := strings.CutSuffix(importPath, ".*"); ok {
		for _, b := range srcDirs {
			if p := path.Join(b, strings.ReplaceAll(pkg, ".", "/")); isDir(p) {
				return p, true
			}
		}
		return "", false
	}
	parts := strings.Split(importPath, ".")
	for _, b := range srcDirs {
		for n := len(parts); n >= 2; n-- {
			p := path.Join(b, strings.Join(parts[:n], "/"))
			if isFile(p+".java") || isFile(p+".kt") {
				return path.Dir(p), true
			}
		}
	}
	for _, b := range srcDirs {
		p := path.Join(b, strings.Join(parts[:len(parts)-1], "/"))
		if len(parts) >= 2 && hasSources(filepath.Join(root, filepath.FromSlash(p))) {
			return p, true
		}
	}
	return "", false
}

func hasSources(dir string) bool {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range ents {
		if n := e.Name(); !e.IsDir() && (strings.HasSuffix(n, ".java") || strings.HasSuffix(n, ".kt")) {
			return true
		}
	}
	return false
}

const modifiers = `(?:(?:public|protected|private|static|final|abstract|sealed|open|data|internal|override|suspend|default|synchronized|native|inline|inner|enum|annotation|value|const|lateinit|operator|infix|tailrec|external|strictfp)\s+)*`

var (
	anchorRe   = regexp.MustCompile(`^//\s*harness:((?:IF|EVT)-\d+)\s*$`)
	classRe    = regexp.MustCompile(`^` + modifiers + `(?:class|interface|enum|record|object|@interface)\b`)
	funRe      = regexp.MustCompile(`^` + modifiers + `fun\b`)
	methodRe   = regexp.MustCompile(`^` + modifiers + `(?:<[^>]*>\s*)?([\w.]+)[\w.<>\[\]?, ]*\s+\w+\s*\(`)
	notType    = map[string]bool{"return": true, "throw": true, "new": true, "else": true, "case": true}
	continueRe = regexp.MustCompile(`^(?:\{|throws\b|extends\b|implements\b|permits\b|constructor\b|:|where\b|,|\.)`)
	spaceRe    = regexp.MustCompile(`\s+`)
)

// Anchors 返回 `// harness:IF-n` 与 `// harness:EVT-n` 锚点后的声明：跳过紧随的注释行，之后是注解行与类、接口、
// 方法或 Kotlin fun 的声明；IF-n 签名到括号外的 {、;、= 或声明结束的换行为止，EVT-n 保留完整 Payload 字段体（ADR-044）。
func (Lang) Anchors(p string, src []byte) []spec.Decl {
	stripped := syntax.Strip(src)
	var code string
	orig := strings.Split(string(src), "\n")
	lines := strings.Split(stripped, "\n")
	offsets := make([]int, len(lines)+1)
	for i, l := range lines {
		offsets[i+1] = offsets[i] + len(l) + 1
	}
	trim := func(i int) string { return strings.TrimSpace(lines[i]) }
	var out []spec.Decl
	for i, l := range orig {
		m := anchorRe.FindStringSubmatch(strings.TrimSpace(l))
		if m == nil {
			continue
		}
		d := spec.Decl{ID: m[1], File: p, Line: i + 1}
		j := i + 1
		for j < len(orig) && isComment(orig[j]) {
			j++
		}
		k := j
		for k < len(lines) && strings.HasPrefix(trim(k), "@") && !classRe.MatchString(trim(k)) {
			k++
		}
		if k < len(lines) {
			decl := trim(k)
			mm := methodRe.FindStringSubmatch(decl)
			class := classRe.MatchString(decl)
			if class || funRe.MatchString(decl) || (mm != nil && !notType[mm[1]]) {
				start := offsets[j] + len(lines[j]) - len(strings.TrimLeft(lines[j], " \t"))
				if strings.HasPrefix(d.ID, "EVT-") {
					if code == "" {
						code = syntax.Code(src)
					}
					d.Signature = eventSignature(stripped, code, start, offsets[k])
				} else {
					d.Signature, d.EntryLine = signature(stripped, start, offsets[k])
					if class {
						d.EntryLine = 0
					}
				}
			}
		}
		out = append(out, d)
	}
	return out
}

// eventSignature 提取 Java/Kotlin 领域事件声明与配对 `{ ... }` 字段体；无 `{}` 的 Kotlin data class 在声明换行处结束。
func eventSignature(stripped, code string, start, declStart int) string {
	pdepth, bdepth, end := 0, 0, len(code)
	for i := start; i < len(code); i++ {
		c := code[i]
		if bdepth > 0 {
			switch c {
			case '{':
				bdepth++
			case '}':
				bdepth--
				if bdepth == 0 {
					end = i + 1
					goto done
				}
			}
			continue
		}
		switch {
		case c == '(' || c == '[':
			pdepth++
		case c == ')' || c == ']':
			if pdepth > 0 {
				pdepth--
			}
		case pdepth == 0 && c == '{':
			bdepth = 1
		case pdepth == 0 && c == ';':
			end = i
			goto done
		case pdepth == 0 && c == '\n' && i >= declStart:
			next := strings.TrimLeft(stripped[i+1:], " \t\r\n")
			if n := strings.IndexByte(next, '\n'); n >= 0 {
				next = next[:n]
			}
			prev := strings.TrimRight(stripped[start:i], " \t\r")
			if !continueRe.MatchString(strings.TrimSpace(next)) && !strings.HasSuffix(prev, ",") && !strings.HasSuffix(prev, ":") {
				end = i
				goto done
			}
		}
	}
done:
	return textscan.NormalizeSpace(stripped[start:end])
}

func isComment(l string) bool {
	t := strings.TrimSpace(l)
	return strings.HasPrefix(t, "//") || strings.HasPrefix(t, "/*") || strings.HasPrefix(t, "*")
}

// signature 从 start 扫描到括号外的 {、; 或 =；declStart 之前是注解行，换行照常继续；
// 声明行之后括号外的换行，只在下一行以 {、throws、extends、implements、:、where 等开头时继续。
func signature(s string, start, declStart int) (string, int) {
	depth, end, entry := 0, len(s), 0
	var q byte
scan:
	for i := start; i < len(s); i++ {
		c := s[i]
		switch {
		case q != 0:
			if c == '\\' {
				i++
			} else if c == q {
				q = 0
			}
		case c == '"' || c == '\'':
			q = c
		case c == '(' || c == '[':
			depth++
		case c == ')' || c == ']':
			depth--
		case depth == 0 && (c == ';' || (c == '=' && i+1 < len(s) && s[i+1] != '=')):
			end = i
			break scan
		case depth == 0 && c == '{':
			end = i
			if k := strings.IndexFunc(s[i+1:], func(r rune) bool { return r != ' ' && r != '\t' && r != '\n' && r != '\r' }); k >= 0 {
				entry = textscan.Line(s, i+1+k)
			}
			break scan
		case depth == 0 && c == '\n' && i >= declStart:
			next := s[i+1:]
			if n := strings.IndexByte(next, '\n'); n >= 0 {
				next = next[:n]
			}
			prev := strings.TrimRight(s[start:i], " \t\r")
			if !continueRe.MatchString(strings.TrimSpace(next)) && !strings.HasSuffix(prev, ",") && !strings.HasSuffix(prev, ":") {
				end = i
				break scan
			}
		}
	}
	return strings.TrimSpace(spaceRe.ReplaceAllString(s[start:end], " ")), entry
}
