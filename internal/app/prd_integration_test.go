package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/rules/builtin"
)

// 集成测试通过真实的 harness 二进制运行。TestMain 构建一次，供本包全部集成测试使用。
var harnessBin string
var testCacheDir string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "harness-it-")
	if err != nil {
		panic(err)
	}
	testCacheDir = filepath.Join(dir, "cache")
	if err := os.MkdirAll(testCacheDir, 0o755); err != nil {
		panic(err)
	}
	harnessBin = filepath.Join(dir, "harness")
	// -buildvcs=false：二进制版本固定为 dev。提交被 tag 指向时 Go 会取 tag 为模块版本，
	// 用 --ci-version 生成 CI 的测试随之触发 cfg.02 的版本不一致（AC-051-3）。
	args := []string{"build", "-buildvcs=false", "-ldflags", ciFixtureFlags, "-o", harnessBin}
	if d := os.Getenv("HARNESS_COVERDIR"); d != "" {
		// harness check unit 采集覆盖率：子进程的覆盖率写入该目录，计入模块覆盖率（ADR-014）
		args = append(args, "-cover", "-coverpkg=github.com/donkeydluffy/harness/...")
		os.Setenv("GOCOVERDIR", d)
	}
	if out, err := exec.Command("go", append(args, "github.com/donkeydluffy/harness/cmd/harness")...).CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "构建 harness 失败：%v\n%s", err, out)
		os.Exit(2)
	}
	code := m.Run()
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type()&os.ModeSymlink == 0 {
			mode := fs.FileMode(0o644)
			if d.IsDir() {
				mode = 0o755
			}
			_ = os.Chmod(p, mode)
		}
		return nil
	})
	os.RemoveAll(dir)
	os.Exit(code)
}

func copyTreeWritable(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil || rel == "." {
			return err
		}
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		if d.Type()&os.ModeSymlink != 0 {
			link, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		}
		if d.IsDir() {
			return os.MkdirAll(target, info.Mode().Perm()|0o700)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm()|0o200)
		if err != nil {
			return err
		}
		_, cpErr := io.Copy(out, in)
		if closeErr := out.Close(); cpErr == nil {
			cpErr = closeErr
		}
		return cpErr
	})
	if err != nil {
		t.Fatal(err)
	}
}

func linkOrCopyFile(t *testing.T, src, dst string) {
	t.Helper()
	if os.Link(src, dst) == nil {
		return
	}
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, b, 0o755); err != nil {
		t.Fatal(err)
	}
}

// writeTree 在临时目录中写入文件，返回目录。键为相对路径。
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	// 只为历史验收夹具中声明的输出建记录。裸报告反例在项目创建后单独写入。
	reports := map[string]string{}
	if files["docs/PRD.md"] != "" {
		if files["internal/a_integration_test.go"] != "" {
			reports[".harness/reports/go.jsonl"] = "go"
			reports[".harness/reports/rust.xml"] = "rust"
		}
		reports[".harness/reports/swift.xml"] = "swift"
		reports[".harness/reports/csharp.xml"] = "csharp"
		reports[".harness/reports/playwright.xml"] = "typescript"
	}
	for rel, content := range files {
		if reports[rel] != "" {
			continue
		}
		if rel == "harness.json" && files[".harness/reports/playwright.xml"] != "" {
			content = strings.Replace(content, "{", `{"tools":{"typescript":{"test":"playwright test"}},`, 1)
		}
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for path, language := range reports {
		if body, ok := files[path]; ok {
			app.WriteReportFixture(t, dir, language, path, body)
		}
	}
	return dir
}

type result struct {
	Stdout, Stderr string
	Code           int
}

// runHarness 在 dir 中执行 harness 命令。
func runHarness(t *testing.T, dir string, args ...string) result {
	t.Helper()
	return runHarnessEnv(t, dir, nil, args...)
}

// runHarnessEnv 在 dir 中附加环境变量执行 harness 命令，避免并发测试修改进程全局环境。
func runHarnessEnv(t *testing.T, dir string, env []string, args ...string) result {
	t.Helper()
	cmd := exec.Command(harnessBin, args...)
	cmd.Dir = dir
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return result{out.String(), errb.String(), code}
}

