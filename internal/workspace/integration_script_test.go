package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func scriptProject(t *testing.T, cmd string, patterns ...string) (string, func() (IntegrationInputs, error)) {
	t.Helper()
	dir := t.TempDir()
	cfg := map[string]any{"tools": map[string]any{"go": map[string]string{"cwd": "sub", "test": cmd}}}
	if patterns != nil {
		cfg["integrationInputs"] = map[string][]string{"go": patterns}
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, "harness.json", string(b))
	write(t, dir, "sub/a.go", "package a")
	return dir, func() (IntegrationInputs, error) {
		s, err := Load(dir, LoadOptions{WithSources: true})
		if err != nil {
			t.Fatal(err)
		}
		return s.IntegrationInputs("go")
	}
}

func TestWrappedScripts_IF_096(t *testing.T) {
	for _, cmd := range []string{"sh run.sh", "env A=1 sh run.sh", "env -- bash -ec 'sh run.sh'", `sh -c 'env bash -c "sh run.sh"'`, `env bash -c 'sh "test dir/run.sh"'`, `sh -c 'sh first.sh; sh run.sh && sh ./run.sh'`} {
		t.Run(cmd, func(t *testing.T) {
			d, inputs := scriptProject(t, cmd)
			write(t, d, "sub/first.sh", "exit 0")
			p := "run.sh"
			if cmd == `env bash -c 'sh "test dir/run.sh"'` {
				p = "test dir/run.sh"
			}
			write(t, d, "sub/"+p, "exit 0")
			a, e := inputs()
			if e != nil {
				t.Fatal(e)
			}
			write(t, d, p, "exit 7")
			if b, e := inputs(); e != nil || b != a {
				t.Fatal("wrong cwd", e)
			}
			write(t, d, "sub/"+p, "exit 7")
			if b, e := inputs(); e != nil || b == a {
				t.Fatal("missed nested script", e)
			}
		})
	}
}

func TestWrappedScriptsFailClosed_IF_096(t *testing.T) {
	for _, cmd := range []string{`sh -c 'sh missing.sh'`, `env sh ../../escape`, `sh -c 'sh "$(touch marker)"'`, `sh -c 'sh "broken'`, `sh -c 'cd other && sh run.sh'`} {
		d, inputs := scriptProject(t, cmd)
		write(t, d, "sub/run.sh", "exit 0")
		if _, e := inputs(); e == nil {
			t.Error(cmd)
		}
		if _, e := os.Stat(filepath.Join(d, "sub/marker")); !os.IsNotExist(e) {
			t.Fatal("executed substitution")
		}
	}
}
