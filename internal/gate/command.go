package gate

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"mvdan.cc/sh/v3/syntax"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// decideCommand 解析 Bash 命令（ADR-003）：拒绝 harness approve，
// 对能静态判定的写入目标逐个按写入判定。无法静态判定的命令放行，由命令后比对（IF-018）兜底。
func decideCommand(s *workspace.Snapshot, cmd, dir string) Decision {
	if id, desc := findSecret(dropExisting(cmd, s.Root, dir)); id != "" {
		return denySecret("命令", id, desc)
	}
	if pat := dangerous(s, cmd); pat != "" {
		return deny("gate.command", "命令命中危险命令模式 %q（harness.json 的 dangerousCommands）", pat)
	}
	if regenRemovals(s, cmd) != nil {
		return allow() // 删除可重新生成的生成文件，随后由单独一次 harness init 写回
	}
	f, err := syntax.NewParser().Parse(strings.NewReader(cmd), "")
	if err != nil {
		return allow() // 语法无法解析时同样交给命令后比对
	}
	var d = allow()
	top := topLevelCds(f)
	wd := cwd{dir: s.Root}
	if dir != "" {
		wd.dir = filepath.Clean(dir)
	}
	// write 判定写入目标 p：当前目录无法静态判定时，相对路径交给命令后比对。
	// confirmed 为 false 时保留原有拦截结论，但拒绝明细不记录未经静态确认的目标路径（AC-117-1）。
	write := func(p string, confirmed bool) bool {
		if !filepath.IsAbs(p) && wd.unknown {
			return true
		}
		d = decideWrite(s, Resolve(s.Root, wd.dir, p), "")
		if !d.Allow && !confirmed && d.Detail != nil {
			d.Detail.Target = ""
		}
		return d.Allow
	}
	syntax.Walk(f, func(n syntax.Node) bool {
		if !d.Allow {
			return false
		}
		switch n := n.(type) {
		case *syntax.Redirect:
			if p, ok := literal(n.Word); ok && sensitive(s, Resolve(s.Root, wd.dir, p)) {
				d = denySensitive(Resolve(s.Root, wd.dir, p))
				return false
			}
			if n.Op == syntax.RdrOut || n.Op == syntax.AppOut || n.Op == syntax.RdrAll || n.Op == syntax.AppAll || n.Op == syntax.ClbOut {
				if p, ok := literal(n.Word); ok && !write(p, true) {
					return false
				}
			}
		case *syntax.CallExpr:
			args := words(n.Args)
			if len(args) == 0 {
				return true // 只有变量赋值（如 d=$(mktemp -d)），赋值中的命令替换由 Walk 继续访问
			}
			if args[0] == "cd" {
				wd = wd.cd(n, top[n])
				return true
			}
			if msg := humanOnlyReason(args); msg != "" {
				d = deny("gate.protect", "%s", msg)
				return false
			}
			if reason := gitHookBypass(args); reason != "" {
				d = deny("gate.command", "禁止绕过本地 git 钩子：%s", reason)
				return false
			}
			if what, ok := recursiveRemoveOutside(s.Root, wd, n); ok {
				d = deny("gate.command", "递归删除仓库外或无法静态判定的路径：%s", what)
				return false
			}
			for _, a := range args[1:] {
				if a != "" && !strings.HasPrefix(a, "-") && sensitive(s, Resolve(s.Root, wd.dir, a)) {
					d = denySensitive(Resolve(s.Root, wd.dir, a))
					return false
				}
			}
			for _, t := range writeTargetsWords(n.Args) {
				if !write(t.path, t.confirmed) {
					return false
				}
			}
		}
		return true
	})
	return d
}

// cwd 是解析命令时的当前目录：dir 为绝对路径；unknown 表示之后的相对路径无法静态判定。
type cwd struct {
	dir     string
	unknown bool
}

// cd 返回执行 cd 之后的当前目录。只有顺序执行（; 与 &&）的顶层 cd 且目标是字面量时跟随；
// 子 shell、管道、命令替换、|| 中的 cd，以及 cd -、无参数的 cd、含变量的目标，都使之后的相对路径无法判定。
func (c cwd) cd(call *syntax.CallExpr, topLevel bool) cwd {
	if !topLevel || len(call.Args) != 2 {
		return cwd{c.dir, true}
	}
	target, ok := literal(call.Args[1])
	if !ok || target == "-" || strings.HasPrefix(target, "~") {
		return cwd{c.dir, true}
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(c.dir, target)
	}
	return cwd{filepath.Clean(target), c.unknown && !filepath.IsAbs(call.Args[1].Lit())}
}

