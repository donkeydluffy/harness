package lock

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestApprovalRecovery_IF_098(t *testing.T) {
	for _, mode := range []string{"failure", "interrupted", "foreign", "corrupt", "completed", "first", "markfail", "preparefail", "external"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			child := os.Getenv("HARNESS_TX_CHILD")
			if child != "" {
				if !strings.HasPrefix(filepath.Base(filepath.Dir(child)), "TestApprovalRecovery_IF_098") {
					t.Fatal("invalid fixture")
				}
				root = child
			}
			dir := filepath.Join(root, approvalDir)
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			l := New()
			if child != "" {
				base, e := Read(filepath.Join(root, File))
				if e != nil {
					t.Fatal(e)
				}
				if base.Version == UnitVersion {
					l = base
				}
			}
			l.Units["A"] = UnitApproval{By: "old", Text: "before"}
			main, text := filepath.Join(root, File), filepath.Join(root, TextStoreFile)
			if mode != "first" {
				if err := l.WriteV3(main, text, nil); err != nil {
					t.Fatal(err)
				}
			}
			oldMain, _ := os.ReadFile(main)
			oldText, _ := os.ReadFile(text)
			l.Units["A"] = UnitApproval{By: "new", Text: "after"}
			stop := errors.New("interrupted")
			var err error
			crashed := false
			if mode == "interrupted" && child == "" {
				cmd := exec.Command(os.Args[0], "-test.run=^TestApprovalRecovery_IF_098$/^interrupted$")
				cmd.Env = append(os.Environ(), "HARNESS_TX_CHILD="+root)
				if err := cmd.Run(); err == nil || cmd.ProcessState.ExitCode() != 19 {
					t.Fatal(err)
				}
				crashed = true
			} else {
				func() {
					defer func() {
						if v := recover(); v == stop {
							crashed = true
						} else if v != nil {
							panic(v)
						}
					}()
					pair, e := readApprovalPair(root)
					if e != nil {
						t.Fatal(e)
					}
					err = publishApproval(root, dir, "B9", l, pair, 0, nil, func(from, to string) error {
						if mode == "markfail" && filepath.Base(to) == "committed" || mode == "preparefail" && filepath.Base(to) == "pending" {
							return stop
						}
						if mode == "external" && filepath.Base(to) == "pending" {
							if err := os.WriteFile(main, []byte("foreign"), 0600); err != nil {
								t.Fatal(err)
							}
						}
						if to == main && mode != "markfail" {
							if mode == "failure" || mode == "first" {
								return errors.New("replace")
							}
							if child != "" {
								os.Exit(19)
							}
							if mode != "completed" {
								panic(stop)
							}
						}
						if err := os.Rename(from, to); err != nil {
							return err
						}
						if filepath.Base(to) == "committed" {
							panic(stop)
						}
						return nil
					})
				}()
			}
			if mode == "external" {
				if b, _ := os.ReadFile(main); string(b) != "foreign" || err == nil || !strings.Contains(err.Error(), "恢复失败") {
					t.Fatal(err)
				}
				return
			}
			if crashed {
				journal := filepath.Join(dir, "pending")
				switch mode {
				case "foreign", "corrupt":
					p := main
					if mode == "corrupt" {
						p = journal
					}
					b, _ := os.ReadFile(p)
					from, to := "old", "other"
					if mode == "corrupt" {
						from, to = "Before", "Bad"
					}
					if err := os.WriteFile(p, []byte(strings.Replace(string(b), from, to, 1)), 0600); err != nil {
						t.Fatal(err)
					}
					if err := UpdateApproval(root, "B10", nil); err == nil || !strings.Contains(err.Error(), "B9") {
						t.Fatal("lost conflict")
					}
					if _, err := Read(main); !errors.Is(err, ErrApprovalBusy) || !Exists(journal) {
						t.Fatal(err)
					}
					return
				case "completed":
					if _, err := ReadTexts(text); !errors.Is(err, ErrApprovalBusy) {
						t.Fatal(err)
					}
					if err := UpdateApproval(root, "B10", func(*Lock) (bool, error) { return false, nil }); err != nil {
						t.Fatal(err)
					}
					texts, err := ReadTexts(text)
					if err != nil || texts["A"] != "after" {
						t.Fatal(texts, err)
					}
					current, err := Read(main)
					if err != nil || current.Units["A"].By != "new" {
						t.Fatal(current, err)
					}
					return
				}
				if _, err := Read(main); !errors.Is(err, ErrApprovalBusy) || !Exists(journal) {
					t.Fatal(err)
				}
				for range 2 {
					if err := UpdateApproval(root, "B10", func(*Lock) (bool, error) { return false, nil }); err != nil {
						t.Fatal(err)
					}
				}
			} else if err == nil || !strings.Contains(err.Error(), "B9") || !strings.Contains(err.Error(), "恢复") {
				t.Fatal(err)
			}
			for p, want := range map[string][]byte{main: oldMain, text: oldText} {
				b, e := os.ReadFile(p)
				if string(b) != string(want) || (mode == "first" && !os.IsNotExist(e)) {
					t.Fatal(p, e)
				}
			}
		})
	}
}