func r23MustRunEnv(t *testing.T, dir string, env []string, args ...string) result {
	t.Helper()
	r := runHarnessEnv(t, dir, env, args...)
	if r.Code != 0 {
		t.Fatalf("harness %v failed: code=%d out=%s err=%s", args, r.Code, r.Stdout, r.Stderr)
	}
	return r
}

func checkJSONEnv(t *testing.T, dir string, env []string, args ...string) checked {
	t.Helper()
	r := runHarnessEnv(t, dir, env, append(append([]string{"check"}, args...), "--json")...)
	if r.Code == 2 {
		t.Fatalf("内部错误：%s", r.Stderr)
	}
	var rep struct{ Violations []violation }
	if err := json.Unmarshal([]byte(r.Stdout), &rep); err != nil {
		t.Fatalf("输出不是 JSON：%v\n%s", err, r.Stdout)
	}
	return checked{rep.Violations, r.Code}
}

type violation struct {
	Rule, File, Msg, Fix string
	Line                 int
}

// checked 是一次 harness check --json 的结果。
type checked struct {
	vs   []violation
	code int
}

// checkJSON 运行检查并解析违规列表。纯规则校验直接复用进程内 app.Check，避免数百次重复子进程开销；
// 全量检查、doc.03/cfg.02、工具命令与特殊参数继续通过真实 harness 二进制执行。
func checkJSON(t *testing.T, dir string, args ...string) checked {
	t.Helper()
	if opt, ok := inProcessCheckOptions(args); ok {
		rep, err := app.Check(dir, opt)
		if err != nil {
			t.Fatalf("内部错误：%v", err)
		}
		vs := make([]violation, len(rep.Violations))
		for i, v := range rep.Violations {
			vs[i] = violation{Rule: v.Rule, File: v.File, Msg: v.Msg, Fix: v.Fix, Line: v.Line}
		}
		code := 0
		if len(vs) > 0 {
			code = 1
		}
		return checked{vs, code}
	}
	return checkJSONBin(t, dir, args...)
}

func checkJSONBin(t *testing.T, dir string, args ...string) checked {
	t.Helper()
	r := runHarness(t, dir, append(append([]string{"check"}, args...), "--json")...)
	if r.Code == 2 {
		t.Fatalf("内部错误：%s", r.Stderr)
	}
	var rep struct{ Violations []violation }
	if err := json.Unmarshal([]byte(r.Stdout), &rep); err != nil {
		t.Fatalf("输出不是 JSON：%v\n%s", err, r.Stdout)
	}
	return checked{rep.Violations, r.Code}
}

func inProcessCheckOptions(args []string) (app.CheckOptions, bool) {
	if len(args) == 0 {
		return app.CheckOptions{}, false
	}
	opt := app.CheckOptions{JSON: true}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--json":
		case a == "--commits" || a == "--msg-file":
			if i+1 >= len(args) {
				return app.CheckOptions{}, false
			}
			i++
			if a == "--commits" {
				opt.Commits = args[i]
			} else {
				opt.MessageFile = args[i]
			}
		case strings.Contains(a, "..") && len(opt.Rules) > 0 && strings.HasPrefix(opt.Rules[len(opt.Rules)-1], "commit"):
			opt.Commits = a
		case strings.HasPrefix(a, "-"):
			return app.CheckOptions{}, false
		case a == "doc" || a == "doc.03" || a == "cfg" || a == "cfg.02":
			return app.CheckOptions{}, false
		default:
			opt.Rules = append(opt.Rules, a)
		}
	}
	if len(opt.Rules) == 0 {
		return app.CheckOptions{}, false
	}
	if len(opt.Rules) == 1 && opt.Commits == "" && slices.Contains(app.ToolKinds, opt.Rules[0]) {
		return app.CheckOptions{}, false
	}
	return opt, true
}

func wantPass(t *testing.T, c checked) {
	t.Helper()
	vs, code := c.vs, c.code
	if code != 0 || len(vs) != 0 {
		t.Fatalf("期望通过，得到退出码 %d：%+v", code, vs)
	}
}

// wantViolation 断言存在指定规则的违规，且消息包含全部片段。
func wantViolation(t *testing.T, c checked, rule string, parts ...string) violation {
	t.Helper()
	vs, code := c.vs, c.code
	if code != 1 {
		t.Fatalf("期望退出码 1，得到 %d：%+v", code, vs)
	}
	for _, v := range vs {
		if v.Rule != rule {
			continue
		}
		ok := true
		for _, p := range parts {
			if !strings.Contains(v.Msg, p) {
				ok = false
			}
		}
		if ok {
			return v
		}
	}
	t.Fatalf("没有 %s 违规包含 %q：%+v", rule, parts, vs)
	return violation{}
}