// topLevelCds 返回顺序执行的顶层语句中的 cd 调用：语句列表与 && 链上、不在后台运行、没有重定向。
func topLevelCds(f *syntax.File) map[*syntax.CallExpr]bool {
	out := map[*syntax.CallExpr]bool{}
	var visit func(st *syntax.Stmt)
	visit = func(st *syntax.Stmt) {
		if st == nil || st.Background || st.Negated || len(st.Redirs) > 0 {
			return
		}
		switch c := st.Cmd.(type) {
		case *syntax.BinaryCmd:
			if c.Op == syntax.AndStmt {
				visit(c.X)
				visit(c.Y)
			}
		case *syntax.CallExpr:
			if len(c.Args) > 0 && c.Args[0].Lit() == "cd" {
				out[c] = true
			}
		}
	}
	for _, st := range f.Stmts {
		visit(st)
	}
	return out
}

// literal 返回只由字面量组成的词；含变量、命令替换、通配符时 ok 为 false。
func literal(w *syntax.Word) (string, bool) {
	if w == nil {
		return "", false
	}
	v := w.Lit()
	if v == "" {
		// 带引号的字面量
		var b strings.Builder
		for _, part := range w.Parts {
			switch p := part.(type) {
			case *syntax.SglQuoted:
				b.WriteString(p.Value)
			case *syntax.DblQuoted:
				for _, q := range p.Parts {
					lit, ok := q.(*syntax.Lit)
					if !ok {
						return "", false
					}
					b.WriteString(lit.Value)
				}
			case *syntax.Lit:
				b.WriteString(p.Value)
			default:
				return "", false
			}
		}
		v = b.String()
	}
	if v == "" || strings.ContainsAny(v, "*?[") {
		return "", false
	}
	return v, true
}

// words 返回命令的各个词；无法静态判定的词为空串。
func words(ws []*syntax.Word) []string {
	out := make([]string, len(ws))
	for i, w := range ws {
		out[i], _ = literal(w)
	}
	return out
}

// humanOnlyReason 判断命令是否调用仅限人工执行的命令：不带 --dry-run 的 harness approve（含无参引导模式）、
// harness baseline freeze 或不带 --dry-run 的 harness upgrade（AC-074-3、AC-079-1、AC-082-3、AC-089-4、ADR-049、ADR-050、ADR-054）。
// 只读命令 harness preflight、harness approve --dry-run、harness wait-approve 与 harness upgrade --dry-run 均放行（AC-083-3、AC-089-4）。
func humanOnlyReason(args []string) string {
	for i, a := range args {
		if filepath.Base(a) != "harness" || i+1 >= len(args) {
			continue
		}
		if args[i+1] == "baseline" && i+2 < len(args) && args[i+2] == "freeze" {
			return "harness baseline freeze 只能由人在终端执行，代理严禁自行冻结违规基线"
		}
		if args[i+1] == "upgrade" {
			if !hasDryRun(args[i+2:]) {
				return "harness upgrade 只能由人在终端执行，请改用 harness upgrade --dry-run 进行只读预演"
			}
			continue
		}
		if args[i+1] != "approve" {
			continue
		}
		if !hasDryRun(args[i+2:]) {
			return "harness approve 只能由人在终端执行，请改用 harness preflight 进行只读预检"
		}
	}
	return ""
}

func hasDryRun(opts []string) bool {
	dryRun := false
	for _, opt := range opts {
		if opt == "--" {
			break
		}
		if opt == "--dry-run" || opt == "--dry-run=true" {
			dryRun = true
		} else if opt == "--dry-run=false" {
			dryRun = false
		}
	}
	return dryRun
}

