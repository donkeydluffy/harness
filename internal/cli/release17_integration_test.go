package cli

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/gate"
)

type r17FakeTerm struct {
	confirm bool
	prompt  string
}

func (f *r17FakeTerm) IsInteractive() bool   { return true }
func (f *r17FakeTerm) Confirm(p string) bool { f.prompt = p; return f.confirm }
func (f *r17FakeTerm) Notify(string)         {}
func (f *r17FakeTerm) Identity() string      { return "human <h@example.com>" }

func r17Fixture(t *testing.T) string {
	t.Helper()
	dir := writePreviewRepo(t, map[string]string{
		"docs/PRD.md": `# PRD

- Status: Draft
- Current-Release: 1

## 2. 统一语言

| ID | 术语 | 代码名 | 定义 | 禁用别名 |
|---|---|---|---|---|
| TERM-001 | 订单 | Order | 交易记录 | |

## 3. 功能需求

### FR-001 下单流程
- Status: Active
- Release: 1
- Priority: P0

处理订单创建。

- AC-001-1: 创建订单。
  - AC-001-1/N1: 正常下单
  - AC-001-1/E1: 参数无效

### FR-002 二期查询
- Status: Active
- Release: 2
- Priority: P1

查询订单状态。

- AC-002-1: 查询订单。
  - AC-002-1/N1: 正常查询
  - AC-002-1/E1: 订单不存在

## 4. 非功能需求

不预留扩展。

### NFR-001 稳定性
- Status: Active
- Release: 1
- Type: Constraint
- Priority: P1

- AC-N001-1: 服务稳定。
  - AC-N001-1/N1: 正常
  - AC-N001-1/E1: 异常

## 8. 变更日志

| ID | 日期 | 动作 | 对象 | 说明 |
|---|---|---|---|---|
| CHG-001 | 2026-12-16 | 新增 | FR-001 | 初稿 |
`,
		"docs/architecture/overview.md": `# 架构总览

- Status: Draft

### MOD-01 order
- Status: Active
- Paths: internal/order/**
- Public: internal/order/order.go
- Depends:
- Interfaces: IF-001
- Covers: FR-001, FR-002, NFR-001
- Core: true
- Coverage: 80
`,
		"docs/architecture/modules/MOD-01-order.md": "# MOD-01\n\n- Status: Draft\n\n### IF-001 CreateOrder\n- Module: MOD-01\n- Covers: FR-001\n\n```go\n// IF-001\nfunc CreateOrder(id string) error\n```\n",
		"docs/tasks.md": `# 任务列表

- Status: Draft

## Release 1

### T-001 一期下单任务
- Status: Done
- Covers: FR-001
- Design: MOD-01, IF-001
- Scope: internal/order/order.go
- Depends:

完成 Order 创建。

## Release 2

### T-002 二期查询任务
- Status: Todo
- Covers: FR-002
- Design: MOD-01
- Scope: internal/order/query.go
- Depends: T-001

实现查询逻辑。
`,
		"docs/progress.md": "# 进度\n\n### 2026-12-15 T-001\n- 结论：Done。完成一期下单。\n- 遗留：无。\n",
	})
	t.Chdir(dir)
	if out, errb, code := runCLICur(t, "lock"); code != 0 {
		t.Fatalf("init lock 失败：%d\n%s\n%s", code, out, errb)
	}
	return dir
}

func TestRelease17_AC_074_1_N2(t *testing.T) {
	dir := r17Fixture(t)
	lockBefore, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))

	out1, err1, code1 := runCLICur(t, "preflight", "--json", "prd")
	if code1 != ExitOK {
		t.Fatalf("preflight --json 失败：%d %s", code1, err1)
	}
	out2, err2, code2 := runCLICur(t, "approve", "--dry-run", "--json", "prd")
	if code2 != ExitOK || out1 != out2 {
		t.Fatalf("approve --dry-run --json 应与 preflight --json 一致：code=%d err=%s", code2, err2)
	}
	var rep app.PreflightReport
	if err := json.Unmarshal([]byte(out1), &rep); err != nil {
		t.Fatalf("JSON 解析失败：%v\n%s", err, out1)
	}
	if len(rep.Digest) != 8 || rep.Command != "harness approve prd" || len(rep.Pending) == 0 {
		t.Fatalf("结构化预检报告字段异常：%+v", rep)
	}
	lockAfter, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))
	if !bytes.Equal(lockBefore, lockAfter) {
		t.Fatal("预检不得改写 harness.lock")
	}
}

