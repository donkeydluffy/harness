package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/preview"
)

type fakeTerm struct {
	interactive bool
	confirm     bool
	prompts     []string
}

func (f *fakeTerm) IsInteractive() bool { return f.interactive }
func (f *fakeTerm) Confirm(p string) bool {
	f.prompts = append(f.prompts, p)
	return f.confirm
}
func (f *fakeTerm) Notify(string)    {}
func (f *fakeTerm) Identity() string { return "tester <t@example.com>" }

func writePreviewRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func fullPreviewFiles() map[string]string {
	return map[string]string{
		"docs/PRD.md":                              "# PRD\n\n- Status: Draft\n- Current-Release: 1\n\n## 2. 统一语言\n\n| ID | 术语 | 代码名 | 定义 | 禁用别名 |\n|---|---|---|---|---|\n| TERM-001 | 订单 | Order | 交易记录 | |\n\n## 3. 功能需求\n\n### FR-001 下单\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 创建订单。\n  - AC-001-1/N1: 正常下单\n  - AC-001-1/E1: 失败返回错误\n\n## 4. 非功能需求\n\n### NFR-001 扩展场景\n- Status: Active\n- Release: 1\n- Priority: P1\n- Type: Scenario\n- Adds: 新渠道\n- Allowed-Paths: internal/ext/**\n- Closed-Modules: MOD-02\n\n- AC-N001-1: 扩展不改封闭模块。\n  - AC-N001-1/N1: 新增渠道\n  - AC-N001-1/B1: 封闭模块不变\n\n## 8. 变更日志\n\n| ID | 日期 | 动作 | 对象 | 说明 |\n|---|---|---|---|---|\n| CHG-001 | 2026-12-12 | 修改 | IF-001 | Breaking: 修改签名 |\n",
		"docs/architecture/overview.md":            "# 架构总览\n\n- Status: Draft\n\n- **C4 L1 系统上下文**：用户通过 CLI 调用。\n- **C4 L2 容器边界**：单二进制进程。\n\n### MOD-01 api\n- Status: Active\n- Paths: internal/api/**\n- Public: internal/api/api.go\n- Depends: MOD-02\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n\n### MOD-02 core\n- Status: Active\n- Paths: internal/core/**\n- Public: internal/core/core.go\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001\n- Core: true\n- Coverage: 85\n\n### EXT-01 渠道扩展\n- Status: Active\n- Interface: IF-001\n- Paths: internal/ext/**\n- Closed: MOD-02\n- Relates: NFR-001\n",
		"docs/architecture/modules/MOD-02-core.md": "# MOD-02\n\n- Status: Draft\n\n### IF-001 Create\n- Module: MOD-02\n- Covers: FR-001\n\n```go\n// IF-001\nfunc Create() error\n```\n",
		"docs/architecture/flows.md":               "# Flows\n\n- Status: Draft\n\n### FLOW-01 下单流程\n- Covers: FR-001\n- Steps: MOD-01 -> IF-001\n",
		"docs/adr/ADR-001-arch.md":                 "# ADR-001 分层\n\n- Status: Proposed\n- Relates: FR-001, MOD-01\n\n## 背景\nb\n## 决策\nd\n## 后果\nc\n",
		"docs/tasks.md":                            "# Tasks\n\n- Status: Draft\n\n### T-001 基础\n- Status: Done\n- Covers: FR-001\n- Design: MOD-02, IF-001\n- Scope: internal/core/**\n- Depends:\n\n### T-002 入口\n- Status: Todo\n- Covers: FR-001\n- Design: MOD-01, FLOW-01\n- Scope: internal/api/**\n- Depends: T-001\n",
	}
}

// ---- AC-070-1 离线单文件 HTML 生成与 --open 降级 ----

func TestPreview_AC_070_1_N1(t *testing.T) {
	dir := writePreviewRepo(t, fullPreviewFiles())
	t.Chdir(dir)
	var out, errb bytes.Buffer
	if code := Main([]string{"preview"}, &out, &errb); code != ExitOK {
		t.Fatalf("preview 应退出 0，得到 %d stderr=%s", code, errb.String())
	}
	wantPath := filepath.Join(dir, ".harness", "preview", "all.html")
	if !strings.Contains(out.String(), filepath.Join(".harness", "preview", "all.html")) {
		t.Fatalf("stdout 应输出生成路径，实际：%s", out.String())
	}
	raw, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if !strings.Contains(s, "<svg") || !strings.Contains(s, "<style>") || !strings.Contains(s, "<script>") {
		t.Fatal("应为自包含单文件 HTML")
	}
	if strings.Contains(s, "http://") || strings.Contains(s, "https://") {
		t.Fatal("不应包含外部 CDN/网络链接")
	}
}

