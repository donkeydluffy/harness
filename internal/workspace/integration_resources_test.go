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
