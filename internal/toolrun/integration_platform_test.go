package toolrun

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func buildEmitter(t *testing.T, dir string) string {
	t.Helper()
	src := filepath.Join(t.TempDir(), "emit.go")
	code := `package main
import "os"
func main() {
	_, _ = os.Stdout.WriteString("<testsuite><testcase name='" + os.Args[1] + "'/></testsuite>")
}`
	if err := os.WriteFile(src, []byte(code), 0o644); err != nil {
		t.Fatal(err)
	}
	name := "emit"
	if runtime.GOOS == "windows" {
		name = "emit.exe"
	}
	bin := filepath.Join(dir, name)
	if out, err := exec.Command("go", "build", "-o", bin, src).CombinedOutput(); err != nil {
		t.Fatalf("build emitter: %v\n%s", err, out)
	}
	if _, err := exec.LookPath("sh"); err == nil {
		return "./" + name
	}
	return name
}

func TestPlatformExecutionAndCollect_IF_097(t *testing.T) {
	plat := runtime.GOOS
	otherOS := "darwin"
	if plat == "darwin" {
		otherOS = "windows"
	}
	dir := t.TempDir()
	emit := buildEmitter(t, dir)
	write := func(root, rel, body string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := `{"languages":["go"],"sourcePaths":["api.go"],"tools":{"go":{"test":"` + emit + ` TestMain_AC_001_1_N1 > .harness/reports/go.xml","platformTests":{"` + plat + `":"` + emit + ` TestPlat_AC_104_1_N1 > .harness/reports/go-` + plat + `.xml"}}}}`
	write(dir, "harness.json", cfg)
	write(dir, "api.go", "package a\n")
	s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := IntegrationPlatform(s, "", plat); err == nil || !strings.Contains(err.Error(), "--lang") {
		t.Fatalf("缺少 --lang 应报错：%v", err)
	}
	if err := IntegrationPlatform(s, "go", "BadPlat"); err == nil || !strings.Contains(err.Error(), "无效") {
		t.Fatalf("非法平台标识应报错：%v", err)
	}
	if err := IntegrationPlatform(s, "go", otherOS); err == nil || !strings.Contains(err.Error(), "不一致") {
		t.Fatalf("非目标操作系统伪造执行应报错：%v", err)
	}

	// 本地模式（无 HARNESS_SHARD_ID）：主平台与补充平台交替重跑，互不误删彼此报告。
	t.Setenv("HARNESS_SHARD_ID", "")
	if err := Integration(s, "go"); err != nil {
		t.Fatal(err)
	}
	if err := IntegrationPlatform(s, "go", plat); err != nil {
		t.Fatal(err)
	}
	platXML, err := os.ReadFile(filepath.Join(dir, ".harness/reports/go-"+plat+".xml"))
	if err != nil || !strings.Contains(string(platXML), "TestPlat_AC_104_1_N1") {
		t.Fatalf("平台报告缺失：%v %s", err, platXML)
	}
	// 启用分片模式重跑主平台与补充平台：既验证重跑主平台不误删平台报告，又暂存双分片供 Collect 验证。
	t.Setenv("HARNESS_SHARD_ID", "pipe-plat-1")
	t.Setenv("HARNESS_SHARD_ROOT", dir)
	if err := Integration(s, "go"); err != nil {
		t.Fatal(err)
	}
	mainXML, err := os.ReadFile(filepath.Join(dir, ".harness/reports/go.xml"))
	if err != nil || !strings.Contains(string(mainXML), "TestMain_AC_001_1_N1") {
		t.Fatalf("主报告缺失：%v %s", err, mainXML)
	}
	if got, err := os.ReadFile(filepath.Join(dir, ".harness/reports/go-"+plat+".xml")); err != nil || string(got) != string(platXML) {
		t.Fatalf("重跑主平台误删了平台报告：%v", err)
	}
	if err := IntegrationPlatform(s, "go", plat); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, ".harness/reports/go.xml")); err != nil || string(got) != string(mainXML) {
		t.Fatalf("平台执行破坏了主报告：%v", err)
	}
	// 补齐主分片的 lint/unit 暂存，验证 Collect 在干净检出一次性还原主分片与平台补充分片。
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	hdr, _ := json.Marshal(struct{ SourceHash string }{SourceHash: s.SourceHash()})
	for _, kind := range []string{"lint", "unit"} {
		p := filepath.ToSlash(testreport.LintPath("", ""))
		if kind == "unit" {
			p = filepath.ToSlash(testreport.UnitPath("", ""))
		}
		write(dir, p, string(hdr))
		if err := stageCI(root, "go", kind, []workspace.ReportDigest{{Path: p}}); err != nil {
			t.Fatal(kind, err)
		}
	}

	binName := strings.TrimPrefix(emit, "./")
	binBytes, err := os.ReadFile(filepath.Join(dir, binName))
	if err != nil {
		t.Fatal(err)
	}
	cloneClean := func() string {
		dst := t.TempDir()
		write(dst, "harness.json", cfg)
		write(dst, "api.go", "package a\n")
		if err := os.WriteFile(filepath.Join(dst, binName), binBytes, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.CopyFS(filepath.Join(dst, ".harness/session/shards"), os.DirFS(filepath.Join(dir, ".harness/session/shards"))); err != nil {
			t.Fatal(err)
		}
		return dst
	}
	clean := cloneClean()
	cs, err := workspace.Load(clean, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := Collect(cs); err != nil {
		t.Fatalf("Collect 跨平台分片失败：%v", err)
	}
	loaded, err := workspace.Load(clean, workspace.LoadOptions{WithSources: true, WithTests: true})
	if err != nil || len(loaded.IntegrationProblems) != 0 || len(loaded.Tests) != 2 {
		t.Fatalf("汇总后应无问题且合并 2 条用例：err=%v probs=%v tests=%+v", err, loaded.IntegrationProblems, loaded.Tests)
	}
	// 错误流水线标识拒绝且零写入。
	badClean := cloneClean()
	t.Setenv("HARNESS_SHARD_ID", "wrong-pipe")
	bs, _ := workspace.Load(badClean, workspace.LoadOptions{WithSources: true})
	if err := Collect(bs); err == nil {
		t.Fatal("错误流水线标识应拒绝 Collect")
	}
	if _, err := os.Stat(filepath.Join(badClean, ".harness/reports/go.xml")); !os.IsNotExist(err) {
		t.Fatalf("失败的 Collect 不得写入目标文件：%v", err)
	}

	// A-H2：主分片 integration-go.json 携带非空 platform 字段时 Collect 必须整组拒绝且零写入。
	t.Setenv("HARNESS_SHARD_ID", "pipe-plat-1")
	spoof := cloneClean()
	mainRecPath := filepath.Join(spoof, ".harness/session/shards/harness-reports-go/.harness/reports/integration-go.json")
	var mainRec workspace.IntegrationRun
	rawMain, _ := os.ReadFile(mainRecPath)
	_ = json.Unmarshal(rawMain, &mainRec)
	mainRec.Platform = plat
	patchedRec, _ := json.Marshal(mainRec)
	_ = os.WriteFile(mainRecPath, patchedRec, 0o644)
	manPath := filepath.Join(spoof, ".harness/session/shards/harness-reports-go/integration.manifest")
	var man shipment
	rawMan, _ := os.ReadFile(manPath)
	_ = json.Unmarshal(rawMan, &man)
	for i := range man.Files {
		if man.Files[i].Path == ".harness/reports/integration-go.json" {
			man.Files[i].Hash = workspace.Digest(patchedRec)
		}
	}
	patchedMan, _ := json.Marshal(man)
	_ = os.WriteFile(manPath, patchedMan, 0o644)
	spSnap, _ := workspace.Load(spoof, workspace.LoadOptions{WithSources: true})
	if err := Collect(spSnap); err == nil {
		t.Fatal("带非空 platform 字段的主分片运行记录应被 Collect 拒绝")
	}
	if _, err := os.Stat(filepath.Join(spoof, ".harness/reports/go.xml")); !os.IsNotExist(err) {
		t.Fatalf("A-H2 失败后不得写入任何报告：%v", err)
	}

	// A-H4：直接调用 IntegrationPlatform 但未配置 platformTests 时必须零写盘拒绝。
	noPlatDir := t.TempDir()
	write(noPlatDir, "harness.json", `{"languages":["go"],"sourcePaths":["api.go"]}`)
	write(noPlatDir, "api.go", "package a\n")
	ns, err := workspace.Load(noPlatDir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := IntegrationPlatform(ns, "go", plat); err == nil || !strings.Contains(err.Error(), "platformTests") {
		t.Fatalf("未配置 platformTests 直接调用 IntegrationPlatform 应拒绝：%v", err)
	}
	if _, err := os.Stat(filepath.Join(noPlatDir, ".harness/reports")); !os.IsNotExist(err) {
		t.Fatalf("A-H4 拒绝后不得残留 .harness/reports：%v", err)
	}

	// A-M2：单语言分片使用 --lang go 暂存 lint-go.json / unit-go.json 时 verifyShard 与 Collect 应兼容通过。
	langDir := t.TempDir()
	write(langDir, "harness.json", cfg)
	write(langDir, "api.go", "package a\n")
	_ = os.WriteFile(filepath.Join(langDir, binName), binBytes, 0o755)
	ls, err := workspace.Load(langDir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HARNESS_SHARD_ID", "pipe-lang-1")
	t.Setenv("HARNESS_SHARD_ROOT", langDir)
	if err := Integration(ls, "go"); err != nil {
		t.Fatal(err)
	}
	lRoot, err := os.OpenRoot(langDir)
	if err != nil {
		t.Fatal(err)
	}
	defer lRoot.Close()
	lHdr, _ := json.Marshal(struct{ SourceHash string }{SourceHash: ls.LangSourceHash("go")})
	for _, kind := range []string{"lint", "unit"} {
		p := filepath.ToSlash(testreport.LintPath("", "go"))
		if kind == "unit" {
			p = filepath.ToSlash(testreport.UnitPath("", "go"))
		}
		write(langDir, p, string(lHdr))
		if err := stageCI(lRoot, "go", kind, []workspace.ReportDigest{{Path: p}}); err != nil {
			t.Fatalf("单语言分片带 --lang 暂存 %s 应通过：%v", kind, err)
		}
	}
}