// gitHookBypass 检测绕过本地 git 钩子的命令：git commit --no-verify / -n（含合并短选项）与 git -c core.hooksPath=...（AC-068-5）。
func gitHookBypass(args []string) string {
	if len(args) < 2 || filepath.Base(args[0]) != "git" {
		return ""
	}
	i := 1
	for i < len(args) {
		a := args[i]
		switch {
		case a == "-c":
			if i+1 < len(args) && isHooksPathConfig(args[i+1]) {
				return "git -c core.hooksPath"
			}
			i += 2
		case strings.HasPrefix(a, "-c"):
			if isHooksPathConfig(a[2:]) {
				return "git -c core.hooksPath"
			}
			i++
		case a == "-C" || a == "--git-dir" || a == "--work-tree" || a == "--namespace" || a == "--config-env":
			i += 2
		case strings.HasPrefix(a, "-"):
			i++
		default:
			goto subcmd
		}
	}
	return ""
subcmd:
	if i >= len(args) || args[i] != "commit" {
		return ""
	}
	for j := i + 1; j < len(args); j++ {
		a := args[j]
		if a == "--" {
			break
		}
		if a == "--no-verify" {
			return "git commit --no-verify"
		}
		if commitOptTakesValue(a) {
			j++
			continue
		}
		if strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") && len(a) > 1 {
			for k := 1; k < len(a); k++ {
				ch := a[k]
				if ch == 'n' {
					return "git commit -n"
				}
				if ch == 'm' || ch == 'F' || ch == 'C' || ch == 'c' || ch == 't' || ch == 'u' || ch == 'S' {
					if k == len(a)-1 {
						j++ // 短选项值在下一个参数
					}
					break // 后续字符属于该短选项的值，不再按标志解析
				}
			}
		}
	}
	return ""
}

func isHooksPathConfig(kv string) bool {
	k, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(kv)), "=")
	return strings.TrimSpace(k) == "core.hookspath"
}

func commitOptTakesValue(a string) bool {
	switch a {
	case "-m", "--message", "-F", "--file", "-C", "--reuse-message", "-c", "--reedit-message",
		"--fixup", "--squash", "--author", "--date", "-t", "--template", "-u", "--untracked-files",
		"--cleanup", "-S", "--gpg-sign", "--trailer", "--pathspec-from-file":
		return true
	}
	return false
}

// onlyHarness 判断整条命令只有一个简单命令且调用 harness。
func onlyHarness(cmd string) bool {
	args, ok := singleHarnessArgs(cmd)
	return ok && len(args) > 0 && (len(args) < 2 || args[1] != "wait-approve")
}

// IsReadOnlyWait 判断整条命令是否为单独调用只读的 harness wait-approve（不含重定向、管道或串联命令，AC-083-3，ADR-050）。
func IsReadOnlyWait(cmd string) bool {
	f, err := syntax.NewParser().Parse(strings.NewReader(cmd), "")
	if err != nil || len(f.Stmts) != 1 {
		return false
	}
	stmt := f.Stmts[0]
	call, ok := stmt.Cmd.(*syntax.CallExpr)
	if !ok || stmt.Background || stmt.Negated || stmt.Coprocess || len(stmt.Redirs) > 0 || len(call.Assigns) > 0 {
		return false
	}
	args := words(call.Args)
	if len(args) >= 3 && args[0] == "go" && args[1] == "run" && args[2] == "./cmd/harness" {
		args = args[3:]
	} else if len(args) > 0 && args[0] == "harness" {
		args = args[1:]
	} else {
		return false
	}
	if len(args) == 0 || args[0] != "wait-approve" {
		return false
	}
	for i := 1; i < len(args); i++ {
		if args[i] == "--json" {
			continue
		}
		raw, ok := strings.CutPrefix(args[i], "--timeout=")
		if !ok {
			if args[i] != "--timeout" || i+1 >= len(args) {
				return false
			}
			i++
			raw = args[i]
		}
		if d, e := time.ParseDuration(raw); e != nil || d <= 0 {
			return false
		}
	}
	return true
}

func singleHarnessArgs(cmd string) ([]string, bool) {
	f, err := syntax.NewParser().Parse(strings.NewReader(cmd), "")
	if err != nil || len(f.Stmts) != 1 || f.Stmts[0].Redirs != nil {
		return nil, false
	}
	call, ok := f.Stmts[0].Cmd.(*syntax.CallExpr)
	if !ok || len(call.Assigns) > 0 {
		return nil, false
	}
	args := words(call.Args)
	for i, a := range args {
		if filepath.Base(a) == "harness" {
			if i == 0 || (i == 2 && args[0] == "go" && args[1] == "run") {
				return args[i:], true
			}
			return nil, false
		}
	}
	return nil, false
}

