package preview

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBuild_IF_068(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"docs/PRD.md":                              "# PRD\n- Status: Draft\n- Current-Release: 1\n\n## 3. 功能需求\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n\n## 8. 变更日志\n| ID | 日期 | 动作 | 对象 | 说明 |\n|---|---|---|---|---|\n| CHG-001 | 2026-12-12 | 修改 | IF-001 | Breaking: 签名变更 |\n",
		"docs/architecture/overview.md":            "# 架构总览\n- Status: Draft\n\n- **C4 L1 系统上下文**：用户通过 CLI 调用。\n- **C4 L2 容器边界**：单二进制进程。\n\n### MOD-01 cli\n- Status: Active\n- Paths: cmd/**\n- Public: cmd/main.go\n- Depends: MOD-02\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n\n### MOD-02 core\n- Status: Active\n- Paths: internal/core/**\n- Public: internal/core/core.go\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001\n- Core: true\n- Coverage: 85\n\n### EXT-01 扩展\n- Status: Active\n- Interface: IF-001\n- Paths: internal/ext/**\n- Closed: MOD-02\n- Relates: NFR-001\n",
		"docs/architecture/modules/MOD-02-core.md": "# MOD-02\n- Status: Draft\n\n### IF-001 Run\n- Module: MOD-02\n- Covers: FR-001\n\n```go\n// IF-001\nfunc Run() error\n```\n",
		"docs/architecture/flows.md":               "# Flows\n- Status: Draft\n\n### FLOW-01 主流程\n- Covers: FR-001\n- Steps: MOD-01 -> IF-001\n",
		"docs/adr/ADR-001-init.md":                 "# ADR-001 初始化\n- Status: Proposed\n- Relates: FR-001\n\n## 背景\nx\n## 决策\ny\n## 后果\nz\n",
	})

	res, err := Build(dir, Options{})
	if err != nil {
		t.Fatalf("Build 失败：%v", err)
	}
	if !strings.HasSuffix(res.Path, filepath.Join(".harness", "preview", "all.html")) {
		t.Fatalf("输出路径不对：%s", res.Path)
	}
	raw, err := os.ReadFile(res.Path)
	if err != nil {
		t.Fatal(err)
	}
	htmlStr := string(raw)
	for _, want := range []string{"<svg", `data-node-id="MOD-01"`, `data-node-id="MOD-02"`, `data-from="MOD-01" data-to="MOD-02"`, "badge-breaking", "func Run() error", "FLOW-01", "EXT-01", "ADR-001", "C4 L1"} {
		if !strings.Contains(htmlStr, want) {
			t.Errorf("HTML 缺少 %q", want)
		}
	}
	if strings.Contains(htmlStr, "http://") || strings.Contains(htmlStr, "https://") {
		t.Errorf("离线 HTML 不应含外部链接")
	}

	// 目标不存在时报错且不生成文件
	if _, err := Build(dir, Options{Target: "MOD-999"}); err == nil {
		t.Fatal("不存在的目标应报错")
	}
	if _, err := os.Stat(filepath.Join(dir, ".harness", "preview", "MOD-999.html")); err == nil {
		t.Fatal("非法目标不应写出文件")
	}
}

func TestBuild_EmptyOverviewSkeleton(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"docs/architecture/overview.md": "# 架构总览\n- Status: Draft\n",
	})
	res, err := Build(dir, Options{Target: "docs/architecture/overview.md"})
	if err != nil {
		t.Fatalf("骨架 overview 应正常渲染：%v", err)
	}
	raw, err := os.ReadFile(res.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "暂无模块依赖") {
		t.Fatal("空模块时应显示空状态占位")
	}
}

