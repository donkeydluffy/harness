package toolrun

import (
	"github.com/donkeydluffy/harness/internal/workspace"
	"os"
	"strings"
	"testing"
)

func TestUnknownOrigin_IF_097(t *testing.T) {
	s := runFixture(t, goResult)
	root, e := os.OpenRoot(s.Root)
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	if e := root.MkdirAll(runDir, 0700); e != nil {
		t.Fatal(e)
	}
	if e := publishRun(root, workspace.IntegrationRun{Language: "go", RunID: "old"}); e != nil {
		t.Fatal(e)
	}
	old := "old:pid=999999"
	if e := root.WriteFile(runMarker("go"), []byte(old), 0600); e != nil {
		t.Fatal(e)
	}
	if e := Integration(s, "go"); e == nil || !strings.Contains(e.Error(), "忙") {
		t.Fatal(e)
	}
	if b, e := root.ReadFile(runMarker("go")); e != nil || string(b) != old {
		t.Fatal(e)
	}
}

func TestDomain_IF_097(t *testing.T) {
	const env = "private-host:namespace"
	mark := markerPrefix("go", "id", "checkout", env) + "4321:started"
	if strings.Contains(mark, "private-host") || strings.Contains(mark, "checkout") {
		t.Fatal(mark)
	}
	for _, v := range []string{"", env + "2", "other:namespace", env} {
		for _, dir := range []string{"checkout", "elsewhere"} {
			queried := false
			ok := canRecover(mark, "go", "id", dir, v, func(id string, p int) bool { queried = true; return id == "id" && p == 4321 })
			if want := dir == "checkout" && v == env; ok != want || queried != want {
				t.Fatal(dir, v, queried)
			}
		}
	}
	for _, s := range []string{mark[:len(mark)-1], strings.Replace(mark, "go", "python", 1), strings.Replace(mark, "id", "other", 1)} {
		if canRecover(s, "go", "id", "checkout", env, func(string, int) bool { t.Fatal("queried before identity check"); return true }) {
			t.Fatal(s)
		}
	}
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	if checkout, hostEnv := origin(root); checkout == "" || hostEnv == "" {
		t.Fatalf("当前平台无法获取非空执行环境身份：checkout=%q env=%q", checkout, hostEnv)
	}
}
