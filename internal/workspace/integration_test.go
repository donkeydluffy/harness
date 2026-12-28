package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestIntegrationInputs_IF_096(t *testing.T) {
	root := t.TempDir()
	write(t, root, "app.go", "package a")
	write(t, root, "lib.py", "value=1")
	write(t, root, "harness.json", `{"integrationInputs":{"go":["lib.py"]}}`)
	write(t, root, "app_integration_test.go", "package a")
	write(t, root, "go.mod", "module a")
	load := func() *Snapshot {
		s, err := Load(root, LoadOptions{WithSources: true, WithTests: true})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	get := func(s *Snapshot) IntegrationInputs {
		x, err := s.IntegrationInputs("go")
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	s := load()
	base := get(s)
	slices.Reverse(s.Sources)
	write(t, root, "docs/progress.md", "Done")
	if get(s) != base || get(load()) != base {
		t.Fatal("unstable inputs")
	}
	write(t, root, "lib.py", "value=2")
	if x := get(load()); x.SourceHash == base.SourceHash || x.TestHash != base.TestHash {
		t.Fatal(x)
	}
	write(t, root, "app_integration_test.go", "package a\n// changed")
	if get(load()).TestHash == base.TestHash {
		t.Fatal("test not hashed")
	}
	write(t, root, "go.mod", "module b")
	if get(load()).ConfigHash == base.ConfigHash {
		t.Fatal("config not hashed")
	}
	if _, err := load().IntegrationInputs("rust"); err == nil {
		t.Fatal("missing language")
	}
	for _, f := range s.Sources {
		if f.Path == "app.go" {
			f.src = nil
			f.Path = "missing"
		}
	}
	if _, err := s.IntegrationInputs("go"); err == nil {
		t.Fatal("missing file")
	}
	const file = ".harness/reports/go.jsonl"
	const body = `{"Action":"start","Package":"m"}
{"Action":"run","Package":"m","Test":"TestA"}
{"Action":"pass","Package":"m","Test":"TestA"}
{"Action":"pass","Package":"m"}`
	write(t, root, file, body)
	if len(load().IntegrationProblems) == 0 {
		t.Fatal("bare report")
	}
	r, err := load().IntegrationRun("go")
	if err != nil {
		t.Fatal(err)
	}
	r.RunID = "fixture-" + r.Language
	r.Complete = true
	r.ExitCode = new(int)
	r.Reports = []ReportDigest{{file, Digest([]byte(body))}}
	raw, _ := json.Marshal(r)
	write(t, root, IntegrationPath("go"), string(raw))
	if got := load().IntegrationProblems; len(got) != 0 {
		t.Fatal(got)
	}
	check := func(want string) {
		if msgs := load().IntegrationProblems; !strings.Contains(strings.Join(msgs, " "), want) {
			t.Fatal(want, msgs)
		}
	}
	write(t, root, file, body+" ")
	check("报告内容")
	write(t, root, "go.sum", "updated")
	check("输入")
	if err := os.Remove(filepath.Join(root, file)); err != nil {
		t.Fatal(err)
	}
	check("缺失")
	write(t, root, IntegrationPath("go"), "{")
	check("损坏")
}

func TestIntegrationDeclarations_IF_096(t *testing.T) {
	root := t.TempDir()
	write(t, root, "app.go", "package main")
	write(t, root, "other.py", "x=1")
	write(t, root, "requirements.txt", "a")
	write(t, root, "fixtures/a.txt", "a")
	get := func(extra string) IntegrationInputs {
		t.Helper()
		write(t, root, "harness.json", `{"languages":["go","python"],"integrationInputs":{"go":[`+extra+`]}}`)
		s, err := Load(root, LoadOptions{WithSources: true})
		if err != nil {
			t.Fatal(err)
		}
		v, err := s.IntegrationInputs("go")
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	base := get("")
	write(t, root, "other.py", "x=2")
	write(t, root, "requirements.txt", "b")
	if get("") != base {
		t.Fatal("unrelated language invalidated Go")
	}
	const both = `"other.py","fixtures/**"`
	a := get(both)
	if a == base || a != get(`"fixtures/**","other.py"`) {
		t.Fatal("pattern order")
	}
	write(t, root, "other.py", "x=3")
	b := get(both)
	if a == b {
		t.Fatal("declared foreign source ignored")
	}
	write(t, root, "fixtures/nested/b.bin", "b")
	if get(both) == b {
		t.Fatal("addition ignored")
	}
	if err := os.Remove(filepath.Join(root, "fixtures/nested/b.bin")); err != nil {
		t.Fatal(err)
	}
	if get(both) != b {
		t.Fatal("removal ignored")
	}
	write(t, root, "app.go", "package changed")
	if get(both).SourceHash == b.SourceHash {
		t.Fatal("lost default sources")
	}
}

func TestInvalidDeclarations_IF_010(t *testing.T) {
	root := t.TempDir()
	write(t, root, "main.go", "package main")
	write(t, root, ".harness/reports/a.xml", "x")
	if err := os.Symlink(filepath.Join(t.TempDir(), "missing"), filepath.Join(root, "external")); err != nil {
		t.Fatal(err)
	}
	for _, entry := range []string{`"invalid":["main.go"]`, `"go":["../a"]`, `"go":["bad["]`, `"go":["none/**"]`, `"go":["external"]`, `"go":[".harness/reports/a.xml"]`, `"go":["/outside"]`, `"go":[""]`} {
		write(t, root, "harness.json", `{"languages":["go"],"integrationInputs":{`+entry+`}}`)
		s, err := Load(root, LoadOptions{WithSources: true})
		if err == nil {
			_, err = s.IntegrationInputs("go")
		}
		if err == nil || !strings.Contains(err.Error(), "integrationInputs") {
			t.Errorf("invalid %s: %v", entry, err)
		}
	}
}

func TestClobberAndMissingPrefixPath_IF_096(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	write(t, root, "app.go", "package a")
	write(t, root, "sub/keep", "")
	write(t, outside, "sub/file", "")
	if err := os.Symlink(filepath.Join(outside, "sub"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	load := func(testCmd string) (*Snapshot, error) {
		cfg, _ := json.Marshal(map[string]any{
			"languages":   []string{"go"},
			"testReports": []string{"out/**/*.xml", ".harness/reports/*.jsonl"},
			"tools":       map[string]any{"go": map[string]string{"test": testCmd}},
		})
		write(t, root, "harness.json", string(cfg))
		return Load(root, LoadOptions{WithSources: true})
	}
	// N1：已存在普通子目录经 .. 折叠及合法 >| 强制覆盖输出应放行并正确归属。
	for _, okCmd := range []string{
		"go test -json ./... >| out/nest/x.xml",
		"go test -json ./... > sub/../out/nest/x.xml",
		"go test -json ./... >| sub/../out/nest/x.xml",
		"env sh -c 'go test -json ./... >| out/nest/x.xml'",
	} {
		s, err := load(okCmd)
		if err != nil {
			t.Fatal(okCmd, err)
		}
		owners, err := s.ReportOwners([]string{"out/nest/x.xml"})
		if err != nil || owners["out/nest/x.xml"] != "go" {
			t.Fatalf("应放行合法输出 %q：owners=%v err=%v", okCmd, owners, err)
		}
	}
	// E1 & B1：>| 指向链接加 .. 绕行、越界路径、动态输出，以及不存在前缀后接 .. 均须拒绝。
	for _, badCmd := range []string{
		"echo x >| link/../out/nest/x.xml",
		"env sh -c 'echo x >| link/../out/nest/x.xml'",
		"echo x >| ../escape.xml",
		`echo x >| "$OUT"`,
		"echo x > missing/../out/nest/x.xml",
		"echo x >| missing/../out/nest/x.xml",
		"echo x > out/missing/../x.xml",
		"env sh -c 'echo x >| missing/../out/nest/x.xml'",
	} {
		s, err := load(badCmd)
		if err != nil {
			t.Fatal(badCmd, err)
		}
		if _, err := s.ReportOwners(nil); err == nil {
			t.Fatalf("应拒绝非法重定向/缺失前缀路径 %q", badCmd)
		}
	}
}