func TestRelease17_AC_074_2_E1(t *testing.T) {
	dir := r17Fixture(t)
	out, errb, code := runCLICur(t, "preflight", "--json", "FR-001")
	if code != ExitOK {
		t.Fatalf("preflight 失败：%d %s", code, errb)
	}
	var rep app.PreflightReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	// 预检后修改目标 PRD 任一字符
	p := filepath.Join(dir, "docs/PRD.md")
	b, _ := os.ReadFile(p)
	updated := strings.Replace(string(b), "处理订单创建。", "处理订单创建与风控。", 1)
	updated = strings.Replace(updated, "| CHG-001 | 2026-12-16 | 新增 | FR-001 | 初稿 |",
		"| CHG-001 | 2026-12-16 | 新增 | FR-001 | 初稿 |\n| CHG-002 | 2026-12-16 | 修改 | FR-001 | 风控 |", 1)
	if err := os.WriteFile(p, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	term := &r17FakeTerm{confirm: false}
	_ = app.Approve(dir, "FR-001", term)
	if !strings.Contains(term.prompt, "批次校验码：") || strings.Contains(term.prompt, "批次校验码："+rep.Digest) {
		t.Fatalf("修改后 Approve 校验码必须与旧预检码(%s)不同：\n%s", rep.Digest, term.prompt)
	}
}

func TestRelease17_AC_074_2_B1(t *testing.T) {
	dir := r17Fixture(t)
	// 先批准全量基线
	for _, target := range []string{"prd", "docs/architecture/overview.md", "docs/architecture/modules/MOD-01-order.md", "docs/tasks.md"} {
		if err := app.Approve(dir, target, &r17FakeTerm{confirm: true}); err != nil {
			t.Fatalf("批准 %s 失败：%v", target, err)
		}
	}
	// 修改上游 FR-001，级联失效下游 MOD-01 / IF-001 / T-001
	p := filepath.Join(dir, "docs/PRD.md")
	b, _ := os.ReadFile(p)
	updated := strings.Replace(string(b), "处理订单创建。", "处理订单创建（级联）。", 1)
	updated = strings.Replace(updated, "| CHG-001 | 2026-12-16 | 新增 | FR-001 | 初稿 |",
		"| CHG-001 | 2026-12-16 | 新增 | FR-001 | 初稿 |\n| CHG-002 | 2026-12-16 | 修改 | FR-001 | 级联 |", 1)
	if err := os.WriteFile(p, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	// 1. preflight --cascade
	out, errb, code := runCLICur(t, "preflight", "--cascade", "--json", "FR-001")
	if code != ExitOK {
		t.Fatalf("preflight --cascade 失败：%d %s", code, errb)
	}
	var rep app.PreflightReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.Digest) != 8 || rep.Summary.Cascade == 0 {
		t.Fatalf("级联预检应包含下游单位与 8 位校验码：%+v", rep)
	}
	// 2. preview --cascade HTML 底栏展示同一 8 位校验码
	pOut, pErr, pCode := runCLICur(t, "preview", "--cascade", "FR-001")
	if pCode != ExitOK {
		t.Fatalf("preview --cascade 失败：%d %s", pCode, pErr)
	}
	html, err := os.ReadFile(strings.TrimSpace(pOut))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(html), `id="batch-digest">`+rep.Digest+`</code>`) {
		t.Fatalf("preview --cascade HTML 未展示与 preflight 一致的校验码 %s", rep.Digest)
	}
	// 3. 交互式 ApproveCascade 展示同一 8 位校验码
	term := &r17FakeTerm{confirm: false}
	_ = app.ApproveCascade(dir, "FR-001", term)
	if !strings.Contains(term.prompt, "批次校验码："+rep.Digest) {
		t.Fatalf("ApproveCascade 校验码与 preflight(%s) 不一致：\n%s", rep.Digest, term.prompt)
	}
}

func TestRelease17_AC_074_3_N1(t *testing.T) {
	dir := r17Fixture(t)
	for _, cmd := range []string{"harness preflight prd", "harness approve --dry-run prd"} {
		d := app.Gate(dir, gate.Request{Kind: gate.Command, Root: dir, Cwd: dir, Command: cmd})
		if !d.Allow {
			t.Fatalf("门禁应放行只读命令 %q，实际拒绝：%+v", cmd, d)
		}
	}
	out, errb, code := runCLICur(t, "approve", "--dry-run", "prd")
	if code != ExitOK {
		t.Fatalf("approve --dry-run 失败：%d %s", code, errb)
	}
	for _, want := range []string{"仅校验规则与上游链，未写入 harness.lock", "影响摘要：", "批次校验码："} {
		if !strings.Contains(out, want) {
			t.Errorf("只读预检输出缺少 %q：\n%s", want, out)
		}
	}
}