// basePRD 是一份合法的最小 PRD。
const basePRD = `# PRD: demo

- Status: Draft
- Current-Release: 1

## 2. 统一语言

| ID | 术语 | 代码名 | 定义 | 禁用别名 |
|---|---|---|---|---|
| TERM-001 | 产物 | Artifact | 结构化文档 | 交付物 |

## 3. 功能需求

### FR-001 初始化
- Status: Active
- Release: 1
- Priority: P0

- AC-001-1: 生成骨架。
  - AC-001-1/N1: 空目录
  - AC-001-1/E1: 只读目录

### FR-002 澄清
- Status: Active
- Release: 1
- Priority: P1

- AC-002-1: 记录问答。
  - AC-002-1/N1: 一轮问答
  - AC-002-1/B1: 一轮 5 个问题

## 4. 非功能需求

### NFR-001 确定性
- Status: Active
- Release: 1
- Type: Constraint
- Priority: P0

- AC-N001-1: 不联网。
  - AC-N001-1/N1: 断网运行
  - AC-N001-1/E1: 引入网络包

### NFR-002 扩展场景：新增存储
- Status: Active
- Release: 2
- Type: Scenario
- Priority: P2
- Adds: 一种存储实现
- Allowed-Paths: 存储实现目录
- Closed-Modules: 接口层

- AC-N002-1: 新增一种存储只改存储实现目录。

## 6. 待澄清项

### OQ-001 是否支持 Windows
- Status: Closed
- Resolution: 支持

## 8. 变更日志

| ID | 日期 | 动作 | 对象 | 说明 |
|---|---|---|---|---|
| CHG-001 | 2026-11-25 | 新增 | FR-001, FR-002 | 初稿 |
| CHG-001 | 2026-11-25 | 新增 | NFR-001, NFR-002 | 初稿 |
`

// prd 返回对 basePRD 依次做字符串替换后的文本；每个替换必须命中。
func prd(t *testing.T, pairs ...string) string {
	t.Helper()
	s := basePRD
	for i := 0; i+1 < len(pairs); i += 2 {
		if !strings.Contains(s, pairs[i]) {
			t.Fatalf("替换目标不存在：%q", pairs[i])
		}
		s = strings.Replace(s, pairs[i], pairs[i+1], 1)
	}
	return s
}

func checkPRD(t *testing.T, files map[string]string) checked {
	t.Helper()
	return checkJSON(t, writeTree(t, files), "prd")
}

// ---- AC-003-1 编号唯一、格式合法 ----

func TestCheck_AC_003_1_N1(t *testing.T) {
	wantPass(t, checkPRD(t, map[string]string{"docs/PRD.md": basePRD}))
}

func TestCheck_AC_003_1_E1(t *testing.T) {
	c := checkPRD(t, map[string]string{"docs/PRD.md": prd(t, "### FR-002 澄清", "### FR-001 澄清")})
	v := wantViolation(t, c, "prd.01", "FR-001", "docs/PRD.md:14", "docs/PRD.md:23")
	if v.Line != 23 {
		t.Fatalf("行号：%d", v.Line)
	}
}

func TestCheck_AC_003_1_E2(t *testing.T) {
	for _, bad := range []string{"FR-3", "FR003"} {
		c := checkPRD(t, map[string]string{"docs/PRD.md": prd(t, "### FR-002 澄清", "### "+bad+" 澄清")})
		wantViolation(t, c, "prd.01", bad, "FR-001 形式")
	}
}

func TestCheck_AC_003_1_B1(t *testing.T) {
	src := prd(t, "### FR-002 澄清", "### FR-999 澄清", "## 4. 非功能需求", `### FR-1000 新需求
- Status: Active
- Release: 1
- Priority: P2

- AC-1000-1: 新增。
  - AC-1000-1/N1: 正常
  - AC-1000-1/E1: 异常

## 4. 非功能需求`)
	wantPass(t, checkPRD(t, map[string]string{"docs/PRD.md": src}))
}

// ---- AC-003-2 必填字段 ----

