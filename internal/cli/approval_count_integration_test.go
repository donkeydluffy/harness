package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/metrics"
)

func targetFixture(t *testing.T) string {
	t.Helper()
	orig := makeTerminal
	t.Cleanup(func() { makeTerminal = orig })
	makeTerminal = func(io.Writer) app.Terminal { return &r20Term{interactive: true, choices: []string{"y"}} }
	dir := r20Fixture(t, "")
	r20ApproveAll(t, dir)
	putFile(t, dir, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"],"onApproveComplete":"cat >> receipt.json && echo >> receipt.json"}`)
	b, err := os.ReadFile(filepath.Join(dir, "docs/PRD.md"))
	if err != nil {
		t.Fatal(err)
	}
	putFile(t, dir, "docs/PRD.md", strings.Replace(string(b), "创建订单。", "提交订单。", 1))
	return dir
}

func lastCount(t *testing.T, dir string, n, left int) {
	t.Helper()
	ev, err := metrics.Read(dir, time.Time{})
	if err != nil || len(ev) == 0 {
		t.Fatal(err)
	}
	e := ev[len(ev)-1]
	if e.Trigger != "approve_complete" || e.Approved != n || e.Remaining != left {
		t.Fatalf("event: %+v", e)
	}
}

func TestCascadeCount_AC_101_1_N1(t *testing.T) {
	dir := targetFixture(t)
	out, diag, code := runIn(t, dir, "approve", "--cascade", "FR-001")
	if code != 0 || !strings.Contains(out, "已批准 4 个单位") {
		t.Fatal(code, out, diag)
	}
	lastCount(t, dir, 4, 0)
	raw, err := os.ReadFile(filepath.Join(dir, "receipt.json"))
	var sum app.ApproveSessionSummary
	if err != nil || json.Unmarshal(raw, &sum) != nil || sum.ApprovedUnits != 4 || sum.Remaining != 0 {
		t.Fatal(err, string(raw))
	}
}

func TestPartialCount_AC_101_1_B1(t *testing.T) {
	dir := targetFixture(t)
	out, diag, code := runIn(t, dir, "approve", "FR-001")
	if code != 0 || !strings.Contains(out, "剩余待批 3 个单位") {
		t.Fatal(code, out, diag)
	}
	lastCount(t, dir, 1, 3)
	if _, err := os.Stat(filepath.Join(dir, "receipt.json")); !os.IsNotExist(err) {
		t.Fatal("early hook", err)
	}
	if _, diag, code := runIn(t, dir, "approve", "ADR-001"); code != 0 {
		t.Fatal(diag)
	}
	lastCount(t, dir, 1, 2)
	putFile(t, dir, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"],"onApproveComplete":"exit 7"}`)
	if _, diag, code := runIn(t, dir, "approve", "--cascade", "MOD-01"); code != 0 || !strings.Contains(diag, "onApproveComplete") {
		t.Fatal(diag, code)
	}
	lastCount(t, dir, 2, 0)
	if rep, err := app.PreflightAll(dir, false); err != nil || rep.Summary.Total != 0 {
		t.Fatal(err, rep.Summary)
	}
}

type delayedTarget struct{ r20Term }

func (t *delayedTarget) Confirm(string) bool {
	fmt.Println("ready")
	b, err := bufio.NewReader(os.Stdin).ReadString('\n')
	return err == nil && b == "y\n"
}

func TestDuplicateCount_AC_101_1_E1(t *testing.T) {
	if os.Getenv("R261_DUP") == "1" {
		dir, err := os.Getwd()
		if err != nil || !strings.HasPrefix(filepath.Base(filepath.Dir(dir)), "TestDuplicateCount") {
			t.Fatal("fixture only")
		}
		makeTerminal = func(io.Writer) app.Terminal { return &delayedTarget{r20Term{interactive: true}} }
		out, diag, code := runIn(t, dir, "approve", "--cascade", "FR-001")
		if code != 0 || !strings.Contains(out, "已批准 0 个单位") {
			t.Fatal(code, out, diag)
		}
		return
	}
	dir := targetFixture(t)
	c := exec.Command(os.Args[0], "-test.run=^TestDuplicateCount_AC_101_1_E1$")
	c.Dir = dir
	c.Env = append(os.Environ(), "R261_DUP=1")
	in, err := c.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := c.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	c.Stderr = c.Stdout
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	r := bufio.NewReader(out)
	if b, err := r.ReadString('\n'); err != nil || b != "ready\n" {
		t.Fatal(err, b)
	}
	if _, diag, code := runIn(t, dir, "approve", "--cascade", "FR-001"); code != 0 {
		t.Fatal(diag)
	}
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	main, body, receipt := read("harness.lock"), read(".harness/approved-texts.json.gz"), read("receipt.json")
	fmt.Fprintln(in, "y")
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Wait(); err != nil {
		t.Fatal(err, string(b))
	}
	lastCount(t, dir, 0, 0)
	if !bytes.Equal(main, read("harness.lock")) || !bytes.Equal(body, read(".harness/approved-texts.json.gz")) || !bytes.Equal(receipt, read("receipt.json")) {
		t.Fatal("duplicate approval or hook")
	}
}
