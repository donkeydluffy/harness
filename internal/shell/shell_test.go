package shell

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestCommand_IF_061(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "hello.txt")
	if err := os.WriteFile(marker, []byte("ok"), 0644); err != nil {
		t.Fatal(err)
	}
	c := Command(context.Background(), dir, "pwd -P && cat hello.txt")
	if c.Dir != dir {
		t.Fatalf("Dir = %q, want %q", c.Dir, dir)
	}
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("Command failed: %v\n%s", err, out)
	}
	got := string(out)
	// Resolve symlinks on macOS (/var -> /private/var)
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		realDir = dir
	}
	if !strings.Contains(got, realDir) || !strings.Contains(got, "ok") {
		t.Fatalf("unexpected output: %q (want dir %q and ok)", got, realDir)
	}
}

func TestPickShell(t *testing.T) {
	found := func(string) (string, error) { return "/usr/bin/sh", nil }
	missing := func(string) (string, error) { return "", exec.ErrNotFound }

	cases := []struct {
		name     string
		goos     string
		look     func(string) (string, error)
		wantName string
		wantFlag string
	}{
		{"darwin", "darwin", missing, "sh", "-c"},
		{"linux", "linux", missing, "sh", "-c"},
		{"windows_with_sh", "windows", found, "sh", "-c"},
		{"windows_without_sh", "windows", missing, "cmd", "/C"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			name, flag := pickShell(tc.goos, tc.look)
			if name != tc.wantName || flag != tc.wantFlag {
				t.Fatalf("pickShell(%q) = (%q, %q), want (%q, %q)", tc.goos, name, flag, tc.wantName, tc.wantFlag)
			}
		})
	}
}

func TestLookupCached(t *testing.T) {
	var once sync.Once
	var ok bool
	calls := 0
	look := func(string) (string, error) {
		calls++
		return "/bin/sh", nil
	}
	if _, err := lookupCached(&once, &ok, look, "sh"); err != nil {
		t.Fatalf("first call err = %v", err)
	}
	if _, err := lookupCached(&once, &ok, look, "sh"); err != nil {
		t.Fatalf("second call err = %v", err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}

	var once2 sync.Once
	var ok2 bool
	calls2 := 0
	miss := func(string) (string, error) {
		calls2++
		return "", exec.ErrNotFound
	}
	if _, err := lookupCached(&once2, &ok2, miss, "sh"); err == nil {
		t.Fatalf("expected error on missing sh")
	}
	if _, err := lookupCached(&once2, &ok2, miss, "sh"); err == nil {
		t.Fatalf("expected cached error on second call")
	}
	if calls2 != 1 {
		t.Fatalf("calls2 = %d, want 1", calls2)
	}
}
