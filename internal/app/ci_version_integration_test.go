package app_test

import (
	"os"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lock"
)

func TestTarget_AC_102_2_E1(t *testing.T) {
	for _, pin := range []string{"0.25.2", "99.99.99"} {
		dir := t.TempDir()
		reject := func(args ...string) {
			t.Helper()
			r := runHarness(t, dir, append(args, "--ci-version", pin)...)
			if r.Code != 1 || !strings.Contains(r.Stderr, "check integration") || !strings.Contains(r.Stderr, pin) || !strings.Contains(r.Stderr, "--ci-version") {
				t.Fatal(r)
			}
		}
		reject("init", "--lang", "go")
		if got := listFiles(t, dir); len(got) != 0 {
			t.Fatal(got)
		}
		dir = r23InitCommittedRepo(t, "0.2.900")
		before := readFile(t, dir, r23CI)
		reject("upgrade", "--dry-run")
		reject("upgrade")
		if readFile(t, dir, r23CI) != before || r24GitOut(t, dir, "status", "--porcelain") != "" {
			t.Fatal("partial upgrade")
		}
	}
}

func TestTarget_AC_102_2_N1(t *testing.T) {
	dir, _ := materializeUpgradeFixture(t, harnessBin, upgradeFixtureSpec{Name: "old-target", Agents: []string{"claudecode"}, CIVersion: "0.22.0", LockVersion: 3, OmitManifest: true})
	ci := readFile(t, dir, r23CI)
	writeFile(t, dir, r23CI, strings.ReplaceAll(ci, "0.22.0", "0.25.2"))
	wantViolation(t, checkJSON(t, dir, "cfg.02"), "cfg.02", "0.25.2")
	original := readFile(t, dir, lock.File)
	writeFile(t, dir, "local.txt", "user")
	r23MustRun(t, dir, "upgrade", "--allow-dirty", "--ci-version", "0.2.900")
	if readFile(t, dir, lock.File) != original || readFile(t, dir, "local.txt") != "user" {
		t.Fatal("lost user data")
	}
	ci = readFile(t, dir, r23CI)
	if !strings.Contains(ci, "harness_0.2.900_") || !strings.Contains(ci, "sha256sum -c") {
		t.Fatal(ci)
	}
	_, tail, ok := strings.Cut(ci, "run: harness check integration")
	if !ok {
		t.Fatal(ci)
	}
	cmd, _, _ := strings.Cut("check integration"+tail, "\n")
	r23MustRun(t, dir, strings.Fields(cmd)...)
	wantPass(t, checkJSON(t, dir, "cfg.02", "test.02"))
}

func TestTarget_AC_102_2_B1(t *testing.T) {
	dir := t.TempDir()
	initOK(t, dir, "--mode", "product", "--ci-version", "0.25.2")
	if strings.Contains(readFile(t, dir, r23CI), "check integration") {
		t.Fatal("product integration")
	}
	dir = t.TempDir()
	writeFile(t, dir, "go.mod", "module github.com/donkeydluffy/harness\n")
	initOK(t, dir, "--lang", "go", "--ci-version", "0.25.2")
	if !strings.Contains(readFile(t, dir, r23CI), "go install ./cmd/harness") {
		t.Fatal("self")
	}
	dir = r23InitCommittedRepo(t, "0.2.900")
	t.Setenv("PATH", rustStubs(t, map[string]string{"curl": "touch download; exit 1", "wget": "touch download; exit 1"})+":"+os.Getenv("PATH"))
	r23MustRun(t, dir, "upgrade", "--dry-run", "--ci-version", "0.2.900")
	if exists(dir, "download") {
		t.Fatal("network")
	}
}

func TestMissingPin_AC_102_2_E1(t *testing.T) {
	dir := r23InitCommittedRepo(t, "0.2.900")
	writeFile(t, dir, r23CI, "name: no-pin\n")
	editFile(t, dir, ".claude/settings.json", "harness gate claudecode Stop", "true")
	got := checkJSON(t, dir, "cfg.02")
	wantViolation(t, got, "cfg.02", r23CI)
	wantViolation(t, got, "cfg.02", ".claude/settings.json")
}