func TestPreview_AC_070_1_E1(t *testing.T) {
	dir := writePreviewRepo(t, fullPreviewFiles())
	t.Chdir(dir)
	var out, errb bytes.Buffer
	if code := Main([]string{"preview", "MOD-999"}, &out, &errb); code == ExitOK {
		t.Fatal("不存在的目标应返回非 0 退出码")
	}
	if !strings.Contains(errb.String(), "MOD-999") {
		t.Fatalf("报错应指出目标不存在：%s", errb.String())
	}
	if _, err := os.Stat(filepath.Join(dir, ".harness", "preview", "MOD-999.html")); err == nil {
		t.Fatal("非法目标不应写出预览文件")
	}
}

func TestPreview_AC_070_1_B1(t *testing.T) {
	dir := writePreviewRepo(t, fullPreviewFiles())
	orig := buildPreview
	t.Cleanup(func() { buildPreview = orig })
	buildPreview = func(root string, opt preview.Options) (preview.Result, error) {
		res, err := preview.Build(root, preview.Options{Target: opt.Target, Cascade: opt.Cascade, Open: false})
		res.OpenErr = errors.New("headless display unavailable")
		return res, err
	}
	t.Chdir(dir)
	var out, errb bytes.Buffer
	if code := Main([]string{"preview", "--open"}, &out, &errb); code != ExitOK {
		t.Fatalf("--open 失败应降级返回 0，得到 %d stderr=%s", code, errb.String())
	}
	if !strings.Contains(errb.String(), "手动打开") {
		t.Fatalf("stderr 应提示手动打开路径：%s", errb.String())
	}
}

// ---- AC-070-2 架构图文视图 ----

func TestPreview_AC_070_2_N1_AC_070_2_E1(t *testing.T) {
	dir := writePreviewRepo(t, fullPreviewFiles())
	t.Chdir(dir)
	var out, errb bytes.Buffer
	if code := Main([]string{"preview", "docs/architecture/overview.md"}, &out, &errb); code != ExitOK {
		t.Fatalf("preview 失败：%d %s", code, errb.String())
	}
	p := strings.TrimSpace(out.String())
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{
		"C4 L1", "C4 L2",
		`data-node-id="MOD-01"`, `data-node-id="MOD-02"`,
		`data-from="MOD-01" data-to="MOD-02"`,
		`data-state="unapproved"`, "badge-breaking", "func Create() error",
		"FLOW-01", "EXT-01", "ADR-001", `id="drawer"`, `data-filter="pending"`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("架构视图缺少 %q", want)
		}
	}
}

func TestPreview_AC_070_2_B1(t *testing.T) {
	dir := writePreviewRepo(t, map[string]string{
		"docs/architecture/overview.md": "# 架构总览\n\n- Status: Draft\n",
	})
	t.Chdir(dir)
	var out, errb bytes.Buffer
	if code := Main([]string{"preview", "docs/architecture/overview.md"}, &out, &errb); code != ExitOK {
		t.Fatalf("骨架 overview 预览应成功：%d %s", code, errb.String())
	}
	raw, _ := os.ReadFile(strings.TrimSpace(out.String()))
	if !strings.Contains(string(raw), "暂无模块依赖") {
		t.Fatal("骨架 overview 应渲染空状态占位")
	}
}

// ---- AC-070-3 任务 DAG、需求影响面与 UI Token 视图 ----

func TestPreview_AC_070_3_N1_AC_070_3_B1(t *testing.T) {
	dir := writePreviewRepo(t, fullPreviewFiles())
	t.Chdir(dir)
	var out, errb bytes.Buffer
	if code := Main([]string{"preview", "docs/tasks.md"}, &out, &errb); code != ExitOK {
		t.Fatalf("tasks 预览失败：%d %s", code, errb.String())
	}
	taskHTML, _ := os.ReadFile(strings.TrimSpace(out.String()))
	ts := string(taskHTML)
	if !strings.Contains(ts, `data-active-tab="tasks"`) || !strings.Contains(ts, `data-from="T-001" data-to="T-002"`) {
		t.Fatal("tasks 预览应默认聚焦 tasks 标签并包含任务 DAG 边")
	}
	if strings.Contains(ts, `data-tab="ui"`) {
		t.Fatal("无 design/tokens.json 时不应启用 UI Token 标签（AC-070-3/B1）")
	}

	out.Reset()
	errb.Reset()
	if code := Main([]string{"preview", "prd"}, &out, &errb); code != ExitOK {
		t.Fatalf("prd 预览失败：%d %s", code, errb.String())
	}
	prdHTML, _ := os.ReadFile(strings.TrimSpace(out.String()))
	ps := string(prdHTML)
	if !strings.Contains(ps, `data-active-tab="prd"`) || !strings.Contains(ps, `data-from="FR-001" data-to="MOD-01"`) {
		t.Fatal("prd 预览应默认聚焦 prd 标签并包含需求到下游设计元素的连线")
	}
}

