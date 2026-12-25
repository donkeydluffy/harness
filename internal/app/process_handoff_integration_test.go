package app_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const treeOutput = ".harness/reports/go.xml"

func currentTreeOutput(body string) bool {
	return body == "<testsuite><testcase name='new'/></testsuite>"
}
func TestHandoffSignals_IF_097(t *testing.T) {
	if currentTreeOutput("<testsuite><testcase name='old'/></testsuite>") {
		t.Fatal("stale")
	}
	for _, mode := range []string{"ok", "fail"} {
		d := winTree(t, mode, true)
		leaf := exec.Command(filepath.Join(d, "writer.exe"), "leaf")
		leaf.Dir = d
		if e := os.MkdirAll(filepath.Join(d, ".harness/reports"), 0700); e != nil {
			t.Fatal(e)
		}
		if e := leaf.Start(); e != nil {
			t.Fatal(e)
		}
		waitFile(t, d, "started")
		writeFile(t, d, "handoff", "")
		empty := exec.Command(filepath.Join(d, "writer.exe"), "empty")
		empty.Dir = d
		if e := empty.Start(); e != nil {
			t.Fatal(e)
		}
		waitFile(t, d, "attempt")
		writeFile(t, d, "release", "")
		if e := leaf.Wait(); e != nil {
			t.Fatal(e)
		}
		waitFile(t, d, "leaf-done")
		writeFile(t, d, "resume", "")
		if e := empty.Wait(); e != nil {
			t.Fatal(e)
		}
		old := readFile(t, d, treeOutput)
		if currentTreeOutput(old) || !strings.Contains(old, "old") {
			t.Fatal(old)
		}
		writeFile(t, d, "new-round", "")
		parent := exec.Command(filepath.Join(d, "writer.exe"), mode)
		parent.Dir = d
		e := parent.Run()
		if (e == nil) != (mode == "ok") {
			t.Fatal(mode, e)
		}
		waitFile(t, d, "new-done")
		if !currentTreeOutput(readFile(t, d, treeOutput)) {
			t.Fatal(mode)
		}
	}
}

// 新一轮空跑进入后才释放旧写入者。若互斥生效，CLI 应直接返回忙。
func attemptHandoff(t *testing.T, d string) {
	t.Helper()
	writeFile(t, d, "handoff", "")
	cmd := exec.Command(harnessBin, "check", "integration", "--lang", "go")
	var out bytes.Buffer
	cmd.Dir, cmd.Stdout, cmd.Stderr = d, &out, &out
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	defer writeFile(t, d, "resume", "")
	until := time.After(12 * time.Second)
	for {
		select {
		case e := <-done:
			if e == nil || !strings.Contains(out.String(), "忙") {
				t.Fatal(e, out.String())
			}
			writeFile(t, d, "release", "")
			return
		case <-until:
			t.Fatal("handoff timeout")
		case <-time.After(10 * time.Millisecond):
			if exists(d, "attempt") {
				writeFile(t, d, "release", "")
				// 原生作业被回收后叶进程也可能已经不存在。
				writeFile(t, d, "resume", "")
				select {
				case e := <-done:
					if e == nil || !strings.Contains(out.String(), "未生成新报告") {
						t.Fatal(e, out.String())
					}
				case <-until:
					t.Fatal("writer timeout")
				}
				return
			}
		}
	}
}
