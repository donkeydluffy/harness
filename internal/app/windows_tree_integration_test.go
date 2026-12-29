package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// 由独立程序生成真实的父、子、孙进程。测试进程只控制文件信号。
const treeWriter = `package main
import ("os";"os/exec";"strconv";"time")
func signal(name,value string){if e:=os.WriteFile(name,[]byte(value),0600);e!=nil{panic(e)}}
func exists(p string)bool{_,e:=os.Stat(p);return e==nil}
func wait(p string){for n:=0;n<3000;n++{if exists(p){return};time.Sleep(10*time.Millisecond)};os.Exit(8)}
func main(){
  mode:=os.Args[1]
  switch mode{
  case "empty":if exists("handoff"){signal("attempt","");wait("resume")};return
  case "python":signal(".harness/reports/python.xml","<testsuite><testcase name='python'/></testsuite>");return
  case "leaf":
    name,done:="old","leaf-done"
    if exists("new-round"){name,done="new","new-done"}
    signal("started",strconv.Itoa(os.Getpid()))
    wait("release")
    signal(".harness/reports/go.xml","<testsuite><testcase name='"+name+"'/></testsuite>")
    signal(done,name);return
  }
  child:="leaf"
  if mode!="middle"&&exists("deep"){child="middle"}
  exe,e:=os.Executable();if e!=nil{panic(e)}
  c:=exec.Command(exe,child)
  if e:=c.Start();e!=nil{panic(e)}
  if mode=="middle"{return}
  wait("started")
  signal("pid.tmp",strconv.Itoa(os.Getpid()))
  if e:=os.Rename("pid.tmp","parent");e!=nil{panic(e)}
  if exists("new-round"){wait("new-done");if mode=="fail"{os.Exit(7)};return}
  if mode=="hold"{wait("stop")}else if exists("barrier"){wait("depart")}
  if mode=="fail"{os.Exit(7)}
}`

func ensureWinHarnessBin(t *testing.T) {
	t.Helper()
	// TestMain 输出的是无扩展名的 PE 文件，供 Windows LookPath 解析同一构建。
	if runtime.GOOS == "windows" && filepath.Ext(harnessBin) == "" {
		if e := os.Link(harnessBin, harnessBin+".exe"); e != nil && !os.IsExist(e) {
			t.Fatal(e)
		}
	}
}

func winTree(t *testing.T, mode string, deep bool) string {
	t.Helper()
	ensureWinHarnessBin(t)
	d := t.TempDir()
	source := filepath.Join(t.TempDir(), "main.go")
	if e := os.WriteFile(source, []byte(treeWriter), 0600); e != nil {
		t.Fatal(e)
	}
	if b, e := exec.Command("go", "build", "-o", filepath.Join(d, "writer.exe"), source).CombinedOutput(); e != nil {
		t.Fatal(e, string(b))
	}
	prefix := ""
	if _, e := exec.LookPath("sh"); e == nil {
		prefix = "./"
	}
	writeFile(t, d, "harness.json", `{"languages":["go","python"],"tools":{"go":{"test":"`+prefix+`writer.exe `+mode+`"},"python":{"test":"`+prefix+`writer.exe python"}}}`)
	writeFile(t, d, "api.go", "package a\n")
	writeFile(t, d, "a.py", "pass\n")
	if deep {
		writeFile(t, d, "deep", "")
	}
	t.Cleanup(func() { writeFile(t, d, "release", ""); writeFile(t, d, "stop", "") })
	return d
}

func winRun(t *testing.T, d string) (*exec.Cmd, *bytes.Buffer) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	t.Cleanup(cancel)
	c := exec.CommandContext(ctx, harnessBin, "check", "integration", "--lang", "go")
	out := new(bytes.Buffer)
	c.Dir, c.Stdout, c.Stderr = d, out, out
	if e := c.Start(); e != nil {
		t.Fatal(e)
	}
	waitFile(t, d, "parent")
	return c, out
}

func winRecord(t *testing.T, d string, complete bool) string {
	t.Helper()
	var r workspace.IntegrationRun
	if e := json.Unmarshal([]byte(readFile(t, d, workspace.IntegrationPath("go"))), &r); e != nil || r.Complete != complete || r.RunID == "" {
		t.Fatal(e, r)
	}
	return r.RunID
}

func noBorrow(t *testing.T, d string) {
	t.Helper()
	r := runHarness(t, d, "check", "integration", "--lang", "go")
	if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "未生成新报告") {
		t.Fatal(r)
	}
	winRecord(t, d, false)
}