func TestCheck_AC_003_2_N1(t *testing.T) {
	wantPass(t, checkPRD(t, map[string]string{"docs/PRD.md": basePRD}))
}

func TestCheck_AC_003_2_E1(t *testing.T) {
	c := checkPRD(t, map[string]string{"docs/PRD.md": prd(t, "- Release: 1\n- Priority: P1\n", "- Release: 1\n")})
	wantViolation(t, c, "prd.02", "FR-002", "缺少 Priority")
}

func TestCheck_AC_003_2_E2(t *testing.T) {
	c := checkPRD(t, map[string]string{"docs/PRD.md": prd(t, "### FR-002 澄清\n- Status: Active", "### FR-002 澄清\n- Status: Done")})
	wantViolation(t, c, "prd.02", "FR-002", "Done", "Active、Removed")
}

func TestCheck_AC_003_2_B1(t *testing.T) {
	src := prd(t, "### FR-002 澄清\n- Status: Active", "### FR-002 澄清\n- Status: Removed",
		"- AC-002-1: 记录问答。\n  - AC-002-1/N1: 一轮问答\n  - AC-002-1/B1: 一轮 5 个问题\n", "")
	wantPass(t, checkPRD(t, map[string]string{"docs/PRD.md": src}))
}

func TestCheck_AC_003_2_E3(t *testing.T) {
	src := prd(t, "- AC-002-1: 记录问答。\n  - AC-002-1/N1: 一轮问答\n  - AC-002-1/B1: 一轮 5 个问题\n", "")
	c := checkPRD(t, map[string]string{"docs/PRD.md": src})
	wantViolation(t, c, "prd.02", "FR-002", "没有验收标准")
}

// ---- AC-003-4 PRD 拆分 ----

const splitFR = `# PRD 领域 %s

### %s 拆分需求
- Status: Active
- Release: 1
- Priority: P1

- AC-%s-1: 拆分。
  - AC-%s-1/N1: 正常
  - AC-%s-1/E1: 异常
`

func split(id string) string {
	n := strings.TrimPrefix(id, "FR-")
	return fmt.Sprintf(splitFR, id, id, n, n, n)
}

func TestCheck_AC_003_4_N1(t *testing.T) {
	wantPass(t, checkPRD(t, map[string]string{
		"docs/PRD.md": basePRD, "docs/prd/a.md": split("FR-010"), "docs/prd/b.md": split("FR-011"),
	}))
}

func TestCheck_AC_003_4_B1(t *testing.T) {
	wantPass(t, checkPRD(t, map[string]string{"docs/PRD.md": basePRD}))
}

func TestCheck_AC_003_4_E1(t *testing.T) {
	c := checkPRD(t, map[string]string{
		"docs/PRD.md":   prd(t, "### FR-002 澄清", "### FR-010 澄清"),
		"docs/prd/a.md": split("FR-010"),
	})
	wantViolation(t, c, "prd.01", "FR-010", "docs/PRD.md:23", "docs/prd/a.md:3")
}

func TestCheck_AC_003_4_E2(t *testing.T) {
	c := checkPRD(t, map[string]string{
		"docs/PRD.md": basePRD,
		"docs/prd/a.md": split("FR-010") + `
## 统一语言

| ID | 术语 | 代码名 | 定义 | 禁用别名 |
|---|---|---|---|---|
| TERM-002 | 门禁 | Gate | 检查 | |
`,
	})
	wantViolation(t, c, "prd.01", "统一语言只能写在 docs/PRD.md", "TERM-002")
}

// ---- NFR-004 可操作的报错 ----

func TestCheck_AC_N004_1_N1(t *testing.T) {
	dir := writeTree(t, map[string]string{"docs/PRD.md": prd(t, "- Release: 1\n- Priority: P1\n", "- Release: 1\n")})
	r := runHarness(t, dir, "check", "prd")
	want := "docs/PRD.md:23: [prd.02] FR-002 缺少 Priority 字段\n  修复："
	if r.Code != 1 || !strings.Contains(r.Stdout, want) {
		t.Fatalf("退出码 %d，输出：\n%s", r.Code, r.Stdout)
	}
}