func TestApprovalErrors_IF_098(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, approvalDir)
	if err := replaceFile(dir, root, os.Rename); err == nil {
		t.Fatal("missing source")
	}
	if err := os.MkdirAll(filepath.Join(dir, "writer.lock"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := UpdateApproval(root, "B", nil); err == nil {
		t.Fatal("invalid writer lock")
	}
	if err := publishApproval(root, dir, "B", nil, make(approvalPair, 2), 0, nil, os.Rename); err == nil {
		t.Fatal("nil lock")
	}
	for _, name := range []string{"pending.tmp", "pending"} {
		path := filepath.Join(dir, name)
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
		if err := publishApproval(root, dir, "B", New(), make(approvalPair, 2), 0, nil, os.Rename); err == nil {
			t.Fatal(name)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "pending"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := recoverApproval(root, dir); err == nil {
		t.Fatal("malformed")
	}
	root = t.TempDir()
	if err := New().WriteV3(filepath.Join(root, File), filepath.Join(root, TextStoreFile), nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, TextStoreFile), []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := UpdateApproval(root, "B", nil); err == nil {
		t.Fatal("corrupt text")
	}
}

func TestApprovalCallbackConflict_IF_098(t *testing.T) {
	for _, path := range approvalPaths {
		for _, first := range []bool{false, true} {
			root := t.TempDir()
			if !first {
				l := New()
				l.Units["A"] = UnitApproval{By: "old", Text: "old"}
				if err := l.WriteV3(filepath.Join(root, File), filepath.Join(root, TextStoreFile), nil); err != nil {
					t.Fatal(err)
				}
			}
			want := map[string]string{}
			err := UpdateApproval(root, "conflict", func(l *Lock) (bool, error) {
				if err := os.WriteFile(filepath.Join(root, path), []byte("foreign"), 0600); err != nil {
					t.Fatal(err)
				}
				for _, p := range approvalPaths {
					raw, e := oldBytes(filepath.Join(root, p))
					if e != nil {
						t.Fatal(e)
					}
					want[p] = fingerprint(raw)
				}
				l.Units["A"] = UnitApproval{By: "new", Text: "new"}
				return true, nil
			})
			if err == nil || !strings.Contains(err.Error(), "conflict") || !strings.Contains(err.Error(), path) {
				t.Errorf("%s first=%t: %v", path, first, err)
			}
			for p, hash := range want {
				raw, e := oldBytes(filepath.Join(root, p))
				if e != nil || fingerprint(raw) != hash {
					t.Errorf("%s changed after conflict: %v", p, e)
				}
			}
			if Exists(filepath.Join(root, approvalDir, "pending")) {
				t.Fatal("unexpected journal before publication")
			}
		}
	}
}

func TestArchiveRecovery_IF_098(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, approvalDir)
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	paths := transactionPaths(2)
	before := make(approvalPair, len(paths))
	files := map[string][]byte{}
	for i, path := range paths[2:] {
		files[path] = []byte("after")
		if i%2 == 0 {
			if e := os.MkdirAll(filepath.Join(root, "docs"), 0755); e != nil {
				t.Fatal(e)
			}
			before[i+2] = []byte("before")
			if e := os.WriteFile(filepath.Join(root, path), before[i+2], 0644); e != nil {
				t.Fatal(e)
			}
		}
	}
	l := New()
	l.Version = SlimVersion
	err := publishApproval(root, dir, "archive", l, before, 2, files, func(a, b string) error {
		if b == filepath.Join(root, paths[5]) {
			return errors.New("last replacement failed")
		}
		return os.Rename(a, b)
	})
	if err == nil || !strings.Contains(err.Error(), "恢复完成") {
		t.Fatal(err)
	}
	if e := recoverApproval(root, dir); e != nil {
		t.Fatal(e)
	}
	for i, path := range paths {
		b, e := oldBytes(filepath.Join(root, path))
		if e != nil || !sameVersion(before[i], b) {
			t.Errorf("%s was not restored: %v", path, e)
		}
	}
}

func TestUpgradePairRestore_IF_098(t *testing.T) {
	root, backup := t.TempDir(), t.TempDir()
	files := filepath.Join(backup, "files")
	if err := os.Mkdir(files, 0700); err != nil {
		t.Fatal(err)
	}
	old := New()
	old.Version = UnitVersion
	old.Units["A"] = UnitApproval{By: "original", Text: "old"}
	if err := old.Write(filepath.Join(root, File)); err != nil {
		t.Fatal(err)
	}
	before, err := readApprovalPair(root)
	if err != nil {
		t.Fatal(err)
	}
	migrate := func() error {
		return UpdateApproval(root, "migration", func(l *Lock) (bool, error) {
			l.Version = SlimVersion
			return true, RecordUpgrade(root, backup, l)
		})
	}
	if err := migrate(); err == nil || !strings.Contains(err.Error(), "冲突") {
		t.Fatalf("missing backup: %v", err)
	}
	save := func(data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(files, File), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	save(before[1])
	if err := migrate(); err != nil {
		t.Fatal(err)
	}
	after, err := readApprovalPair(root)
	if err != nil || after[0] == nil || fingerprint(after[1]) == fingerprint(before[1]) {
		t.Fatalf("migration: %v", err)
	}
	save([]byte("changed"))
	if err := RestoreUpgrade(root, backup); err == nil || !strings.Contains(err.Error(), "冲突") {
		t.Fatalf("changed backup: %v", err)
	}
	if cur, err := readApprovalPair(root); err != nil || pairVersion(cur) != pairVersion(after) {
		t.Fatalf("lost migration: %v", err)
	}
	save(before[1])
	for i := 0; i < 2; i++ {
		if err := RestoreUpgrade(root, backup); err != nil {
			t.Fatal(err)
		}
		if cur, err := readApprovalPair(root); err != nil || pairVersion(cur) != pairVersion(before) {
			t.Fatalf("restore %d: %v", i, err)
		}
	}
}

func TestUpgradePairReadErrors_IF_098(t *testing.T) {
	for _, bad := range []string{"pending", "root", "backup", "archive"} {
		t.Run(bad, func(t *testing.T) {
			root, backup := t.TempDir(), t.TempDir()
			path := map[string]string{"pending": filepath.Join(root, approvalDir, "pending"), "root": filepath.Join(root, File), "backup": filepath.Join(backup, "files", File), "archive": filepath.Join(root, "docs", "progress.md")}[bad]
			if err := os.MkdirAll(path, 0700); err != nil {
				t.Fatal(err)
			}
			if bad == "archive" {
				if err := UpdateArchive(root, "archive", 1, func(*Lock, map[string][]byte) (bool, error) { t.Fatal("unreadable progress"); return false, nil }); err == nil {
					t.Fatal("expected read error")
				}
				return
			}
			if bad != "pending" && RecordUpgrade(root, backup, New()) == nil {
				t.Fatal("record ignored read error")
			}
			if RestoreUpgrade(root, backup) == nil {
				t.Fatal("restore ignored read error")
			}
		})
	}
	if err := RestoreUpgrade(filepath.Join(t.TempDir(), "absent"), t.TempDir()); err == nil {
		t.Fatal("missing workspace")
	}
}