// regenRemovals 返回整条命令只是 rm 可重新生成的生成文件时被删除的文件（仓库相对路径）；
// 命令含其他内容、其他路径或通配符时返回 nil。
func regenRemovals(s *workspace.Snapshot, cmd string) map[string]bool {
	f, err := syntax.NewParser().Parse(strings.NewReader(cmd), "")
	if err != nil || len(f.Stmts) != 1 || f.Stmts[0].Redirs != nil {
		return nil
	}
	call, ok := f.Stmts[0].Cmd.(*syntax.CallExpr)
	if !ok || len(call.Assigns) > 0 || len(call.Args) < 2 {
		return nil
	}
	if name, ok := literal(call.Args[0]); !ok || name != "rm" {
		return nil
	}
	out := map[string]bool{}
	for _, w := range call.Args[1:] {
		a, ok := literal(w)
		switch {
		case !ok:
			return nil
		case a == "-f":
			continue
		case strings.HasPrefix(a, "-"):
			return nil // -r 等其他选项不在允许范围内
		}
		p := Resolve(s.Root, s.Root, a)
		if !contains(workspace.RegeneratedFiles, p) {
			return nil
		}
		out[p] = true
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

type cmdTarget struct {
	path      string
	confirmed bool
}

type sedArg struct {
	val           string
	static, glob  bool
	attachedEmpty bool
	inPlacePrefix bool
}

func parseSedWord(w *syntax.Word) sedArg {
	if w == nil {
		return sedArg{}
	}
	out := sedArg{static: true}
	if len(w.Parts) > 0 {
		if lit, ok := w.Parts[0].(*syntax.Lit); ok {
			out.inPlacePrefix = strings.HasPrefix(lit.Value, "-i") || strings.HasPrefix(lit.Value, "--in-place")
		}
	}
	var b strings.Builder
	seen := false
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			b.WriteString(p.Value)
			seen = seen || p.Value != ""
			out.glob = out.glob || strings.ContainsAny(p.Value, "*?[")
		case *syntax.SglQuoted:
			b.WriteString(p.Value)
			out.attachedEmpty = out.attachedEmpty || (p.Value == "" && seen)
			seen = seen || p.Value != ""
		case *syntax.DblQuoted:
			out.attachedEmpty = out.attachedEmpty || (len(p.Parts) == 0 && seen)
			for _, q := range p.Parts {
				if lit, ok := q.(*syntax.Lit); ok {
					b.WriteString(lit.Value)
					seen = seen || lit.Value != ""
				} else {
					out.static = false
				}
			}
		default:
			out.static = false
		}
	}
	if out.static {
		out.val = b.String()
	}
	return out
}