func TestPreview_AC_070_3_N2(t *testing.T) {
	files := fullPreviewFiles()
	files["design/tokens.json"] = `{"color":{"$type":"color","primary":{"$value":"#0f172a"},"bg":{"$value":"#ffffff"}},"spacing":{"$type":"dimension","md":{"$value":"16px"}},"$extensions":{"harness":{"contrast":[{"foreground":"{color.primary}","background":"{color.bg}","large":false}]}}}`
	dir := writePreviewRepo(t, files)
	t.Chdir(dir)
	var out, errb bytes.Buffer
	if code := Main([]string{"preview"}, &out, &errb); code != ExitOK {
		t.Fatalf("含 tokens.json 预览失败：%d %s", code, errb.String())
	}
	raw, _ := os.ReadFile(strings.TrimSpace(out.String()))
	s := string(raw)
	if !strings.Contains(s, `data-tab="ui"`) || !strings.Contains(s, "color.primary") || !strings.Contains(s, "PASS") {
		t.Fatal("存在 design/tokens.json 时应启用 UI Token 标签并渲染色板与对比度预览卡片")
	}
}

// ---- AC-070-4 只读底栏与 harness approve --view 联动 ----

func TestPreview_AC_070_4_N1_AC_070_4_E1_AC_070_4_B1(t *testing.T) {
	dir := writePreviewRepo(t, fullPreviewFiles())
	origTerm, origPreview := makeTerminal, buildPreview
	t.Cleanup(func() {
		makeTerminal = origTerm
		buildPreview = origPreview
	})

	var opened []preview.Options
	buildPreview = func(root string, opt preview.Options) (preview.Result, error) {
		opened = append(opened, opt)
		return preview.Build(root, preview.Options{Target: opt.Target, Cascade: opt.Cascade, Open: false})
	}

	// E1: 非交互终端拒绝且不写锁文件
	makeTerminal = func(io.Writer) app.Terminal { return &fakeTerm{interactive: false} }
	var out, errb bytes.Buffer
	if code := approveCmd(dir, []string{"--view", "prd"}, &out, &errb); code != ExitViolated {
		t.Fatalf("非交互终端 --view 应拒绝：%d %s", code, errb.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "harness.lock")); err == nil {
		t.Fatal("非交互终端不应写 harness.lock")
	}

	// E1: 交互终端输入 n 拒绝且不写锁文件
	makeTerminal = func(io.Writer) app.Terminal { return &fakeTerm{interactive: true, confirm: false} }
	out.Reset()
	errb.Reset()
	if code := approveCmd(dir, []string{"--view", "prd"}, &out, &errb); code != ExitViolated {
		t.Fatalf("拒绝确认应返回 ExitViolated：%d %s", code, errb.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "harness.lock")); err == nil {
		t.Fatal("拒绝确认后不应写 harness.lock")
	}

	// N1: 交互终端输入 y 确认，先生成评审页再写锁文件
	makeTerminal = func(io.Writer) app.Terminal { return &fakeTerm{interactive: true, confirm: true} }
	out.Reset()
	errb.Reset()
	if code := approveCmd(dir, []string{"--view", "prd"}, &out, &errb); code != ExitOK {
		t.Fatalf("交互确认批准应成功：%d stdout=%s stderr=%s", code, out.String(), errb.String())
	}
	if len(opened) == 0 || !opened[len(opened)-1].Open {
		t.Fatal("--view 应触发预览页打开")
	}
	if _, err := os.Stat(filepath.Join(dir, "harness.lock")); err != nil {
		t.Fatalf("批准确认后应写入 harness.lock：%v", err)
	}
	prdPreview, _ := os.ReadFile(filepath.Join(dir, ".harness", "preview", "prd.html"))
	if !strings.Contains(string(prdPreview), "harness approve prd") {
		t.Fatal("评审页底部应包含精确的 harness approve 命令")
	}

	// B1: --cascade --view 组合覆盖全部受影响下游（先批前置依赖，再以 --cascade --view 批 MOD-01 级联下游 ADR-001 与 T-002）
	approveCmd(dir, []string{"docs/architecture/modules/MOD-02-core.md"}, &out, &errb)
	approveCmd(dir, []string{"MOD-02"}, &out, &errb)
	approveCmd(dir, []string{"FLOW-01"}, &out, &errb)
	approveCmd(dir, []string{"T-001"}, &out, &errb)
	out.Reset()
	errb.Reset()
	if code := approveCmd(dir, []string{"--cascade", "--view", "MOD-01"}, &out, &errb); code != ExitOK {
		t.Fatalf("--cascade --view 应成功：%d stdout=%s stderr=%s", code, out.String(), errb.String())
	}
	last := opened[len(opened)-1]
	if !last.Cascade || !last.Open {
		t.Fatalf("--cascade --view 应同时传入 Cascade 与 Open：%+v", last)
	}
}