func TestRelease17_AC_074_3_E1(t *testing.T) {
	dir := r17Fixture(t)
	for _, cmd := range []string{"harness approve prd", "harness approve --cascade FR-001"} {
		d := app.Gate(dir, gate.Request{Kind: gate.Command, Root: dir, Cwd: dir, Command: cmd})
		if d.Allow || !strings.Contains(d.Reason, "harness preflight") {
			t.Fatalf("门禁应拒绝 %q 并提示改用 harness preflight，实际：%+v", cmd, d)
		}
	}
}

func TestRelease17_AC_074_3_B1(t *testing.T) {
	dir := r17Fixture(t)
	lockBefore, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))
	_, errb, code := runCLICur(t, "approve", "--dry-run", "--view", "prd")
	if code != ExitInternal || !strings.Contains(errb, "--dry-run 与 --view 不能同时使用") {
		t.Fatalf("--dry-run --view 应返回退出码 2，实际：%d %s", code, errb)
	}
	if _, err := os.Stat(filepath.Join(dir, ".harness/preview")); !os.IsNotExist(err) {
		t.Fatal("参数冲突时不得生成评审页目录")
	}
	lockAfter, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))
	if !bytes.Equal(lockBefore, lockAfter) {
		t.Fatal("参数冲突时不得修改 harness.lock")
	}
}

func TestRelease17_EndToEnd_CLI_FR074_FR075(t *testing.T) {
	_ = r17Fixture(t)
	// 1. help 列出新增的 5 个子命令
	helpOut, _, helpCode := runCLICur(t, "help")
	if helpCode != ExitOK {
		t.Fatalf("help 失败：%d", helpCode)
	}
	for _, cmd := range []string{"preflight", "archive", "shard prd", "index", "context"} {
		if !strings.Contains(helpOut, cmd) {
			t.Errorf("help 缺少 %q", cmd)
		}
	}
	// 2. index 与 context CLI
	idxOut, errb, code := runCLICur(t, "index", "--format", "json")
	if code != ExitOK || !strings.Contains(idxOut, `"FR-001"`) {
		t.Fatalf("index json 失败：%d %s", code, errb)
	}
	ctxOut, errb, code := runCLICur(t, "context", "T-001", "--format", "md")
	if code != ExitOK || !strings.Contains(ctxOut, "FR-001") || strings.Contains(ctxOut, "T-002") {
		t.Fatalf("context T-001 异常：%d %s\n%s", code, errb, ctxOut)
	}
	if _, _, badCode := runCLICur(t, "context", "NO-SUCH-ID"); badCode == ExitOK {
		t.Fatal("不存在实体应返回非 0")
	}
	// 3. archive CLI
	archOut, errb, code := runCLICur(t, "archive", "--release", "1")
	if code != ExitOK || !strings.Contains(archOut, "T-001") {
		t.Fatalf("archive 失败：%d %s\n%s", code, errb, archOut)
	}
	// 4. shard prd CLI
	shardOut, errb, code := runCLICur(t, "shard", "prd", "--by", "release")
	if code != ExitOK || !strings.Contains(shardOut, "docs/prd/release-1.md") {
		t.Fatalf("shard prd 失败：%d %s\n%s", code, errb, shardOut)
	}
}

// TestRelease17_AllAcceptanceCasesCovered 核查本仓库 docs/PRD.md 中 Release 17（FR-074/FR-075）
// 全部 29 条验收用例均已在集成测试文件的真实 Go 测试函数名（func Test...）中建立覆盖。
func TestRelease17_AllAcceptanceCasesCovered(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("无法定位当前测试文件路径")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))
	prdBytes, err := os.ReadFile(filepath.Join(root, "docs", "PRD.md"))
	if err != nil {
		t.Fatal(err)
	}
	caseRe := regexp.MustCompile(`AC-07[45]-\d+/[NEB]\d+`)
	seen := map[string]bool{}
	for _, m := range caseRe.FindAllString(string(prdBytes), -1) {
		seen[m] = true
	}
	var cases []string
	for c := range seen {
		cases = append(cases, c)
	}
	sort.Strings(cases)
	if len(cases) < 29 {
		t.Fatalf("PRD 中 Release 17 验收用例数量异常（期望 >= 29）：%d", len(cases))
	}
	testFuncRe := regexp.MustCompile(`(?m)^func\s+(Test\w+)\s*\(`)
	var testFuncs []string
	err = filepath.WalkDir(filepath.Join(root, "internal"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, "_integration_test.go") {
			return err
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		for _, m := range testFuncRe.FindAllSubmatch(b, -1) {
			testFuncs = append(testFuncs, string(m[1]))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var missing []string
	for _, c := range cases {
		ident := strings.NewReplacer("-", "_", "/", "_").Replace(c)
		found := false
		for _, fn := range testFuncs {
			if strings.Contains(fn, ident) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, c)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("以下 Release 17 验收用例缺少真实集成测试函数（共 %d 条）：%v", len(missing), missing)
	}
}