func sedTargets(args []sedArg) []cmdTarget {
	inPlace, hasScript, uncertain, afterDash := false, false, false, false
	var files []cmdTarget
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !afterDash {
			if !arg.static {
				if arg.inPlacePrefix {
					inPlace = true
					continue
				}
				uncertain, hasScript = true, true
				continue
			}
			if arg.val == "--" {
				afterDash = true
				continue
			}
			if strings.HasPrefix(arg.val, "--") {
				switch {
				case arg.val == "--in-place" || strings.HasPrefix(arg.val, "--in-place="):
					inPlace = true
				case arg.val == "--expression" || arg.val == "--file":
					hasScript = true
					i++
				case strings.HasPrefix(arg.val, "--expression=") || strings.HasPrefix(arg.val, "--file="):
					hasScript = true
				case arg.val == "--line-length":
					i++
				case isKnownSedLongNoArg(arg.val):
				default:
					uncertain = uncertain || !strings.Contains(arg.val, "=")
				}
				continue
			}
			if strings.HasPrefix(arg.val, "-") && len(arg.val) > 1 {
				pendingExt, skipNext := false, false
			cluster:
				for k := 1; k < len(arg.val); k++ {
					switch arg.val[k] {
					case 'e', 'f':
						hasScript = true
						skipNext = k == len(arg.val)-1 && !arg.attachedEmpty
						break cluster
					case 'i':
						inPlace = true
						pendingExt = k == len(arg.val)-1 && !arg.attachedEmpty
						break cluster
					case 'l':
						if k == len(arg.val)-1 && !arg.attachedEmpty {
							skipNext = i+1 < len(args) && args[i+1].static && isASCIIUint(args[i+1].val)
						} else if isASCIIUint(arg.val[k+1:]) {
							break cluster
						}
					case 'E', 'r', 'n', 'u', 'a', 's', 'z', 'b', 'c':
					default:
						uncertain = true
					}
				}
				if skipNext {
					i++
					continue
				}
				if pendingExt && i+1 < len(args) {
					next := args[i+1]
					switch {
					case !next.static:
						uncertain = true
						i++
						if !hasScript && !(i+1 < len(args) && args[i+1].static && (strings.HasPrefix(args[i+1].val, "-") || looksLikeSedScript(args[i+1].val))) {
							hasScript = true
						}
					case (next.val == "" && isEmptyBSDExt(args, i+1, hasScript)) || (!strings.HasPrefix(next.val, "-") && isBSDInPlaceExt(args, i+1, hasScript)):
						i++
					case !strings.HasPrefix(next.val, "-") && !looksLikeSedScript(next.val) && hasAmbiguousBSDExt(args, i+1, hasScript):
						uncertain = true
					}
				}
				continue
			}
		}
		if !arg.static {
			uncertain, hasScript = true, true
			continue
		}
		if !hasScript {
			hasScript = true
			continue
		}
		if arg.val != "" && !arg.glob {
			files = append(files, cmdTarget{path: arg.val, confirmed: !uncertain && !looksLikeSedScript(arg.val)})
		}
	}
	if !inPlace {
		return nil
	}
	return files
}

func isKnownSedLongNoArg(a string) bool {
	switch a {
	case "--quiet", "--silent", "--regexp-extended", "--posix", "--separate", "--unbuffered",
		"--follow-symlinks", "--sandbox", "--null-data", "--binary", "--copy", "--debug", "--help", "--version":
		return true
	}
	return strings.HasPrefix(a, "--line-length=")
}

func isEmptyBSDExt(args []sedArg, idx int, hasScript bool) bool {
	if hasScript || idx+1 >= len(args) || !args[idx+1].static || args[idx+1].val != "--" {
		return true
	}
	optScript, firstNonOpt, nonOpt := scanSedTail(args[idx+1:])
	if optScript || nonOpt != 1 {
		return true
	}
	return firstNonOpt.static && looksLikeSedScript(firstNonOpt.val)
}

func scanSedTail(tail []sedArg) (optScript bool, firstNonOpt sedArg, nonOpt int) {
	afterDash := false
	for i := 0; i < len(tail); i++ {
		a := tail[i]
		if !afterDash && a.static {
			if a.val == "--" {
				afterDash = true
				continue
			}
			if strings.HasPrefix(a.val, "--") {
				switch {
				case a.val == "--expression" || a.val == "--file":
					optScript = true
					i++
				case strings.HasPrefix(a.val, "--expression=") || strings.HasPrefix(a.val, "--file="):
					optScript = true
				case a.val == "--line-length":
					i++
				}
				continue
			}
			if strings.HasPrefix(a.val, "-") && len(a.val) > 1 {
				skipNext := false
			cluster:
				for k := 1; k < len(a.val); k++ {
					switch a.val[k] {
					case 'e', 'f':
						optScript = true
						skipNext = k == len(a.val)-1 && !a.attachedEmpty
						break cluster
					case 'l':
						if k == len(a.val)-1 && !a.attachedEmpty {
							skipNext = i+1 < len(tail) && tail[i+1].static && isASCIIUint(tail[i+1].val)
						} else if isASCIIUint(a.val[k+1:]) {
							break cluster
						}
					}
				}
				if skipNext {
					i++
				}
				continue
			}
		}
		if nonOpt == 0 {
			firstNonOpt = a
		}
		nonOpt++
	}
	return optScript, firstNonOpt, nonOpt
}

