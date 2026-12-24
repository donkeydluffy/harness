package app_test

import (
	"os"
	"strings"
	"testing"
)

func localRustRun(t *testing.T, body string) result {
	t.Helper()
	dir := writeTree(t, map[string]string{"harness.json": rustCfg, "src/lib.rs": "pub fn a() {}"})
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CARGO_HOME", home)
	denied := `echo "$0" >> calls; exit 9`
	t.Setenv("PATH", rustStubs(t, map[string]string{"cargo": `echo "$*" >> calls
` + body, "rustup": denied, "tar": denied, "curl": denied, "wget": denied}))
	r := runHarness(t, dir, "check", "integration", "--lang", "rust")
	if files, e := os.ReadDir(home); e != nil || len(files) != 0 {
		t.Fatal(files, e)
	}
	if got := readFile(t, dir, "calls"); got != "nextest run --profile ci\n" {
		t.Fatalf("unexpected calls %s", got)
	}
	return r
}

func TestLocalRust_AC_100_4_N1(t *testing.T) {
	r := localRustRun(t, strings.ReplaceAll(emitXML, "python.xml", "rust.xml"))
	if r.Code != 0 {
		t.Fatal(r)
	}
}

func TestMissingNextest_AC_100_4_E1(t *testing.T) {
	r := localRustRun(t, "exit 101")
	out := r.Stderr + r.Stdout
	if r.Code == 0 || !strings.Contains(out, "cargo install --locked cargo-nextest") || !strings.Contains(out, "harness check integration --lang rust") {
		t.Fatal(r)
	}
}