// 任一内置规则缺少修复建议时失败：每条规则的默认修复建议非空，且违规输出都带修复建议。
func TestCheck_AC_N004_1_E1(t *testing.T) {
	for _, r := range builtin.Rules() {
		if strings.TrimSpace(r.Fix()) == "" {
			t.Errorf("规则 %s 没有默认修复建议", r.ID())
		}
	}
	c := checkPRD(t, map[string]string{"docs/PRD.md": prd(t,
		"- Current-Release: 1\n", "", "### FR-002 澄清\n- Status: Active", "### FR-02 澄清\n- Status: Done")})
	if c.code != 1 || len(c.vs) < 3 {
		t.Fatalf("期望多条违规：%+v", c.vs)
	}
	for _, v := range c.vs {
		if v.Fix == "" || v.Rule == "" || v.File == "" || v.Line == 0 {
			t.Errorf("违规字段不完整：%+v", v)
		}
	}
}

func TestCheck_AC_N004_2_N1(t *testing.T) {
	bad := writeTree(t, map[string]string{"docs/PRD.md": prd(t, "- Release: 1\n- Priority: P1\n", "- Release: 1\n")})
	c := checkJSONBin(t, bad, "prd")
	text := runHarness(t, bad, "check", "prd")
	if c.code != 1 || len(c.vs) != 1 || text.Code != 1 {
		t.Fatalf("退出码 %d/%d：%+v", c.code, text.Code, c.vs)
	}
	v := c.vs[0]
	line := fmt.Sprintf("%s:%d: [%s] %s\n  修复：%s\n", v.File, v.Line, v.Rule, v.Msg, v.Fix)
	if !strings.HasPrefix(text.Stdout, line) {
		t.Fatalf("文本输出与 JSON 字段不一致：\n%s\n%s", line, text.Stdout)
	}
	good := writeTree(t, map[string]string{"docs/PRD.md": basePRD})
	wantPass(t, checkJSONBin(t, good, "prd"))
}

func TestCheck_AC_N004_2_E1(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root 可以读取任何文件")
	}
	dir := writeTree(t, map[string]string{"docs/PRD.md": basePRD})
	if err := os.Chmod(filepath.Join(dir, "docs/PRD.md"), 0o000); err != nil {
		t.Fatal(err)
	}
	r := runHarness(t, dir, "check", "prd")
	if r.Code != 2 || !strings.Contains(r.Stderr, "内部错误") {
		t.Fatalf("期望退出码 2，得到 %d：%s", r.Code, r.Stderr)
	}
}

// ---- AC-003-6 需求取代关系 ----

// fr003Replaces 是 Release 2 的 FR-003，取代 replaces 中的条目。
func fr003Replaces(replaces string) string {
	return "### FR-003 新做法\n- Status: Active\n- Release: 2\n- Priority: P1\n- Replaces: " + replaces +
		"\n\n- AC-003-1: 新行为。\n  - AC-003-1/N1: 正常\n  - AC-003-1/E1: 异常\n\n## 4. 非功能需求"
}

// replacedPRD 返回 FR-003 取代 FR-002 的 PRD；current 为 Current-Release。
func replacedPRD(t *testing.T, current string) string {
	return prd(t, "## 4. 非功能需求", fr003Replaces("FR-002"),
		"- Release: 1\n- Priority: P1\n\n- AC-002-1", "- Release: 1\n- Priority: P1\n- Replaced-By: FR-003\n\n- AC-002-1",
		"- Current-Release: 1", "- Current-Release: "+current)
}

func hasRule(c checked, rule, part string) bool {
	for _, v := range c.vs {
		if v.Rule == rule && strings.Contains(v.Msg, part) {
			return true
		}
	}
	return false
}

func TestCheck_AC_003_6_N1(t *testing.T) {
	files := traced(t, replacedPRD(t, "1"))
	wantPass(t, checkPRD(t, files))
	wantPass(t, checkTrace(t, files)) // FR-002 照常由设计覆盖，FR-003 尚不在范围内
}

