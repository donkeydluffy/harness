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

func TestCI_PlatformTestsMatrix(t *testing.T) {
	// 1. 单语言配置 platformTests（普通用户项目）：切换跨 OS 分片矩阵，不注入自举 WSL 步骤。
	dir := t.TempDir()
	cfg := `{
  "languages": ["go"],
  "tools": {
    "go": {
      "platformTests": {
        "windows": "go test -json -run TestWindows ./... > .harness/reports/go-windows.jsonl",
        "darwin": "go test -json -run TestDarwin ./... > .harness/reports/go-darwin.jsonl"
      }
    }
  }
}`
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
	for _, sub := range []string{
		"  go:\n    runs-on: ubuntu-latest\n",
		"  go-darwin:\n    runs-on: macos-latest\n",
		"  go-windows:\n    runs-on: windows-latest\n",
		"git config --global core.autocrlf false\n",
		"run: harness check integration --lang go --platform darwin\n",
		"run: harness check integration --lang go --platform windows\n",
		"name: harness-reports-go--darwin\n",
		"path: .harness/session/shards/harness-reports-go--darwin/\n",
		"name: harness-reports-go--windows\n",
		"path: .harness/session/shards/harness-reports-go--windows/\n",
		"needs: [go, go-darwin, go-windows]\n",
		"run: harness check collect\n",
	} {
		if !strings.Contains(gh, sub) {
			t.Errorf("platformTests GitHub CI 缺少 %q：\n%s", sub, gh)
		}
	}
	if strings.Contains(gh, "setup-wsl") || strings.Contains(gh, "harness check lint --lang go --platform") || strings.Contains(gh, "harness check unit --lang go --platform") {
		t.Fatalf("普通用户项目不应包含自举 WSL 步骤或重复 lint/unit：\n%s", gh)
	}
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want, err := scaffold.Expected(s)
	if err != nil || !bytes.Equal(want[".github/workflows/harness.yml"], ghBytes) {
		t.Fatalf("platformTests GitHub Expected mismatch: %v", err)
	}

	// GitLab 跨平台补充分片
	if _, err := scaffold.Generate(dir, scaffold.InitOptions{Languages: []string{"go"}, CI: "gitlab", CIVersion: "0.2.900"}); err != nil {
		t.Fatal(err)
	}
	glBytes, err := os.ReadFile(filepath.Join(dir, ".gitlab-ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	gl := string(glBytes)
	for _, sub := range []string{
		"harness-go:\n",
		"harness-go-darwin:\n",
		"harness-go-windows:\n",
		"- harness check integration --lang go --platform darwin\n",
		"- harness check integration --lang go --platform windows\n",
		"- .harness/session/shards/harness-reports-go--windows/\n",
		"needs: [harness-go, harness-go-darwin, harness-go-windows]\n",
		"- harness check collect\n",
	} {
		if !strings.Contains(gl, sub) {
			t.Errorf("platformTests GitLab CI 缺少 %q：\n%s", sub, gl)
		}
	}
	s, err = workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want, err = scaffold.Expected(s)
	if err != nil || !bytes.Equal(want[".gitlab-ci.yml"], glBytes) {
		t.Fatalf("platformTests GitLab Expected mismatch: %v", err)
	}

	// 2. SelfHosted（harness 自身仓库）windows 补充作业注入 WSL2 准备与 Linux harness 交叉编译。
	selfDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(selfDir, "go.mod"), []byte("module github.com/donkeydluffy/harness\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	selfCfg := `{"languages":["go"],"tools":{"go":{"platformTests":{"windows":"go test -json -run TestWindows ./internal/app > .harness/reports/go-windows.jsonl"}}}}`
	if err := os.WriteFile(filepath.Join(selfDir, "harness.json"), []byte(selfCfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := scaffold.Generate(selfDir, scaffold.InitOptions{Languages: []string{"go"}, CI: "github"}); err != nil {
		t.Fatal(err)
	}
	selfGH, err := os.ReadFile(filepath.Join(selfDir, ".github/workflows/harness.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, sub := range []string{
		"  go:\n    runs-on: ubuntu-latest\n",
		"  go-windows:\n    runs-on: windows-latest\n",
		"uses: Vampire/setup-wsl@v7\n",
		"distribution: Ubuntu-24.04\n",
		"GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build",
		"MSYS_NO_PATHCONV=1 wsl -d Ubuntu-24.04 -u root -e sh -c 'cat > /usr/local/bin/harness && chmod 0755 /usr/local/bin/harness'",
		"needs: [go, go-windows]\n",
	} {
		if !strings.Contains(string(selfGH), sub) {
			t.Errorf("self-hosted GitHub CI 缺少 %q：\n%s", sub, string(selfGH))
		}
	}
	sSelf, err := workspace.Load(selfDir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	wantSelf, err := scaffold.Expected(sSelf)
	if err != nil || !bytes.Equal(wantSelf[".github/workflows/harness.yml"], selfGH) {
		t.Fatalf("self-hosted GitHub Expected mismatch: %v", err)
	}
}

// 固定版本样本与历史迁移测试只使用当前源码构建，登记仅对本包测试有效。
func init() {
	scaffold.VerifiedCIBuilds = "0.2.900:2,0.22.0:2,0.23.0:2,0.24.0:2,0.25.0:2"
}
