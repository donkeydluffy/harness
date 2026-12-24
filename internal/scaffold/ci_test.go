package scaffold_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/scaffold"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestCI_SingleLangCustomTestAndCwd(t *testing.T) {
	dir := t.TempDir()
	cfg := `{"languages":["go"],"tools":{"go":{"test":"go test -race ./...","cwd":"srv"}}}`
	if err := os.WriteFile(filepath.Join(dir, "harness.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := scaffold.Generate(dir, scaffold.InitOptions{Languages: []string{"go"}, CI: "github", CIVersion: "0.2.900"}); err != nil {
		t.Fatal(err)
	}
	ghBytes, err := os.ReadFile(filepath.Join(dir, ".github/workflows/harness.yml"))
	if err != nil {
		t.Fatal(err)
	}
	gh := string(ghBytes)
	if strings.Contains(gh, "needs:") || strings.Contains(gh, "working-directory:") || strings.Contains(gh, "go test -race") || !strings.Contains(gh, "run: harness check integration\n") {
		t.Fatalf("single-lang GitHub CI:\n%s", gh)
	}
	// Expected(s) 应与 Generate 产出一致
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want, err := scaffold.Expected(s)
	if err != nil || !bytes.Equal(want[".github/workflows/harness.yml"], ghBytes) {
		t.Fatalf("Expected mismatch: %v", err)
	}

	// GitLab 单语言 cwd
	if _, err := scaffold.Generate(dir, scaffold.InitOptions{Languages: []string{"go"}, CI: "gitlab", CIVersion: "0.2.900"}); err != nil {
		t.Fatal(err)
	}
	glBytes, err := os.ReadFile(filepath.Join(dir, ".gitlab-ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	gl := string(glBytes)
	if strings.Contains(gl, "needs:") || strings.Contains(gl, "cd srv") || !strings.Contains(gl, "- harness check integration\n") {
		t.Fatalf("single-lang GitLab CI:\n%s", gl)
	}
}

func TestCI_MultiLangGitHubAndGitLab(t *testing.T) {
	dir := t.TempDir()
	cfg := `{
  "languages": ["rust", "go", "python"],
  "testReports": ["reports/python.xml",".harness/reports/*.xml",".harness/reports/*.jsonl"],
  "tools": {
    "rust": {"cwd": "crates", "runner": "ubuntu-latest"},
    "go": {"runner": "macos-latest"},
    "python": {"runner": "windows-latest", "test": "pytest"}
  }
}`
	if err := os.WriteFile(filepath.Join(dir, "harness.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := scaffold.Generate(dir, scaffold.InitOptions{Languages: []string{"rust", "go", "python"}, CI: "github", CIVersion: "0.2.900"}); err != nil {
		t.Fatal(err)
	}
	ghBytes, err := os.ReadFile(filepath.Join(dir, ".github/workflows/harness.yml"))
	if err != nil {
		t.Fatal(err)
	}
	gh := string(ghBytes)
	if strings.Contains(gh, "reports/python.xml") || strings.Contains(gh, "merge-multiple: true") {
		t.Fatal(gh)
	}
	for _, sub := range []string{
		"  rust:\n    runs-on: ubuntu-latest\n",
		"  go:\n    runs-on: macos-latest\n",
		"  python:\n    runs-on: windows-latest\n",
		"shell: bash\n",
		"path: .harness/session/shards/harness-reports-python/", "harness check integration --lang rust\n", "include-hidden-files: true", "harness check integration --lang python",
		"harness_0.2.900_linux_amd64.tar.gz",
		"harness_0.2.900_darwin_arm64.tar.gz",
		"shasum -a 256 -c -",
		"harness_0.2.900_windows_amd64.zip",
		"unzip -o harness_0.2.900_windows_amd64.zip harness.exe",
		"harness check lint --lang rust",
		"harness check unit --lang rust",
		"harness check lint --lang go",
		"harness check unit --lang go",
		"harness check lint --lang python",
		"harness check unit --lang python",
		"name: harness-reports-rust",
		"needs: [rust, go, python]",
		"actions/download-artifact@v4",
		"run: harness check smoke\n",
		"run: harness check\n",
	} {
		if !strings.Contains(gh, sub) {
			t.Errorf("multi-lang GitHub CI 缺少 %q：\n%s", sub, gh)
		}
	}
	// Expected(s) 与 Generate 一致
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want, err := scaffold.Expected(s)
	if err != nil || !bytes.Equal(want[".github/workflows/harness.yml"], ghBytes) {
		t.Fatalf("multi-lang GitHub Expected mismatch: %v", err)
	}

	// GitLab 多语言
	if _, err := scaffold.Generate(dir, scaffold.InitOptions{Languages: []string{"rust", "go", "python"}, CI: "gitlab", CIVersion: "0.2.900"}); err != nil {
		t.Fatal(err)
	}
	glBytes, err := os.ReadFile(filepath.Join(dir, ".gitlab-ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	gl := string(glBytes)
	if strings.Contains(gl, "reports/python.xml") || strings.Contains(gl, ".harness/reports/") {
		t.Fatal(gl)
	}
	for _, sub := range []string{
		"stages:\n  - lang\n  - check\n",
		"harness-rust:\n",
		"harness-go:\n",
		"harness-python:\n",
		"- .harness/session/shards/harness-reports-python/", "- harness check integration --lang rust",
		"- harness check lint --lang rust\n",
		"- harness check unit --lang rust\n",
		"artifacts:\n    paths:\n      - .harness/session/shards/harness-reports-rust/\n",
		"needs: [harness-rust, harness-go, harness-python]",
		"- harness check\n",
	} {
		if !strings.Contains(gl, sub) {
			t.Errorf("multi-lang GitLab CI 缺少 %q：\n%s", sub, gl)
		}
	}
	s, err = workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want, err = scaffold.Expected(s)
	if err != nil || !bytes.Equal(want[".gitlab-ci.yml"], glBytes) {
		t.Fatalf("multi-lang GitLab Expected mismatch: %v", err)
	}
}

// 固定版本样本与历史迁移测试只使用当前源码构建，登记仅对本包测试有效。
func init() {
	scaffold.VerifiedCIBuilds = "0.2.900:2,0.22.0:2,0.23.0:2,0.24.0:2,0.25.0:2"
}