func isBSDInPlaceExt(args []sedArg, idx int, hasScript bool) bool {
	if idx+1 >= len(args) {
		return false
	}
	cur, nxt := args[idx].val, args[idx+1]
	if looksLikeSedScript(cur) || strings.ContainsAny(cur, "/\\") {
		return false
	}
	dotExt := len(cur) > 1 && cur[0] == '.' && cur != ".."
	if nxt.static && strings.HasPrefix(nxt.val, "-") {
		optScript, firstNonOpt, nonOpt := scanSedTail(args[idx+1:])
		if hasScript || optScript {
			return nonOpt >= 1
		}
		if firstNonOpt.static && looksLikeSedScript(firstNonOpt.val) {
			return true
		}
		return dotExt && nonOpt >= 2
	}
	if dotExt {
		return true
	}
	return !hasScript && nxt.static && looksLikeSedScript(nxt.val)
}

func isSimpleSedCommand(s string) bool {
	if s == "" {
		return false
	}
	cmd := s[len(s)-1]
	switch cmd {
	case 'd', 'p', 'q', 'Q', 'n', 'N', 'h', 'H', 'g', 'G', 'x', 'l', '=':
	default:
		return false
	}
	addr := s[:len(s)-1]
	if addr == "" || addr == "$" || isASCIIUint(addr) {
		return true
	}
	left, right, ok := strings.Cut(addr, ",")
	return ok && isASCIIUint(left) && (right == "$" || isASCIIUint(right))
}

func isPlainTargetPath(a sedArg) bool {
	if !a.static || a.glob || a.val == "" || strings.HasPrefix(a.val, "/") || strings.HasPrefix(a.val, "-") {
		return false
	}
	if !strings.ContainsAny(a.val, "/.") {
		return false
	}
	for i := 0; i < len(a.val); i++ {
		c := a.val[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' || c == '_' || c == '-' || c == '/') {
			return false
		}
	}
	return true
}

// hasAmbiguousBSDExt 判断 -i 后接非点号裸词（或单点）时是否存在 BSD 后缀与 GNU 脚本/文件操作数歧义。
func hasAmbiguousBSDExt(args []sedArg, idx int, hasScript bool) bool {
	if idx+1 >= len(args) || strings.ContainsAny(args[idx].val, "/\\") {
		return false
	}
	optScript, firstNonOpt, nonOpt := scanSedTail(args[idx+1:])
	if hasScript || optScript {
		return nonOpt >= 1
	}
	if nonOpt >= 2 {
		return true
	}
	if nonOpt != 1 {
		return false
	}
	return !(isSimpleSedCommand(args[idx].val) && isPlainTargetPath(firstNonOpt))
}