func TestBuild_TasksPRDUITokensAndOpenFallback(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"docs/PRD.md":                   "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 订单\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md": "# 架构总览\n- Status: Draft\n\n### MOD-01 order\n- Status: Active\n- Paths: internal/order/**\n- Public: internal/order/order.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n",
		"docs/tasks.md":                 "# Tasks\n- Status: Draft\n\n### T-001 基础\n- Status: Done\n- Covers: FR-001\n- Design: MOD-01\n- Scope: internal/order/**\n- Depends:\n\n### T-002 扩展\n- Status: Todo\n- Covers: FR-001\n- Design: MOD-01\n- Scope: internal/order/**\n- Depends: T-001\n",
		"design/tokens.json":            `{"color":{"$type":"color","primary":{"$value":"#0f172a"},"bg":{"$value":"#ffffff"}},"spacing":{"$type":"dimension","sm":{"$value":"8px"}},"$extensions":{"harness":{"contrast":[{"foreground":"{color.primary}","background":"{color.bg}","large":false}]}}}`,
	})
	orig := openURL
	t.Cleanup(func() { openURL = orig })
	openURL = func(string) error { return errors.New("no display") }

	res, err := Build(dir, Options{Target: "docs/tasks.md", Open: true})
	if err != nil {
		t.Fatalf("Open 失败时 Build 不应返回错误：%v", err)
	}
	if res.OpenErr == nil {
		t.Fatal("应记录非致命 OpenErr")
	}
	raw, _ := os.ReadFile(res.Path)
	s := string(raw)
	for _, want := range []string{`data-active-tab="tasks"`, `data-node-id="T-001"`, `data-from="T-001" data-to="T-002"`, `data-tab="ui"`, `color.primary`, `PASS`, `data-from="FR-001" data-to="MOD-01"`, `id="drawer"`, `data-filter="pending"`} {
		if !strings.Contains(s, want) {
			t.Errorf("HTML 缺少 %q", want)
		}
	}

	// 无 design/tokens.json 时不显示 UI Token 标签
	os.Remove(filepath.Join(dir, "design/tokens.json"))
	res2, err := Build(dir, Options{Target: "prd"})
	if err != nil {
		t.Fatal(err)
	}
	raw2, _ := os.ReadFile(res2.Path)
	if strings.Contains(string(raw2), `data-tab="ui"`) || !strings.Contains(string(raw2), `data-active-tab="prd"`) {
		t.Fatal("无 tokens.json 时应隐藏 UI 标签且默认聚焦 prd")
	}
}

func TestBuild_C4HierarchyAndOfficialPalette(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"docs/PRD.md":                              "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md":            "# 架构总览：demo\n- Status: Draft\n\n```\nL2 入口   MOD-01 cli ──▶ core\nL0 基础   MOD-02 core\n```\n\n### MOD-01 cli\n- Status: Active\n- Paths: cmd/**\n- Public: cmd/main.go\n- Depends: MOD-02\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n\n### MOD-02 core\n- Status: Active\n- Paths: internal/core/**\n- Public: internal/core/core.go\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001\n- Core: true\n- Coverage: 85\n",
		"docs/architecture/modules/MOD-02-core.md": "# MOD-02\n- Status: Draft\n\n### IF-001 Exec\n- Module: MOD-02\n- Covers: FR-001\n\n```go\n// IF-001\nfunc Exec() error\n```\n",
	})
	for _, tc := range []struct {
		target string
		level  string
	}{
		{"", "l1"},
		{"docs/architecture/overview.md", "l2"},
		{"MOD-01", "l3"},
		{"IF-001", "l4"},
	} {
		res, err := Build(dir, Options{Target: tc.target})
		if err != nil {
			t.Fatalf("target=%q Build 失败：%v", tc.target, err)
		}
		raw, _ := os.ReadFile(res.Path)
		s := string(raw)
		if !strings.Contains(s, `data-c4-level="`+tc.level+`"`) {
			t.Errorf("target=%q 期望初始层级 %s", tc.target, tc.level)
		}
		for _, hex := range []string{"#08427B", "#1168BD", "#999999", "#438DD5", "#85BBF0", "#707070", "L2 入口", "L0 基础"} {
			if !strings.Contains(s, hex) {
				t.Errorf("target=%q 缺少 C4 官方要素 %q", tc.target, hex)
			}
		}
	}
}

func TestBuild_C4StudioTokensTiersAndResponsibilities(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"docs/PRD.md":                              "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 预览\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md":            "# 架构总览：studio\n- Status: Draft\n\n- **C4-1 系统上下文**：开发者通过 CLI 使用。\n- **C4-2 容器边界**：单二进制。\n\n```\nTier 4 入口层   MOD-01 cli ──▶ core\nTier 0 基础层   MOD-02 core\n```\n\n### MOD-01 cli\n- Status: Active\n- Paths: cmd/**\n- Public: cmd/main.go\n- Depends: MOD-02\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n\n### MOD-02 core\n- Status: Active\n- Paths: internal/core/**\n- Public: internal/core/core.go\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001\n- Core: true\n- Coverage: 85\n",
		"docs/architecture/modules/MOD-02-core.md": "# MOD-02 core 详细设计\n- Status: Draft\n\n## 职责与边界\n\n只读解析核心数据，不修改外部状态。\n\n### IF-001 Parse\n- Module: MOD-02\n- Covers: FR-001\n\n```go\n// IF-001\n// Parse 解析核心模型。\nfunc Parse() error\n```\n",
		"docs/architecture/flows.md":               "# Flows\n- Status: Draft\n\n### FLOW-01 解析流程\n- Covers: FR-001\n- Steps: MOD-01 -> IF-001\n",
		"design/tokens.json":                       `{"color":{"$type":"color","text":{"$value":"#0f172a","$extensions":{"harness":{"dark":"#f1f5f9"}}},"bg":{"$value":"#ffffff","$extensions":{"harness":{"dark":"#09111e"}}}},"$extensions":{"harness":{"contrast":[{"foreground":"{color.text}","background":"{color.bg}","large":false}]}}}`,
	})
	res, err := Build(dir, Options{})
	if err != nil {
		t.Fatalf("Build 失败：%v", err)
	}
	raw, err := os.ReadFile(res.Path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{
		"--color-c4-person:", `html[data-theme="dark"]`,
		"Tier 4 入口层", "Tier 0 基础层", "准入标准",
		"l2-dynamic-edges", "只读解析核心数据", "不修改外部状态",
		"Parse 解析核心模型", "Dark 模式", "renderSequenceSVG",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("C4 Studio HTML 缺少 %q", want)
		}
	}
}

