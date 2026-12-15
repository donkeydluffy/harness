package preview_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func buildHarnessBin(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "harness")
	cmd := exec.Command("go", "build", "-o", bin, "../../cmd/harness")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("构建 harness 失败：%v\n%s", err, out)
	}
	return bin
}

func runCLI(t *testing.T, bin, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("harness %v 失败：%v\n%s", args, err, out)
	}
	return string(out)
}

func writeRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestQualityTree_AC_071_4_N1(t *testing.T) {
	bin := buildHarnessBin(t)
	dir := writeRepo(t, map[string]string{
		"docs/PRD.md": "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n\n" +
			"### NFR-001 响应延迟\n- Status: Active\n- Release: 1\n- Type: Quantitative\n- Priority: P0\n- Attribute: Performance\n- Stimulus: 并发查询\n- Environment: 正常负载\n- Response: p95 < 200ms\n- Fitness: prd.13\n\n" +
			"### NFR-002 安全评审\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n- Attribute: Security\n- Fitness: manual (定期人工渗透)\n",
		"docs/architecture/overview.md": "# 架构总览\n- Status: Draft\n",
	})
	traceMD := runCLI(t, bin, dir, "trace", "--quality", "--format", "md")
	for _, want := range []string{"# 质量场景树", "## Performance", "## Security", "NFR-001", "prd.13", "通过 (pass)", "人工豁免 (manual)"} {
		if !strings.Contains(traceMD, want) {
			t.Errorf("trace --quality md 缺少 %q：\n%s", want, traceMD)
		}
	}
	outPath := strings.TrimSpace(runCLI(t, bin, dir, "preview"))
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	html := string(raw)
	for _, want := range []string{
		`data-tab="quality"`, `data-attribute="Performance"`, `data-attribute="Security"`,
		`data-qual-id="NFR-001" data-qual-status="pass"`, `data-qual-id="NFR-002" data-qual-status="manual"`,
		"prd.13", "◎ 人工豁免 (manual)", "--color-info:",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("preview HTML 缺少 %q", want)
		}
	}
	if strings.Contains(html, "http://") || strings.Contains(html, "https://") {
		t.Fatal("离线评审页不应含外部网络链接")
	}
}

func TestQualityTree_AC_071_4_B1(t *testing.T) {
	bin := buildHarnessBin(t)
	dir := writeRepo(t, map[string]string{
		"docs/PRD.md": "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n\n" +
			"### NFR-001 扩展场景\n- Status: Active\n- Release: 1\n- Type: Scenario\n- Priority: P1\n- Adds: 新插件\n- Allowed-Paths: internal/ext/**\n- Closed-Modules: MOD-01\n\n" +
			"### NFR-002 未绑定约束\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P2\n",
		"docs/architecture/overview.md": "# 架构总览\n- Status: Draft\n",
	})
	var rep struct {
		Groups []struct {
			Attribute string `json:"attribute"`
			Items     []struct {
				ID, Status string
				Fitness    []string
			} `json:"items"`
		} `json:"groups"`
	}
	if err := json.Unmarshal([]byte(runCLI(t, bin, dir, "trace", "--quality", "--format", "json")), &rep); err != nil {
		t.Fatalf("trace --quality json 解析失败：%v", err)
	}
	if len(rep.Groups) != 2 || rep.Groups[0].Attribute != "Modifiability" || rep.Groups[1].Attribute != "Uncategorized" || rep.Groups[1].Items[0].Status != "unbound" {
		t.Fatalf("默认归组或未绑定状态不符：%+v", rep.Groups)
	}
	raw, err := os.ReadFile(strings.TrimSpace(runCLI(t, bin, dir, "preview")))
	if err != nil {
		t.Fatal(err)
	}
	html := string(raw)
	for _, want := range []string{
		`data-attribute="Modifiability"`, `data-attribute="Uncategorized"`,
		`data-qual-id="NFR-001" data-qual-status="` + rep.Groups[0].Items[0].Status + `"`,
		`data-qual-id="NFR-002" data-qual-status="unbound"`,
		"○ 未绑定 (unbound)", "未绑定自动适应度函数", "arch.04",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("preview HTML 缺少默认归组或未绑定标识 %q", want)
		}
	}
}
