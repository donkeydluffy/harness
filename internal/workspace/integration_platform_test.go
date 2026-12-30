package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlatformIntegration_IF_096(t *testing.T) {
	for _, good := range []string{"windows", "linux", "darwin", "win-64"} {
		if !ValidPlatform(good) {
			t.Fatalf("应接受合法平台 %q", good)
		}
		if l, p, ok := ParseIntegrationRecordName(filepath.Base(IntegrationPathFor("go", good))); !ok || l != "go" || p != good {
			t.Fatalf("解析失败：%q -> %q %q %v", good, l, p, ok)
		}
	}
	for _, bad := range []string{"", "Win", "a--b", "-win", "win-", "../win", "a/b"} {
		if ValidPlatform(bad) {
			t.Fatalf("应拒绝非法平台 %q", bad)
		}
	}
	if _, _, ok := ParseIntegrationRecordName("integration-go--BAD.json"); ok {
		t.Fatal("非法平台文件名应解析失败")
	}

	dir := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("harness.json", `{"languages":["go"],"sourcePaths":["**/*.go"],"tools":{"go":{"test":"go test -json ./... > .harness/reports/go.jsonl","platformTests":{"windows":"go test -json -run TestWin ./... > .harness/reports/go-windows.jsonl"}}}}`)
	write("api.go", "package a\n")
	s, err := Load(dir, LoadOptions{WithSources: true})
	if err != nil || !strings.Contains(s.Config.Lang("go").PlatformTests["windows"], "go-windows.jsonl") {
		t.Fatalf("platformTests 加载失败：%v", err)
	}
	targets, err := s.ReportTargets([]string{".harness/reports/go.jsonl", ".harness/reports/go-windows.jsonl"})
	if err != nil || targets[".harness/reports/go.jsonl"] != "go" || targets[".harness/reports/go-windows.jsonl"] != "go--windows" {
		t.Fatalf("ReportTargets 异常：%v %v", targets, err)
	}
	jsonl := func(name string) string {
		return "{\"Action\":\"start\",\"Package\":\"p\"}\n{\"Action\":\"run\",\"Package\":\"p\",\"Test\":\"" + name + "\"}\n{\"Action\":\"pass\",\"Package\":\"p\",\"Test\":\"" + name + "\"}\n{\"Action\":\"pass\",\"Package\":\"p\"}\n"
	}
	pub := func(plat, id, rel, body string) {
		write(rel, body)
		run, err := s.IntegrationRunFor("go", plat)
		if err != nil {
			t.Fatal(plat, err)
		}
		zero := 0
		run.RunID, run.Complete, run.ExitCode, run.Reports = id, true, &zero, []ReportDigest{{Path: rel, Hash: Digest([]byte(body))}}
		raw, _ := json.Marshal(run)
		write(IntegrationPathFor("go", plat), string(raw))
	}
	pub("", "RUN-MAIN", ".harness/reports/go.jsonl", jsonl("TestLinux_AC_001_1_N1"))
	pub("windows", "RUN-WIN", ".harness/reports/go-windows.jsonl", jsonl("TestWin_AC_104_1_N1"))
	if loaded, err := Load(dir, LoadOptions{WithSources: true, WithTests: true}); err != nil || len(loaded.IntegrationProblems) != 0 || len(loaded.Tests) != 2 {
		t.Fatalf("多平台有效记录应合并加载：err=%v probs=%v tests=%+v", err, loaded.IntegrationProblems, loaded.Tests)
	}
	write("api.go", "package a\nvar X = 1\n")
	if stale, _ := Load(dir, LoadOptions{WithSources: true, WithTests: true}); len(stale.IntegrationProblems) < 2 || !strings.Contains(strings.Join(stale.IntegrationProblems, "\n"), "--platform windows") {
		t.Fatalf("源码变化后应同时报主/平台过期：%v", stale.IntegrationProblems)
	}
	write("harness.json", `{"languages":["go"],"sourcePaths":["**/*.go"],"tools":{"go":{"test":"go test -json ./... > .harness/reports/go.jsonl","platformTests":{"windows":"go test -json ./... > .harness/reports/go.jsonl"}}}}`)
	s2, err := Load(dir, LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s2.ReportTargets([]string{".harness/reports/go.jsonl"}); err == nil || !strings.Contains(err.Error(), "冲突") {
		t.Fatalf("同路径输出应报冲突：%v", err)
	}
	write("harness.json", `{"languages":["go"],"tools":{"go":{"platformTests":{"BadPlat":"echo x"}}}}`)
	if _, err := LoadConfig(filepath.Join(dir, "harness.json")); err == nil {
		t.Fatal("非法平台名配置应被拒绝")
	}

	// A-H1：只读验收必须按目标平台核对报告归属，拒绝平台记录指向主平台报告（或互换路径），且缺失平台记录时提示 --platform。
	swapDir := t.TempDir()
	wSwap := func(rel, body string) {
		p := filepath.Join(swapDir, filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	wSwap("harness.json", `{"languages":["go"],"sourcePaths":["**/*.go"],"tools":{"go":{"test":"go test -json ./... > .harness/reports/go.jsonl","platformTests":{"windows":"go test -json -run TestWin ./... > .harness/reports/go-windows.jsonl"}}}}`)
	wSwap("api.go", "package a\n")
	ss, err := Load(swapDir, LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	// 场景 1：仅放 go-windows.jsonl 无运行记录，应提示 --platform windows。
	wSwap(".harness/reports/go-windows.jsonl", jsonl("TestWin_AC_104_1_N1"))
	if miss, _ := Load(swapDir, LoadOptions{WithSources: true, WithTests: true}); !strings.Contains(strings.Join(miss.IntegrationProblems, "\n"), "--platform windows") {
		t.Fatalf("缺失平台运行记录应提示 --platform windows：%v", miss.IntegrationProblems)
	}
	// 场景 2：integration-go--windows.json 错指主平台报告 go.jsonl，必须报归属冲突。
	_ = os.Remove(filepath.Join(swapDir, ".harness/reports/go-windows.jsonl"))
	mainBody := jsonl("TestLinux_AC_001_1_N1")
	wSwap(".harness/reports/go.jsonl", mainBody)
	winRun, err := ss.IntegrationRunFor("go", "windows")
	if err != nil {
		t.Fatal(err)
	}
	zero := 0
	winRun.RunID, winRun.Complete, winRun.ExitCode = "RUN-SWAP", true, &zero
	winRun.Reports = []ReportDigest{{Path: ".harness/reports/go.jsonl", Hash: Digest([]byte(mainBody))}}
	rawWin, _ := json.Marshal(winRun)
	wSwap(IntegrationPathFor("go", "windows"), string(rawWin))
	if swapped, _ := Load(swapDir, LoadOptions{WithSources: true, WithTests: true}); !strings.Contains(strings.Join(swapped.IntegrationProblems, "\n"), "报告归属冲突") {
		t.Fatalf("平台记录错指主平台报告必须报报告归属冲突：%v", swapped.IntegrationProblems)
	}

	// A-H3：platformTests 命令引用的 Go -overlay 替换目标必须纳入输出重合保护。
	ovDir := t.TempDir()
	wOv := func(rel, body string) {
		p := filepath.Join(ovDir, filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	wOv("harness.json", `{"languages":["go"],"sourcePaths":["**/*.go"],"testReports":["reports/*.json",".harness/reports/*.jsonl"],"tools":{"go":{"test":"go test -json ./... > .harness/reports/go.jsonl","platformTests":{"windows":"go test -json -overlay build/win.json ./... > .harness/reports/go-windows.jsonl"}}}}`)
	wOv("api.go", "package a\n")
	wOv("build/win.json", `{"Replace":{"api.go":"reports/data.json"}}`)
	wOv("reports/data.json", "package a\n")
	so, err := Load(ovDir, LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := so.ReportTargets([]string{"reports/data.json"}); err == nil || !strings.Contains(err.Error(), "报告与输入重合") {
		t.Fatalf("platformTests -overlay 替换文件应受输出重合保护：%v", err)
	}
}
