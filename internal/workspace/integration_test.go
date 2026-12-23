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
	s.Sources[0].src = nil
	s.Sources[0].Path = "missing"
	if _, err := s.IntegrationInputs("go"); err == nil {
		t.Fatal("missing file")
	}
	const file = ".harness/reports/go.jsonl"
	const body = `{"Action":"pass","Package":"m","Test":"TestA"}`
	write(t, root, file, body)
	if len(load().IntegrationProblems) == 0 {
		t.Fatal("bare report")
	}
	r, err := load().IntegrationRun("go")
	if err != nil {
		t.Fatal(err)
	}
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
