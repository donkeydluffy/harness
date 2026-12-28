package toolrun

import (
	"encoding/json"
	"errors"
	"github.com/donkeydluffy/harness/internal/workspace"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkerReplacement_IF_097(t *testing.T) {
	s := runFixture(t, "echo foreign > "+runMarker("go")+" && "+goResult)
	if e := Integration(s, "go"); e == nil || !strings.Contains(e.Error(), "标记") {
		t.Fatal(e)
	}
	p := filepath.Join(s.Root, runMarker("go"))
	for i := 0; i < 2; i++ {
		if e := Integration(s, "go"); e == nil || !strings.Contains(e.Error(), "忙") {
			t.Fatal(e)
		}
		if b, e := os.ReadFile(p); e != nil || strings.TrimSpace(string(b)) != "foreign" {
			t.Fatal(e, string(b))
		}
	}
}

func TestReplacedCheckout_IF_097(t *testing.T) {
	d := t.TempDir()
	sub := filepath.Join(d, "project")
	var previous string
	for i := range 2 {
		if e := os.Mkdir(sub, 0700); e != nil {
			t.Fatal(e)
		}
		root, e := os.OpenRoot(sub)
		if e != nil {
			t.Fatal(e)
		}
		dir, env := checkoutID(root), "known"
		if dir == "" || env == "" {
			t.Fatal("missing identity")
		}
		root.Close()
		if i == 1 && canRecover(previous, "go", "old", dir, env, func(string, int) bool { return true }) {
			t.Fatal("replaced checkout inherited active tree")
		}
		previous = markerPrefix("go", "old", dir, env) + "12345:started"
		if i == 0 {
			if e := os.Rename(sub, filepath.Join(d, "old")); e != nil {
				t.Fatal(e)
			}
		}
	}
}

func TestInterruptedStart_IF_097(t *testing.T) {
	for _, stage := range []string{"partial", "association", "wait", "query", "replace"} {
		t.Run(stage, func(t *testing.T) {
			s := runFixture(t, goResult)
			root, e := os.OpenRoot(s.Root)
			if e != nil {
				t.Fatal(e)
			}
			defer root.Close()
			const id = "original"
			failure := errors.New(stage)
			var associated, waited, queried, cleaned bool
			err := withRunLock(root, "go", func() error {
				if e := publishRun(root, workspace.IntegrationRun{Language: "go", RunID: id}); e != nil {
					return e
				}
				if e := root.WriteFile(runDir+"/backup", []byte(id), 0600); e != nil {
					return e
				}
				_, e := guardedStart(root, "go", id, nil, func(_ *exec.Cmd, _ string, started func(int) error) (int, bool, error) {
					switch stage {
					case "partial":
						return -1, false, failure
					case "replace":
						if e := root.WriteFile(runMarker("go"), []byte("next"), 0600); e != nil {
							t.Fatal(e)
						}
						if e := started(os.Getpid()); e != nil {
							return -1, false, e
						}
						return -1, false, failure
					}
					return runManagedTree(treeOps{
						associate: func() (int, func(), error) {
							associated = true
							if stage == "association" {
								return 0, nil, failure
							}
							return os.Getpid(), func() { cleaned = true }, nil
						},
						wait: func() (int, error) {
							waited = true
							if stage == "wait" {
								return -1, failure
							}
							return 0, nil
						},
						query: func() (bool, error) {
							queried = true
							if stage == "query" {
								return false, failure
							}
							return true, nil
						},
					}, started)
				})
				return e
			})
			if err == nil {
				t.Fatal("failed start accepted")
			}
			switch stage {
			case "association":
				if !associated || waited || queried || cleaned || !strings.Contains(err.Error(), "作业关联失败") {
					t.Fatalf("association branch mismatch: assoc=%v wait=%v query=%v clean=%v err=%v", associated, waited, queried, cleaned, err)
				}
			case "wait":
				if !associated || !waited || queried || !cleaned || !strings.Contains(err.Error(), "等待进程退出失败") {
					t.Fatalf("wait branch mismatch: assoc=%v wait=%v query=%v clean=%v err=%v", associated, waited, queried, cleaned, err)
				}
			case "query":
				if !associated || !waited || !queried || !cleaned || !strings.Contains(err.Error(), "查询进程树状态失败") {
					t.Fatalf("query branch mismatch: assoc=%v wait=%v query=%v clean=%v err=%v", associated, waited, queried, cleaned, err)
				}
			}
			b, e := root.ReadFile(workspace.IntegrationPath("go"))
			var rec workspace.IntegrationRun
			if e != nil || json.Unmarshal(b, &rec) != nil || rec.Complete || rec.RunID != id {
				t.Fatal(e, rec)
			}
			raw, e := root.ReadFile(runMarker("go"))
			if stage == "association" {
				if !os.IsNotExist(e) {
					t.Fatal(e)
				}
				if e := Integration(s, "go"); e != nil {
					t.Fatal(e)
				}
				b, e = root.ReadFile(workspace.IntegrationPath("go"))
				if e != nil || json.Unmarshal(b, &rec) != nil || !rec.Complete || rec.RunID == id {
					t.Fatal(e, rec)
				}
			} else {
				if e != nil || stage == "replace" && string(raw) != "next" {
					t.Fatal(e)
				}
				if stage == "wait" || stage == "query" {
					dir, env := origin(root)
					if canRecover(string(raw), "go", id, dir, env, func(string, int) bool { return false }) {
						t.Fatal("unknown tree released")
					}
				}
				if stage == "partial" || stage == "replace" {
					for range 2 {
						if e := Integration(s, "go"); e == nil || !strings.Contains(e.Error(), "忙") {
							t.Fatal(e)
						}
					}
				}
			}
			if b, e := root.ReadFile(runDir + "/backup"); e != nil || string(b) != id {
				t.Fatal(e)
			}
		})
	}
	t.Run("drain_poll_success", func(t *testing.T) {
		polls := 0
		code, safe, err := runManagedTree(treeOps{
			associate: func() (int, func(), error) { return os.Getpid(), nil, nil },
			wait:      func() (int, error) { return 7, nil },
			query: func() (bool, error) {
				return polls >= 2, nil
			},
			poll: func() { polls++ },
		}, func(pid int) error {
			if pid <= 0 {
				t.Fatal(pid)
			}
			return nil
		})
		if code != 7 || !safe || err != nil || polls != 2 {
			t.Fatalf("unexpected drain result: code=%d safe=%v err=%v polls=%d", code, safe, err, polls)
		}
	})
}
