package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIntegrationResources_IF_096(t *testing.T) {
	for _, tt := range []struct{ name, language, cmd, file string }{
		{"embed", "go", "go test ./...", "pkg/templates/a.txt"},
		{"hidden", "go", "go test ./...", "pkg/templates/.meta"},
		{"quoted", "go", "go test ./...", "pkg/a b.txt"},
		{"fixture", "go", "go test ./...", "pkg/testdata/.nested/fixture"},
		{"overlay", "go", "go test -overlay=cfg/map.json", "replace.data"},
		{"manifest", "go", "go test -overlay cfg/map.json", "cfg/map.json"},
		{"script", "go", "sh ./run.sh", "run.sh"},
		{"nextest", "rust", "cargo nextest run", ".config/nextest.toml"},
		{"config", "rust", "cargo nextest run --config-file cfg/ci.toml", "cfg/ci.toml"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg, _ := json.Marshal(map[string]any{"tools": map[string]any{tt.language: map[string]string{"cwd": "sub", "test": tt.cmd}}})
			write(t, dir, "harness.json", string(cfg))
			write(t, dir, "sub/pkg/a.go", "package a\nimport _ \"embed\"\n//go:embed all:templates \"a b.txt\"\nvar a string\n")
			write(t, dir, "sub/src/lib.rs", "fn main() {}")
			for _, p := range []string{"pkg/templates/a.txt", "pkg/a b.txt", "replace.data", tt.file} {
				write(t, dir, "sub/"+p, "1")
			}
			const overlay = `{"Replace":{"pkg/a.go":"replace.data"}}`
			write(t, dir, "sub/cfg/map.json", overlay)
			get := func() IntegrationInputs {
				s, err := Load(dir, LoadOptions{WithSources: true})
				if err != nil {
					t.Fatal(err)
				}
				x, err := s.IntegrationInputs(tt.language)
				if err != nil {
					t.Fatal(err)
				}
				return x
			}
			old := get()
			text := "2"
			if tt.name == "manifest" {
				text = overlay + " "
			}
			write(t, dir, "sub/"+tt.file, text)
			if get() == old {
				t.Fatal("untracked", tt.file)
			}
		})
	}
}

func TestUnresolvedInputs_IF_096(t *testing.T) {
	for _, cmd := range []string{"sh $SCRIPT", "sh missing.sh", "go test -overlay nowhere", "go test -overlay=invalid", "go test -overlay=escape", "go test -overlay", "go test ./..."} {
		dir := t.TempDir()
		write(t, dir, "harness.json", `{"tools":{"go":{"test":"`+cmd+`"}}}`)
		write(t, dir, "invalid", "{")
		write(t, dir, "escape", `{"Replace":{"main.go":"../external"}}`)
		src := "package main"
		if cmd == "go test ./..." {
			src += "\n//go:embed assets\nvar a string"
			write(t, dir, "assets/.hidden", "x")
		}
		write(t, dir, "main.go", src)
		s, err := Load(dir, LoadOptions{WithSources: true})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.IntegrationInputs("go"); err == nil || !strings.Contains(err.Error(), "integrationInputs") {
			t.Fatal(cmd, err)
		}
	}
}

func TestEmbedSet_IF_096(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "main.go", "package main\n//go:embed assets\nvar x string\n")
	write(t, dir, "assets/icon", "1")
	s, e := Load(dir, LoadOptions{WithSources: true})
	if e != nil {
		t.Fatal(e)
	}
	a, e := s.IntegrationInputs("go")
	if e != nil {
		t.Fatal(e)
	}
	write(t, dir, "assets/.hidden", "2")
	if b, e := s.IntegrationInputs("go"); e != nil || a != b {
		t.Fatal(e, b)
	}
	write(t, dir, "assets/new", "3")
	if b, e := s.IntegrationInputs("go"); e != nil || a == b {
		t.Fatal(e, b)
	}
	if err := os.Remove(filepath.Join(dir, "assets/new")); err != nil {
		t.Fatal(err)
	}
	s.Config.TestReports = []string{"assets/*"}
	if _, e := s.IntegrationInputs("go"); e == nil {
		t.Fatal("input overlaps output")
	}
}

func TestFutureResourceScopeAndCaseAlias_IF_096(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "main.go", "package main\nimport _ \"embed\"\n//go:embed assets data/*.xml\nvar x string\n")
	write(t, dir, "assets/seed.txt", "1")
	write(t, dir, "data/seed.xml", "<testsuite/>")
	write(t, dir, "testdata/a/in.xml", "fixture")
	write(t, dir, "app.py", "print(1)")

	loadWithPy := func(pyCmd string, patterns ...string) *Snapshot {
		t.Helper()
		cfg, _ := json.Marshal(map[string]any{
			"languages":   []string{"go", "python"},
			"testReports": patterns,
			"tools": map[string]any{
				"go":     map[string]string{"test": "go test -json ./... > out/go.jsonl"},
				"python": map[string]string{"test": pyCmd},
			},
		})
		write(t, dir, "harness.json", string(cfg))
		s, err := Load(dir, LoadOptions{WithSources: true})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	// 新建尚不存在的输出落入 Go testdata 或 go:embed 范围必须在预检阶段拒绝。
	for _, tc := range []struct {
		name string
		out  string
		pat  string
	}{
		{"future_testdata", "testdata/future/new.xml", "testdata/**/*.xml"},
		{"future_embed_dir", "assets/sub/new.xml", "assets/**/*.xml"},
		{"future_embed_glob", "data/new.xml", "data/**/*.xml"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := loadWithPy("echo x > "+tc.out, "out/*.jsonl", tc.pat)
			if _, err := s.ReportOwners(nil); err == nil {
				t.Fatalf("应拒绝未来新建输出 %s 落入 Go 资源范围", tc.out)
			}
		})
	}

	// 显式验证大小写不敏感（ci=true）与大小写敏感（ci=false）两种语义。
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	// ci=true：大小写别名命中 Go testdata 或 go:embed 必须拒绝。
	for _, out := range []string{"TestData/a/in.xml", "TestData/new.xml", "Assets/sub/new.xml", "Data/NEW.XML"} {
		s := loadWithPy("echo x > "+out, "out/*.jsonl", "**/*.xml")
		if _, err := s.reportOwnersFold(root, nil, "", true); err == nil {
			t.Fatalf("ci=true 应拒绝大小写别名输出 %s", out)
		}
	}

	// ci=false（大小写敏感卷）：确认为不同对象的 TestData/out.xml 与 Assets/out.xml 应放行（仅在卷本身大小写敏感或未命中现有同名文件时），
	// 而精确大小写的未来输出 testdata/new.xml、assets/sub/new.xml、data/new.xml 仍须拒绝。
	for _, out := range []string{"TestData/fresh.xml", "Assets/fresh.xml", "Data/fresh.xml"} {
		s := loadWithPy("echo x > "+out, "out/*.jsonl", "**/*.xml")
		owners, err := s.reportOwnersFold(root, nil, "", false)
		if err != nil || owners[out] != "python" {
			t.Fatalf("ci=false 应放行独立路径 %s: owners=%v err=%v", out, owners, err)
		}
	}
	for _, out := range []string{"testdata/fresh.xml", "assets/sub/fresh.xml", "data/fresh.xml"} {
		s := loadWithPy("echo x > "+out, "out/*.jsonl", "**/*.xml")
		if _, err := s.reportOwnersFold(root, nil, "", false); err == nil {
			t.Fatalf("ci=false 仍须拒绝精确命中的未来资源输出 %s", out)
		}
	}
}
