package lock

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReadApprovalView_IF_099(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, approvalDir)
	main, text := filepath.Join(root, File), filepath.Join(root, TextStoreFile)
	check := func(with, missing bool, body string) {
		t.Helper()
		v, e := ReadApprovalView(root, with)
		if e != nil || v.TextsMissing != missing || v.Current.Units["A"].Text != body {
			t.Fatalf("view: %+v %v", v, e)
		}
	}
	check(true, false, "")
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatalf("created %v: %v", entries, err)
	}
	l := New()
	l.Version = UnitVersion
	l.Units["A"] = UnitApproval{By: "first", Text: "inline"}
	if e := l.Write(main); e != nil {
		t.Fatal(e)
	}
	check(true, false, "inline")
	if e := l.WriteV3(main, text, nil); e != nil {
		t.Fatal(e)
	}
	check(true, false, "inline")
	check(false, false, "")
	if e := os.Remove(text); e != nil {
		t.Fatal(e)
	}
	check(true, true, "")
	if e := os.WriteFile(text, []byte("bad"), 0600); e != nil {
		t.Fatal(e)
	}
	check(true, true, "")
	check(false, false, "")
	if Exists(dir) {
		t.Fatal("query created transaction directory")
	}
	if e := withApprovalLock(root, "held", func(string) error {
		if _, e := ReadApprovalView(root, true); !errors.Is(e, ErrApprovalBusy) {
			t.Errorf("writer: %v", e)
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	check(true, true, "")
	for _, name := range []string{"pending", "committed"} {
		p := filepath.Join(dir, name)
		if e := os.WriteFile(p, []byte("evidence"), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e := ReadApprovalView(root, true); !errors.Is(e, ErrApprovalBusy) {
			t.Errorf("journal: %v", e)
		}
		if b, e := os.ReadFile(p); e != nil || string(b) != "evidence" {
			t.Fatalf("journal changed: %s %v", b, e)
		}
		if e := os.Remove(p); e != nil {
			t.Fatal(e)
		}
	}
	if e := os.WriteFile(main, []byte("bad"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := ReadApprovalView(root, false); e == nil || errors.Is(e, ErrApprovalBusy) {
		t.Fatal(e)
	}
}

func TestChangedView_IF_099(t *testing.T) {
	for _, which := range []string{File, TextStoreFile, "writer.lock", "pending"} {
		t.Run(which, func(t *testing.T) {
			root := t.TempDir()
			main, text := filepath.Join(root, File), filepath.Join(root, TextStoreFile)
			if e := New().WriteV3(main, text, nil); e != nil {
				t.Fatal(e)
			}
			changed := false
			v, err := readView(root, true, func(p string) ([]byte, error) {
				b, e := oldBytes(p)
				if p == text && !changed {
					changed = true
					dir := filepath.Join(root, approvalDir)
					if e := os.MkdirAll(dir, 0700); e != nil {
						t.Fatal(e)
					}
					base := dir
					if which == File || which == TextStoreFile {
						base = root
					}
					if e := os.WriteFile(filepath.Join(base, which), []byte("new"), 0600); e != nil {
						t.Fatal(e)
					}
				}
				return b, e
			})
			if !changed || !errors.Is(err, ErrApprovalBusy) || v.Current != nil || v.TextsMissing {
				t.Fatalf("%+v %v", v, err)
			}
		})
	}
}