func TestWindowsLate_AC_104_1_N1_AC_104_1_E1_AC_104_1_B1(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("T-401 需要原生 Windows，未验收")
	}
	for _, mode := range []string{"ok", "fail"} {
		t.Run(mode, func(t *testing.T) {
			d := winTree(t, mode, mode == "fail")
			other := winTree(t, "ok", false)
			writeFile(t, d, "barrier", "")
			c, out := winRun(t, d)
			// 等待父进程真正退出，叶进程仍在等待 release。
			pid, e := strconv.Atoi(readFile(t, d, "parent"))
			if e != nil {
				t.Fatal(e)
			}
			p, e := os.FindProcess(pid)
			if e != nil {
				t.Fatal(e)
			}
			writeFile(t, d, "depart", "")
			if _, e := p.Wait(); e != nil {
				t.Fatal(e)
			}
			id := winRecord(t, d, false)
			editFile(t, d, "harness.json", "writer.exe "+mode, "writer.exe empty")
			r := runHarness(t, d, "check", "integration", "--lang", "go")
			if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "忙") {
				t.Fatal(r)
			}
			editFile(t, d, "harness.json", "writer.exe empty", "writer.exe "+mode)
			writeFile(t, other, "release", "")
			r23MustRun(t, other, "check", "integration", "--lang", "go")
			r23MustRun(t, d, "check", "integration", "--lang", "python")
			attemptHandoff(t, d, true)
			e = c.Wait()
			if (e == nil) != (mode == "ok") || mode == "fail" && !strings.Contains(out.String(), "退出码 7") {
				t.Fatal(e, out)
			}
			if winRecord(t, d, mode == "ok") != id {
				t.Fatal("changed id")
			}
			editFile(t, d, "harness.json", "writer.exe "+mode, "writer.exe empty")
			noBorrow(t, d)
			writeFile(t, d, "new-round", "")
			editFile(t, d, "harness.json", "writer.exe empty", "writer.exe ok")
			r23MustRun(t, d, "check", "integration", "--lang", "go")
			if !currentTreeOutput(readFile(t, d, treeOutput)) || winRecord(t, d, true) == id {
				t.Fatal("reused id")
			}
		})
	}
}

func TestWindowsInterrupted_AC_104_2_N1_AC_104_2_E1_AC_104_2_B1(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("T-401 需要原生 Windows，未验收")
	}
	for _, target := range []string{"harness", "parent"} {
		t.Run(target, func(t *testing.T) {
			d := winTree(t, "hold", true)
			writeFile(t, d, ".harness/reports/go.xml", "original")
			c, out := winRun(t, d)
			id := winRecord(t, d, false)
			p := c.Process
			if target == "parent" {
				pid, e := strconv.Atoi(readFile(t, d, "parent"))
				if e != nil {
					t.Fatal(e)
				}
				p, e = os.FindProcess(pid)
				if e != nil {
					t.Fatal(e)
				}
				defer p.Release()
			}
			if e := p.Kill(); e != nil {
				t.Fatal(e)
			}
			editFile(t, d, "harness.json", "writer.exe hold", "writer.exe empty")
			if target == "parent" {
				attemptHandoff(t, d, true)
				if winRecord(t, d, false) != id {
					t.Fatal("premature replacement")
				}
			}
			if e := c.Wait(); e == nil {
				t.Fatal("interruption passed", out)
			}
			if target == "harness" {
				attemptHandoff(t, d, false)
			}
			waitUntil := time.Now().Add(12 * time.Second)
			for {
				r := runHarness(t, d, "check", "integration", "--lang", "go")
				text := r.Stdout + r.Stderr
				if r.Code == 0 {
					t.Fatal("borrowed stale output")
				}
				if strings.Contains(text, "未生成新报告") {
					break
				}
				if !strings.Contains(text, "忙") || time.Now().After(waitUntil) {
					t.Fatal(r)
				}
				time.Sleep(30 * time.Millisecond)
			}
			noBorrow(t, d)
			backups, e := filepath.Glob(filepath.Join(d, ".harness/session/reports-*/.harness/reports/go.xml"))
			if e != nil {
				t.Fatal(e)
			}
			found := false
			for _, b := range backups {
				data, e := os.ReadFile(b)
				if e != nil {
					t.Fatal(e)
				}
				found = found || string(data) == "original"
			}
			if !found {
				t.Fatal("lost original")
			}
			writeFile(t, d, "release", "")
			writeFile(t, d, "new-round", "")
			editFile(t, d, "harness.json", "writer.exe empty", "writer.exe ok")
			r23MustRun(t, d, "check", "integration", "--lang", "go")
			if !currentTreeOutput(readFile(t, d, treeOutput)) || winRecord(t, d, true) == id {
				t.Fatal("reused interrupted run")
			}
		})
	}
}