func TestBuild_InspectorTogglePendingFilterAndL2Pin(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"docs/PRD.md":                   "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md": "# 架构总览\n- Status: Draft\n\n### MOD-01 cli\n- Status: Active\n- Paths: cmd/**\n- Public: cmd/main.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n",
	})
	res, err := Build(dir, Options{Target: "docs/architecture/overview.md"})
	if err != nil {
		t.Fatalf("Build 失败：%v", err)
	}
	raw, err := os.ReadFile(res.Path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	// 1. 详情栏按钮初始选中态与 inspOpen 正向绑定，禁止反转的 !inspOpen 选中逻辑
	if !strings.Contains(s, `id="btn-toggle-insp" class="active" aria-pressed="true"`) {
		t.Error("详情栏按钮初始应带 active 与 aria-pressed=true")
	}
	if strings.Contains(s, `classList.toggle('active',!inspOpen)`) {
		t.Error("详情栏按钮选中态不应与 inspOpen 反转")
	}
	// 2. 仅看待批使用独立 pending-dimmed 类，不与悬停 dimmed 冲突
	for _, want := range []string{
		".pending-dimmed",
		"function applyPendingFilter()",
		"if(l2PinnedMod)return;",
		"hl-pinned",
		"e.key==='Escape'",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("交互脚本/样式缺少 %q", want)
		}
	}
}

func TestBuild_BatchDigestSingleAndCascade(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"docs/PRD.md":                   "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md": "# 架构总览\n- Status: Draft\n\n### MOD-01 cli\n- Status: Active\n- Paths: cmd/**\n- Public: cmd/main.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n",
	})
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	pSingle, err := approval.PendingIn(s, "FR-001")
	if err != nil {
		t.Fatal(err)
	}
	wantSingle := approval.BatchDigest(s, pSingle)
	res1, err := Build(dir, Options{Target: "FR-001"})
	if err != nil {
		t.Fatal(err)
	}
	raw1, _ := os.ReadFile(res1.Path)
	if !strings.Contains(string(raw1), `id="batch-digest">`+wantSingle+`</code>`) {
		t.Fatalf("单目标评审页应展示精确批次校验码 %s", wantSingle)
	}
	pCasc, err := approval.CascadePendingIn(s, "FR-001")
	if err != nil {
		t.Fatal(err)
	}
	wantCasc := approval.BatchDigest(s, pCasc)
	res2, err := Build(dir, Options{Target: "FR-001", Cascade: true})
	if err != nil {
		t.Fatal(err)
	}
	raw2, _ := os.ReadFile(res2.Path)
	if !strings.Contains(string(raw2), `id="batch-digest">`+wantCasc+`</code>`) || wantCasc == wantSingle {
		t.Fatalf("级联评审页应展示不同的级联批次校验码 %s (single=%s)", wantCasc, wantSingle)
	}
}

func TestApprovalView_IF_068(t *testing.T) {
	dir := t.TempDir()
	path := "docs/PRD.md"
	doc := "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 原始需求\n- Status: Active\n- Release: 1\n- Priority: P0\n"
	writeFiles(t, dir, map[string]string{path: doc})
	s, e := workspace.Load(dir, workspace.LoadOptions{})
	if e != nil {
		t.Fatal(e)
	}
	s.Lock.Units = approval.Record(s, approval.Units(s), "review", time.Now())
	text := filepath.Join(dir, ".harness/approved-texts.json.gz")
	if e := s.Lock.WriteV3(filepath.Join(dir, "harness.lock"), text, nil); e != nil {
		t.Fatal(e)
	}
	writeFiles(t, dir, map[string]string{path: strings.Replace(doc, "原始需求", "修改需求", 1)})
	for _, want := range []string{"原始需求", "缺少旧文本基线"} {
		r, e := Build(dir, Options{Target: "FR-001"})
		if e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(r.Path)
		if e != nil || !strings.Contains(string(b), want) || !strings.Contains(string(b), "修改需求") {
			t.Fatal(want, e)
		}
		if want == "原始需求" {
			if e := os.Remove(text); e != nil {
				t.Fatal(e)
			}
		}
	}
}