func TestCheck_AC_003_6_B1(t *testing.T) {
	c := checkTrace(t, traced(t, replacedPRD(t, "2")))
	wantViolation(t, c, "trace.03", "已被 FR-003 取代的 FR-002")
	// 按 trace.03 清理引用：设计改为覆盖 FR-003，不再有设计覆盖 FR-002；FR-002 不再要求覆盖，检查通过。
	wantPass(t, checkTrace(t, traced(t, replacedPRD(t, "2"),
		"overview.md", "- Covers: FR-002", "- Covers: FR-003",
		"modules/modules.md", "- Covers: FR-002", "- Covers: FR-003")))
	// 测试与任务同理：FR-002 的用例没有测试、没有任务关联 FR-002，均不再报告。
	f := covered()
	tests := []string{"TestX_AC_001_1_N1", "TestX_AC_001_1_E1", "TestX_AC_003_1_N1", "TestX_AC_003_1_E1", "TestX_AC_N001_1_N1", "TestX_AC_N001_1_E1"}
	f["docs/PRD.md"] = replacedPRD(t, "2")
	f["internal/a_integration_test.go"] = goTests(tests...)
	f[".harness/reports/go.jsonl"] = goReport(allPass(tests...)...)
	if c := checkTests(t, f); hasRule(c, "test.02", "AC-002-1") {
		t.Fatalf("已被取代的 FR-002 的用例不应再要求测试：%+v", c.vs)
	}
	tasks := taskDoc(task("T-001", "Todo", "FR-001, FR-003", "MOD-01", "internal/api/**", "", ""))
	if c := checkTasks(t, replacedPRD(t, "2"), tasks); hasRule(c, "task.02", "FR-002") {
		t.Fatalf("已被取代的 FR-002 不应再要求任务覆盖：%+v", c.vs)
	}
}

func TestCheck_AC_003_6_N2(t *testing.T) {
	src := prd(t, "## 4. 非功能需求", fr003Replaces("AC-001-1"))
	f := covered()
	tests := append([]string{"TestX_AC_003_1_N1", "TestX_AC_003_1_E1"}, caseTests[2:]...) // 不含 AC-001-1 的测试
	f["internal/a_integration_test.go"] = goTests(tests...)
	f[".harness/reports/go.jsonl"] = goReport(allPass(tests...)...)
	f["docs/PRD.md"] = src // Current-Release 为 1：AC-001-1 仍要求测试
	wantViolation(t, checkTests(t, f), "test.02", "AC-001-1/N1")
	f["docs/PRD.md"] = strings.Replace(src, "- Current-Release: 1", "- Current-Release: 2", 1)
	wantPass(t, checkTests(t, f))
	// 任务覆盖同理：只关联 FR-002、FR-003 与 AC-001-1 之外的验收标准时，取代生效前 FR-001 缺 AC-001-1，生效后不再要求。
	tasks := taskDoc(task("T-001", "Todo", "FR-002, FR-003", "MOD-01", "internal/api/**", "", ""))
	if c := checkTasks(t, src, tasks); !hasRule(c, "task.02", "AC-001-1") {
		t.Fatalf("取代生效前 AC-001-1 应要求任务覆盖：%+v", c.vs)
	}
	if c := checkTasks(t, f["docs/PRD.md"], tasks); hasRule(c, "task.02", "FR-001") {
		t.Fatalf("取代生效后 AC-001-1 不应再要求任务覆盖：%+v", c.vs)
	}
}

func TestCheck_AC_003_6_E1(t *testing.T) {
	src := strings.Replace(replacedPRD(t, "1"), "- Replaces: FR-002", "- Replaces: AC-001-1", 1)
	wantViolation(t, checkPRD(t, traced(t, src)), "prd.12", "FR-002 的 Replaced-By 为 FR-003", "Replaces 不含 FR-002")
}

func TestCheck_AC_003_6_E2(t *testing.T) {
	src := strings.Replace(replacedPRD(t, "2"), "- Release: 2\n- Priority: P1\n- Replaces", "- Release: 1\n- Priority: P1\n- Replaces", 1)
	wantViolation(t, checkPRD(t, traced(t, src)), "prd.12", "Release（1）不小于取代者的 Release（1）")
}

func TestCheck_AC_003_6_E3(t *testing.T) {
	src := strings.Replace(replacedPRD(t, "1"), "- Replaces: FR-002", "- Replaces: FR-002, FR-099", 1)
	wantViolation(t, checkPRD(t, traced(t, src)), "prd.12", "引用了不存在的 FR-099")
}

// 0.2.900 是固定版本测试样本，其余编号用于历史升级夹具。
// 能力只注入测试二进制，不能据此推断历史发布包实际支持这些命令。
const ciFixtureFlags = "-X github.com/donkeydluffy/harness/internal/scaffold.VerifiedCIBuilds=0.2.900:2,0.21.0:2,0.22.0:2,0.23.0:2,0.24.0:2,0.25.0:2"