func isASCIIUint(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func looksLikeSedScript(s string) bool {
	for _, stmt := range strings.FieldsFunc(s, func(r rune) bool { return r == ';' || r == '\n' }) {
		if isSedSubstOrTrans(strings.TrimSpace(stmt)) {
			return true
		}
	}
	return false
}

func isSedSubstOrTrans(s string) bool {
	i := 0
	for i < len(s) {
		switch {
		case strings.ContainsRune(" \t!{,$", rune(s[i])) || (s[i] >= '0' && s[i] <= '9'):
			i++
		case s[i] == '/':
			for i++; i < len(s) && s[i] != '/'; i++ {
				if s[i] == '\\' && i+1 < len(s) {
					i++
				}
			}
			if i < len(s) {
				i++
			}
		default:
			goto op
		}
	}
op:
	if i+1 >= len(s) || (s[i] != 's' && s[i] != 'y') {
		return false
	}
	op, delim := s[i], s[i+1]
	if (delim >= 'a' && delim <= 'z') || (delim >= 'A' && delim <= 'Z') || (delim >= '0' && delim <= '9') || delim == '\\' || delim == ' ' || delim == '\t' {
		return false
	}
	pos := i + 2
	for sep := 0; sep < 2; sep++ {
		found := false
		for pos < len(s) {
			if s[pos] == '\\' && pos+1 < len(s) {
				pos += 2
				continue
			}
			if s[pos] == delim {
				pos++
				found = true
				break
			}
			pos++
		}
		if !found {
			return false
		}
	}
	tail := s[pos:]
	if op == 'y' {
		return tail == ""
	}
	for j := 0; j < len(tail); j++ {
		if tail[j] == 'w' && (j+1 == len(tail) || tail[j+1] == ' ' || tail[j+1] == '\t') {
			return true
		}
		if !strings.ContainsRune("gipIemM0123456789", rune(tail[j])) {
			return false
		}
	}
	return true
}

// writeTargetsWords 返回命令的写入目标列表及是否经静态确认。
func writeTargetsWords(ws []*syntax.Word) []cmdTarget {
	args := words(ws)
	if len(args) == 0 {
		return nil
	}
	if name := filepath.Base(args[0]); name == "sed" || name == "gsed" {
		sargs := make([]sedArg, 0, len(ws)-1)
		for _, w := range ws[1:] {
			sargs = append(sargs, parseSedWord(w))
		}
		return sedTargets(sargs)
	}
	raw := writeTargets(args)
	out := make([]cmdTarget, 0, len(raw))
	for _, p := range raw {
		out = append(out, cmdTarget{path: p, confirmed: true})
	}
	return out
}

// writeTargets 返回常见写文件命令的路径参数。
func writeTargets(args []string) []string {
	if len(args) == 0 {
		return nil
	}
	name := filepath.Base(args[0])
	operands := func(from int) []string {
		var out []string
		for _, a := range args[from:] {
			if a != "" && !strings.HasPrefix(a, "-") {
				out = append(out, a)
			}
		}
		return out
	}
	switch name {
	case "tee", "rm", "touch", "mkdir", "rmdir", "truncate":
		return operands(1)
	case "cp", "install", "ln":
		// 最后一个操作数是目标；它含变量（解析为空串）时目标无法判定，不以前面的来源代替，
		// 交给命令后比对（AC-012-2）。
		last := ""
		for _, a := range args[1:] {
			if !strings.HasPrefix(a, "-") {
				last = a
			}
		}
		if last != "" {
			return []string{last}
		}
	case "mv":
		return operands(1) // 来源被删除，目标被写入
	case "sed", "gsed":
		sargs := make([]sedArg, 0, len(args)-1)
		for _, a := range args[1:] {
			sargs = append(sargs, sedArg{val: a, static: true})
		}
		targets := sedTargets(sargs)
		if len(targets) == 0 {
			return nil
		}
		out := make([]string, 0, len(targets))
		for _, t := range targets {
			out = append(out, t.path)
		}
		return out
	case "git":
		if len(args) > 2 && (args[1] == "checkout" || args[1] == "restore") {
			for i, a := range args {
				if a == "--" {
					return operands(i + 1)
				}
			}
			if args[1] == "restore" {
				return operands(2)
			}
		}
	}
	return nil
}

// Resolve 把路径解析为仓库相对路径：相对路径以 base 为基准，解析 ".." 与符号链接；
// 落在仓库外时返回以 "../" 开头的路径。
func Resolve(root, base, p string) string {
	if !filepath.IsAbs(p) {
		p = filepath.Join(base, p)
	}
	p = evalExisting(filepath.Clean(p))
	r := evalExisting(root)
	rel, err := filepath.Rel(r, p)
	if err != nil {
		return "../" + filepath.ToSlash(p)
	}
	return filepath.ToSlash(rel)
}

// evalExisting 解析路径中已存在部分的符号链接，不存在的后缀原样保留。
func evalExisting(p string) string {
	rest := ""
	for cur := p; ; {
		if r, err := filepath.EvalSymlinks(cur); err == nil {
			return filepath.Join(r, rest)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return p
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

// dropExisting 去掉命令中相对项目根或命令工作目录存在的文件、目录路径（可带 `变量名=` 前缀与引号），
// 这些路径不按熵判定（AC-025-2/B4）：长文件名中元音比例低的单词会让路径被误判为密钥。
func dropExisting(cmd string, roots ...string) string {
	var out []string
	for _, f := range strings.Fields(cmd) {
		p := assignPrefix.ReplaceAllString(strings.Trim(f, `"';`), "")
		if p != "" && existsUnder(p, roots) {
			continue
		}
		out = append(out, f)
	}
	return strings.Join(out, " ")
}

func existsUnder(p string, roots []string) bool {
	for _, r := range roots {
		if r == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(r, filepath.FromSlash(p))); err == nil {
			return true
		}
	}
	return false
}
