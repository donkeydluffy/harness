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
	if s2, err := Load(dir, LoadOptions{WithSources: true}); err == nil {
		if _, err := s2.ReportTargets([]string{".harness/reports/go.jsonl"}); err == nil || !strings.Contains(err.Error(), "冲突") {
			t.Fatalf("同路径输出应报冲突：%v", err)
		}
	}
	write("harness.json", `{"languages":["go"],"tools":{"go":{"platformTests":{"BadPlat":"echo x"}}}}`)
	if _, err := LoadConfig(filepath.Join(dir, "harness.json")); err == nil {
		t.Fatal("非法平台名配置应被拒绝")
	}
}
