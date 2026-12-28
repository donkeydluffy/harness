package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/gate"
	"github.com/donkeydluffy/harness/internal/metrics"
	"github.com/donkeydluffy/harness/internal/preview"
)

type r20Term struct {
	interactive bool
	choices     []string
	mu          sync.Mutex
	prompts     int
	pinCh       chan string
}

func (f *r20Term) IsInteractive() bool { return f.interactive }
func (f *r20Term) Confirm(string) bool { return f.Choose("") == "y" }
func (f *r20Term) Identity() string    { return "human <h@example.com>" }
func (f *r20Term) Choose(string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.prompts++; len(f.choices) == 0 {
		return "q"
	}
	c := f.choices[0]
	f.choices = f.choices[1:]
	return c
}
func (f *r20Term) Notify(msg string) {
	if f.pinCh != nil {
		if m := regexp.MustCompile(`PIN 码：(\d{4})`).FindStringSubmatch(msg); len(m) == 2 {
			f.pinCh <- m[1]
		}
	}
}

func r20Fixture(t *testing.T, extraCfg string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, body := range map[string]string{
		"harness.json": `{"languages":["go"],"sourcePaths":["internal/**"]` + extraCfg + `}`,
		"docs/PRD.md": "# PRD\n\n- Status: Draft\n- Current-Release: 1\n\n## 2. 统一语言\n\n| ID | 术语 | 代码名 | 定义 | 禁用别名 |\n|---|---|---|---|---|\n| TERM-001 | 订单 | Order | 交易记录 | |\n\n## 3. 功能需求\n\n" +
			"### FR-001 下单\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 创建订单。\n  - AC-001-1/N1: 正常创建\n  - AC-001-1/E1: 参数非法\n\n" +
			"### FR-002 独立审计\n- Status: Active\n- Release: 1\n- Priority: P1\n\n- AC-002-1: 输出审计日志。\n  - AC-002-1/N1: 正常输出\n  - AC-002-1/E1: 写入失败\n\n## 4. 非功能需求\n\n不预留扩展。\n\n" +
			"### NFR-001 稳定性\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n\n- AC-N001-1: 持续稳定。\n  - AC-N001-1/N1: 正常\n  - AC-N001-1/E1: 异常\n",
		"docs/adr/ADR-001-order.md":     "# ADR-001 订单设计\n- Status: Accepted\n- Relates: FR-001\n\n## 背景\nb\n## 决策\nd\n## 后果\nc\n",
		"docs/architecture/overview.md": "# 架构总览\n\n- Status: Draft\n\n### MOD-01 order\n- Status: Active\n- Paths: internal/order/**\n- Public: internal/order/order.go\n- Depends:\n- Interfaces:\n- Covers: FR-001, NFR-001\n- Core: true\n- Coverage: 80\n\n### MOD-02 audit\n- Status: Active\n- Paths: internal/audit/**\n- Public: internal/audit/audit.go\n- Depends:\n- Interfaces:\n- Covers: FR-002\n- Core: false\n- Coverage: 80\n",
		"docs/tasks.md":                 "# 任务列表\n\n- Status: Draft\n\n### T-001 实现订单\n- Status: Todo\n- Covers: FR-001, NFR-001\n- Design: MOD-01\n- Scope: internal/order/**\n- Depends:\n\n### T-002 实现审计\n- Status: Todo\n- Covers: FR-002\n- Design: MOD-02\n- Scope: internal/audit/**\n- Depends:\n",
	} {
		putFile(t, dir, rel, body)
	}
	return dir
}

func r20HTTP(t *testing.T, method, url, token string, body any) (int, []byte) {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, url, r)
	req.Header.Set("X-Harness-Token", token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func r20ApproveAll(t *testing.T, dir string) {
	t.Helper()
	orig := makeTerminal
	defer func() { makeTerminal = orig }()
	makeTerminal = func(io.Writer) app.Terminal {
		return &r20Term{interactive: true, choices: []string{"y", "y", "y", "y", "y", "y", "y", "y"}}
	}
	if out, errs, code := runIn(t, dir, "approve", "--no-view"); code != ExitOK {
		t.Fatalf("approve all failed: %d err=%s out=%s", code, errs, out)
	}
}

func TestRelease20_AC_082_1_N1_AC_082_1_N2_AC_082_1_B1_AC_082_1_E1(t *testing.T) {
	dir := r20Fixture(t, "")
	out, errs, code := runIn(t, dir, "preflight")
	if code != ExitOK || errs != "" || !strings.Contains(out, "全局拓扑预检") || !strings.Contains(out, "校验码：") {
		t.Fatalf("N1 preflight: code=%d err=%s out=%s", code, errs, out)
	}
	if strings.Index(out, "FR-001") > strings.Index(out, "MOD-01") || strings.Index(out, "MOD-01") > strings.Index(out, "T-001") {
		t.Fatalf("N1 拓扑顺序错误：\n%s", out)
	}
	jsBU, _, codeBU := runIn(t, dir, "preflight", "--by-unit", "--json")
	var repBU app.GuidedPreflightReport
	if codeBU != ExitOK || json.Unmarshal([]byte(jsBU), &repBU) != nil || len(repBU.Batches) != repBU.Summary.Total {
		t.Fatalf("N2 --by-unit: code=%d total=%d batches=%d", codeBU, repBU.Summary.Total, len(repBU.Batches))
	}
	r20ApproveAll(t, dir)
	lockBefore, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))
	if outB1, _, codeB1 := runIn(t, dir, "preflight"); codeB1 != ExitOK || !strings.Contains(outB1, "没有待批准") {
		t.Fatalf("B1 preflight: %d %s", codeB1, outB1)
	}
	r20ApproveAll(t, dir)
	if lockAfter, _ := os.ReadFile(filepath.Join(dir, "harness.lock")); !bytes.Equal(lockBefore, lockAfter) {
		t.Fatal("B1 无待批时不应改动 harness.lock")
	}
	cyc := t.TempDir()
	putFile(t, cyc, "docs/PRD.md", "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 A\n- Status: Active\n- Release: 1\n- Priority: P0\n- AC-001-1: x。\n  - AC-001-1/N1: n\n")
	putFile(t, cyc, "docs/adr/ADR-001-a.md", "# ADR-001 A\n- Status: Accepted\n- Relates: ADR-002\n\n## 背景\nb\n## 决策\nd\n## 后果\nc\n")
	putFile(t, cyc, "docs/adr/ADR-002-b.md", "# ADR-002 B\n- Status: Accepted\n- Relates: ADR-001\n\n## 背景\nb\n## 决策\nd\n## 后果\nc\n")
	if outC, _, codeC := runIn(t, cyc, "preflight"); codeC != ExitViolated || !strings.Contains(outC, "引用环") || !strings.Contains(outC, "ADR-001") {
		t.Fatalf("E1 成环阻断失败: code=%d out=%s", codeC, outC)
	}
}

func TestRelease20_AC_082_2_N1_AC_082_2_E1_AC_082_2_B1(t *testing.T) {
	dir := r20Fixture(t, "")
	js, errs, code := runIn(t, dir, "preflight", "--json")
	var rep app.GuidedPreflightReport
	if code != ExitOK || errs != "" || json.Unmarshal([]byte(js), &rep) != nil || len(rep.Violations) != 0 || rep.Disclaimer == "" || len(rep.Batches) < 4 {
		t.Fatalf("N1/B1 preflight --json: code=%d err=%s rep=%+v", code, errs, rep)
	}
	if _, err := os.Stat(filepath.Join(dir, "harness.lock")); err == nil {
		t.Fatal("B1 preflight 不得写 harness.lock")
	}
	badDir := r20Fixture(t, "")
	putFile(t, badDir, "docs/PRD.md", "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 缺用例\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 缺少验收用例。\n")
	orig := makeTerminal
	t.Cleanup(func() { makeTerminal = orig })
	term := &r20Term{interactive: true, choices: []string{"y"}}
	makeTerminal = func(io.Writer) app.Terminal { return term }
	if out, _, codeE := runIn(t, badDir, "approve", "--no-view"); codeE != ExitViolated || term.prompts != 0 || !strings.Contains(out, "prd.") {
		t.Fatalf("E1 违规应前置阻断: code=%d prompts=%d out=%s", codeE, term.prompts, out)
	}
	if _, err := os.Stat(filepath.Join(badDir, "harness.lock")); err == nil {
		t.Fatal("E1 阻断后不得写 harness.lock")
	}
}

func TestRelease20_AC_082_3_N1_AC_082_3_N2_AC_082_3_B1_AC_082_3_E1(t *testing.T) {
	orig := makeTerminal
	t.Cleanup(func() { makeTerminal = orig })
	set := func(ok bool, c ...string) {
		makeTerminal = func(io.Writer) app.Terminal { return &r20Term{interactive: ok, choices: c} }
	}
	d1, d2, d3, d4 := r20Fixture(t, ""), r20Fixture(t, ""), r20Fixture(t, ""), r20Fixture(t, "")
	set(true, "y", "y", "y", "y", "y", "y")
	if out, errs, code := runIn(t, d1, "approve", "--no-view"); code != ExitOK || !strings.Contains(out, "剩余待批 0") {
		t.Fatalf("N1: code=%d err=%s out=%s", code, errs, out)
	}
	set(true, "y", "s", "y", "y", "y", "y", "y", "y")
	if out, errs, code := runIn(t, d2, "approve", "--by-unit", "--no-view"); code != ExitOK || !strings.Contains(out, "跳过") {
		t.Fatalf("N2: code=%d err=%s out=%s", code, errs, out)
	}
	set(true, "y", "q")
	if _, errs, code := runIn(t, d3, "approve", "--no-view"); code != ExitOK {
		t.Fatalf("B1: code=%d err=%s", code, errs)
	}
	if rep3, err := app.PreflightAll(d3, false); err != nil || rep3.Nothing || len(rep3.Batches) < 2 {
		t.Fatalf("B1 应保留未批批次: err=%v rep=%+v", err, rep3)
	}
	set(false)
	if _, errs, code := runIn(t, d4, "approve", "--no-view"); code != ExitViolated || !strings.Contains(errs, "交互式终端") {
		t.Fatalf("E1 非交互应拒绝: code=%d err=%s", code, errs)
	}
	if d := app.Gate(d4, gate.Request{Kind: gate.Command, Root: d4, Cwd: d4, Command: "harness approve"}); d.Allow {
		t.Fatalf("E1 gate.command 应拒绝无参 approve: %+v", d)
	}
	if _, err := os.Stat(filepath.Join(d4, "harness.lock")); err == nil {
		t.Fatal("E1 拒绝后不应写 harness.lock")
	}
}

func TestRelease20_AC_083_1_N1_AC_083_1_N2_AC_083_1_B1_AC_083_1_E1(t *testing.T) {
	dir := r20Fixture(t, "")
	origBuild, origTTY := buildPreview, previewInteractive
	t.Cleanup(func() { buildPreview, previewInteractive = origBuild, origTTY })
	var gotOpen []bool
	buildPreview = func(root string, opt preview.Options) (preview.Result, error) {
		gotOpen = append(gotOpen, opt.Open)
		return preview.Build(root, preview.Options{Target: opt.Target, Cascade: opt.Cascade, Open: false})
	}
	previewInteractive = func() bool { return true }
	if _, errs, code := runIn(t, dir, "preview"); code != ExitOK || errs != "" || !gotOpen[len(gotOpen)-1] {
		t.Fatalf("N1: %d %s", code, errs)
	}
	if _, errs, code := runIn(t, dir, "preview", "--no-open"); code != ExitOK || errs != "" || gotOpen[len(gotOpen)-1] {
		t.Fatalf("N2: %d %s", code, errs)
	}
	previewInteractive = defaultPreviewInteractive
	t.Setenv("CI", "true")
	if _, errs, code := runIn(t, dir, "preview"); code != ExitOK || errs != "" || gotOpen[len(gotOpen)-1] {
		t.Fatalf("B1: %d %s", code, errs)
	}
	if n := len(gotOpen); func() int { _, _, c := runIn(t, dir, "preview", "--open", "--no-open"); return c }() != ExitInternal || len(gotOpen) != n {
		t.Fatal("E1 互斥参数应退出 2 且不调用 Build")
	}
	if _, _, code := runIn(t, dir, "preview", "MOD-999"); code == ExitOK {
		t.Fatal("E1 不存在目标应返回非 0")
	}
}

type lbState struct {
	CurrentIndex int                         `json:"currentIndex"`
	Done         bool                        `json:"done"`
	Batches      []preview.ApprovalBatchView `json:"batches"`
}

func startLoopback(t *testing.T, dir string, extra ...string) (string, string, string, chan int) {
	urlCh, pinCh, codeCh := make(chan string, 1), make(chan string, 1), make(chan int, 1)
	makeTerminal = func(io.Writer) app.Terminal { return &r20Term{interactive: true, pinCh: pinCh} }
	serveOpenFunc, serveIdleTimeout = func(u string) error { urlCh <- u; return nil }, 5*time.Second
	var outB, errB bytes.Buffer
	go func() { codeCh <- approveCmd(dir, extra, &outB, &errB) }()
	select {
	case u := <-urlCh:
		base, tok, _ := strings.Cut(u, "/#token=")
		return base, tok, <-pinCh, codeCh
	case code := <-codeCh:
		t.Fatalf("approveCmd early: %d out=%s err=%s", code, outB.String(), errB.String())
		return "", "", "", nil
	}
}

func TestRelease20_AC_083_2_N1_AC_083_2_N2_AC_083_2_E1_AC_083_2_E2_AC_083_2_B1(t *testing.T) {
	origTerm, origOpen, origIdle := makeTerminal, serveOpenFunc, serveIdleTimeout
	t.Cleanup(func() { makeTerminal, serveOpenFunc, serveIdleTimeout = origTerm, origOpen, origIdle })
	start := func(dir string, extra ...string) (string, string, string, chan int) {
		return startLoopback(t, dir, extra...)
	}
	d1 := r20Fixture(t, "")
	base, tok, pin, done1 := start(d1)
	if c, _ := r20HTTP(t, http.MethodGet, base+"/api/state", "bad", nil); c != http.StatusForbidden {
		t.Fatalf("E1 bad token=%d", c)
	}
	if c, _ := r20HTTP(t, http.MethodPost, base+"/api/approve", tok, map[string]any{"batchIndex": 0, "digest": "00000000"}); c != http.StatusForbidden {
		t.Fatalf("E1 locked=%d", c)
	}
	c, sb := r20HTTP(t, http.MethodPost, base+"/api/unlock", tok, map[string]any{"pin": pin})
	var st lbState
	if c != http.StatusOK || json.Unmarshal(sb, &st) != nil {
		t.Fatalf("N1 unlock=%d", c)
	}
	if c, _ := r20HTTP(t, http.MethodPost, base+"/api/approve", tok, map[string]any{"batchIndex": 1, "digest": st.Batches[1].Digest}); c != http.StatusConflict {
		t.Fatalf("E1 out-of-order=%d", c)
	}
	prdPath := filepath.Join(d1, "docs/PRD.md")
	origPRD, _ := os.ReadFile(prdPath)
	_ = os.WriteFile(prdPath, append(append([]byte(nil), origPRD...), []byte("\n<!-- drift -->\n")...), 0o644)
	if c, _ := r20HTTP(t, http.MethodPost, base+"/api/approve", tok, map[string]any{"batchIndex": 0, "digest": st.Batches[0].Digest}); c != http.StatusConflict {
		t.Fatalf("E1 drift=%d", c)
	}
	_ = os.WriteFile(prdPath, origPRD, 0o644)
	for !st.Done {
		b := st.Batches[st.CurrentIndex]
		c, body := r20HTTP(t, http.MethodPost, base+"/api/approve", tok, map[string]any{"batchIndex": st.CurrentIndex, "digest": b.Digest})
		if c != http.StatusOK {
			t.Fatalf("N1 approve=%d %s", c, string(body))
		}
		_ = json.Unmarshal(body, &st)
	}
	if <-done1 != ExitOK {
		t.Fatal("N1 should exit 0")
	}
	d2 := r20Fixture(t, "")
	base2, tok2, pin2, done2 := start(d2, "--by-unit")
	_, sb2 := r20HTTP(t, http.MethodPost, base2+"/api/unlock", tok2, map[string]any{"pin": pin2})
	for _ = json.Unmarshal(sb2, &st); !st.Done; {
		b := st.Batches[st.CurrentIndex]
		ep, payload := "/api/approve", map[string]any{"batchIndex": st.CurrentIndex, "digest": b.Digest}
		if len(b.UnitIDs) == 1 && b.UnitIDs[0] == "FR-001" {
			ep, payload = "/api/skip", map[string]any{"batchIndex": st.CurrentIndex}
		}
		_, body := r20HTTP(t, http.MethodPost, base2+ep, tok2, payload)
		_ = json.Unmarshal(body, &st)
	}
	if <-done2 != ExitOK {
		t.Fatal("N2 skip should exit 0")
	}
	d3 := r20Fixture(t, "")
	base3, tok3, pin3, done3 := start(d3)
	wrong := "0000"
	if pin3 == wrong {
		wrong = "9999"
	}
	for range 5 {
		r20HTTP(t, http.MethodPost, base3+"/api/unlock", tok3, map[string]any{"pin": wrong})
	}
	if <-done3 != ExitViolated {
		t.Fatal("E2 5 wrong PINs should exit 1")
	}
	d4, d5 := r20Fixture(t, ""), r20Fixture(t, "")
	makeTerminal = func(io.Writer) app.Terminal {
		return &r20Term{interactive: true, choices: []string{"y", "y", "y", "y", "y", "y"}}
	}
	serveOpenFunc = func(string) error { return errors.New("no browser") }
	var err4 bytes.Buffer
	if code := approveCmd(d4, nil, &bytes.Buffer{}, &err4); code != ExitOK || !strings.Contains(err4.String(), "回退终端") {
		t.Fatalf("B1 fallback failed: %d %s", code, err4.String())
	}
	serveOpenFunc, serveIdleTimeout = func(string) error { return nil }, 60*time.Millisecond
	if approveCmd(d5, nil, &bytes.Buffer{}, &bytes.Buffer{}) != ExitViolated {
		t.Fatal("B1 idle timeout should exit 1")
	}
}

func TestRelease20_AC_083_3_N1_AC_083_3_N2_AC_083_3_B1_AC_083_3_E1_AC_083_3_E2(t *testing.T) {
	origTerm := makeTerminal
	t.Cleanup(func() { makeTerminal = origTerm })
	d1 := r20Fixture(t, "")
	if outE1, _, codeE1 := runIn(t, d1, "wait-approve", "--timeout", "120ms"); codeE1 != ExitViolated || !strings.Contains(outE1, "仍有") {
		t.Fatalf("E1 wait-approve timeout: %d %s", codeE1, outE1)
	}
	hookOut := filepath.Join(t.TempDir(), "hook.json")
	d2 := r20Fixture(t, `,"onApproveComplete":"cat > `+filepath.ToSlash(hookOut)+`"`)
	waitDone := make(chan int, 1)
	var waitOut bytes.Buffer
	go func() {
		waitDone <- waitApproveCmd(d2, []string{"--timeout", "5s", "--json"}, &waitOut, &bytes.Buffer{})
	}()
	time.Sleep(80 * time.Millisecond)
	r20ApproveAll(t, d2)
	var wrep app.WaitApproveReport
	if <-waitDone != ExitOK || json.Unmarshal(waitOut.Bytes(), &wrep) != nil || !wrep.Completed || len(wrep.Ready) == 0 {
		t.Fatalf("N1 wakeup mismatch: %s", waitOut.String())
	}
	var hsum app.ApproveSessionSummary
	if hb, err := os.ReadFile(hookOut); err != nil || json.Unmarshal(hb, &hsum) != nil || hsum.Remaining != 0 || hsum.ApprovedUnits == 0 {
		t.Fatalf("N2 hook stdin mismatch: err=%v raw=%s", err, string(hb))
	}
	if outB1, _, codeB1 := runIn(t, d2, "wait-approve", "--json"); codeB1 != ExitOK || !strings.Contains(outB1, `"completed": true`) {
		t.Fatalf("B1 immediate wait-approve: %d %s", codeB1, outB1)
	}
	d3 := r20Fixture(t, `,"onApproveComplete":"exit 7"`)
	makeTerminal = func(io.Writer) app.Terminal {
		return &r20Term{interactive: true, choices: []string{"y", "y", "y", "y", "y", "y"}}
	}
	if _, errs3, code3 := runIn(t, d3, "approve", "--no-view"); code3 != ExitOK || !strings.Contains(errs3, "onApproveComplete") {
		t.Fatalf("E2 hook failure warn: %d %s", code3, errs3)
	}
	if _, err := os.Stat(filepath.Join(d3, "harness.lock")); err != nil {
		t.Fatal("E2 hook failure must not roll back harness.lock")
	}
	evts, _ := metrics.Read(d3, time.Time{})
	saw := false
	for _, e := range evts {
		saw = saw || (e.Trigger == "approve_complete" && e.Blocked && len(e.Rules) == 1 && e.Rules[0] == "approve.hook")
	}
	if !saw {
		t.Fatalf("E2 events.jsonl missing approve.hook failure: %+v", evts)
	}
}

func TestRelease20_AllAcceptanceCasesCovered(t *testing.T) {
	_, f, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(f), "..", ".."))
	prdBytes, _ := os.ReadFile(filepath.Join(root, "docs", "PRD.md"))
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`AC-0(?:82|83)-\d+/[NEB]\d+`).FindAllString(string(prdBytes), -1) {
		seen[m] = true
	}
	if len(seen) < 25 {
		t.Fatalf("PRD Release 20 用例不足：%d", len(seen))
	}
	re, funcs := regexp.MustCompile(`(?m)^func\s+(Test\w+)\s*\(`), []string{}
	_ = filepath.WalkDir(filepath.Join(root, "internal"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, "_integration_test.go") {
			b, _ := os.ReadFile(p)
			for _, m := range re.FindAllSubmatch(b, -1) {
				funcs = append(funcs, string(m[1]))
			}
		}
		return err
	})
	all, missing := "\n"+strings.Join(funcs, "\n")+"\n", []string{}
	for c := range seen {
		if !strings.Contains(all, strings.NewReplacer("-", "_", "/", "_").Replace(c)) {
			missing = append(missing, c)
		}
	}
	if sort.Strings(missing); len(missing) > 0 {
		t.Fatalf("缺少集成测试的 Release 20 验收用例（%d）：%v", len(missing), missing)
	}
}

func waitEvent(t *testing.T, dir, bin, host, kind, command string) {
	t.Helper()
	input := map[string]any{"session_id": "wait", "tool_use_id": "await", "cwd": dir, "tool_name": "Bash", "tool_input": map[string]string{"command": command}}
	if host == "agy" {
		input = map[string]any{"conversationId": "wait", "toolCall": map[string]any{"id": "await", "name": "run_command", "args": map[string]string{"Cwd": dir, "CommandLine": command}}}
	}
	in, _ := json.Marshal(input)
	var stderr bytes.Buffer
	hook := exec.Command(bin, "gate", host, kind)
	hook.Dir, hook.Stdin, hook.Stderr = dir, bytes.NewReader(in), &stderr
	if err := hook.Run(); err != nil || stderr.Len() != 0 {
		t.Fatal(err, stderr.String())
	}
}

func waitSource(t *testing.T, dir string) string {
	t.Helper()
	for _, name := range []string{"cmd", "internal", "design"} {
		if err := os.CopyFS(filepath.Join(dir, name), os.DirFS(filepath.Join("../..", name))); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"go.mod", "go.sum"} {
		b, err := os.ReadFile(filepath.Join("../..", name))
		if err != nil {
			t.Fatal(err)
		}
		putFile(t, dir, name, string(b))
	}
	cliGit(t, dir, "init", "-q")
	cliGit(t, dir, "add", ".")
	cliGit(t, dir, "commit", "-qm", "bootstrap fixture")
	bin := filepath.Join(t.TempDir(), "harness")
	build := exec.Command("go", "build", "-buildvcs=true", "-o", bin, "./cmd/harness")
	build.Dir = dir
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatal(err, string(b))
	}
	return bin
}

func TestWait_AC_095_1_N1_AC_099_1_N1(t *testing.T) {
	origTerm, origOpen, origIdle := makeTerminal, serveOpenFunc, serveIdleTimeout
	t.Cleanup(func() { makeTerminal, serveOpenFunc, serveIdleTimeout = origTerm, origOpen, origIdle })
	bin := filepath.Join(t.TempDir(), "harness")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/harness").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	t.Setenv("PATH", filepath.Dir(bin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	srcDir := r20Fixture(t, "")
	srcBin := waitSource(t, srcDir)

	for _, host := range []string{"claudecode", "codex", "agy"} {
		for _, entry := range []string{"installed", "source"} {
			for _, mode := range []string{"terminal", "loopback"} {
				t.Run(host+"/"+entry+"/"+mode, func(t *testing.T) {
					var dir string
					program := bin
					args := []string{"harness", "wait-approve", "--timeout", "10s", "--json"}
					if entry == "source" {
						t.Setenv("GOROOT", "")
						t.Setenv("GOWORK", "off")
						t.Setenv("GOFLAGS", "")
						t.Setenv("GOENV", "off")
						cliGit(t, srcDir, "checkout", "--", "docs", "harness.json")
						_ = os.RemoveAll(filepath.Join(srcDir, ".harness"))
						_ = os.Remove(filepath.Join(srcDir, "harness.lock"))
						dir, program = srcDir, srcBin
						args = append([]string{"go", "run", "./cmd/harness"}, args[1:]...)
					} else {
						dir = r20Fixture(t, "")
					}
					event := func(kind string) { waitEvent(t, dir, program, host, kind, strings.Join(args, " ")) }
					event("PreToolUse")
					if _, ok := gate.Running(dir); ok {
						t.Fatal("wait blocked approval")
					}
					cmd := exec.Command(args[0], args[1:]...)
					var out bytes.Buffer
					cmd.Dir, cmd.Stdout = dir, &out
					if err := cmd.Start(); err != nil {
						t.Fatal(err)
					}
					done := make(chan error, 1)
					go func() { done <- cmd.Wait() }()
					select {
					case err := <-done:
						t.Fatal("premature exit", err)
					case <-time.After(150 * time.Millisecond):
					}
					if mode == "terminal" {
						r20ApproveAll(t, dir)
					} else {
						base, tok, pin, exit := startLoopback(t, dir)
						c, body := r20HTTP(t, http.MethodPost, base+"/api/unlock", tok, map[string]any{"pin": pin})
						for {
							var st lbState
							if c != http.StatusOK || json.Unmarshal(body, &st) != nil {
								t.Fatal(c, string(body))
							}
							if st.Done {
								break
							}
							c, body = r20HTTP(t, http.MethodPost, base+"/api/approve", tok, map[string]any{"batchIndex": st.CurrentIndex, "digest": st.Batches[st.CurrentIndex].Digest})
						}
						if <-exit != ExitOK {
							t.Fatal("loopback failed")
						}
					}
					var rep app.WaitApproveReport
					if err := <-done; err != nil || json.Unmarshal(out.Bytes(), &rep) != nil || !rep.Completed || len(rep.Ready) != 2 {
						t.Fatal(err, out.String())
					}
					event("PostToolUse")
					// 首次读取也消耗时间预算，过期不能借历史完成事件报告成功。
					if out, diag, code := runIn(t, dir, "wait-approve", "--timeout", "1ns", "--json"); code != ExitViolated || !strings.Contains(out, `"completed": false`) || !strings.Contains(diag, "状态不可读") {
						t.Fatalf("expired: %d %s %s", code, out, diag)
					}
					if out, _, code := runIn(t, dir, "wait-approve", "--timeout", "2s", "--json"); code != ExitOK || !strings.Contains(out, `"completed": true`) {
						t.Fatal(out)
					}

				})
			}
		}
	}
}

func TestLoopbackMerge_AC_094_1_N1(t *testing.T) {
	origTerm, origOpen, origIdle := makeTerminal, serveOpenFunc, serveIdleTimeout
	t.Cleanup(func() { makeTerminal, serveOpenFunc, serveIdleTimeout = origTerm, origOpen, origIdle })
	dir := r20Fixture(t, "")
	r20ApproveAll(t, dir)
	doc, err := os.ReadFile(filepath.Join(dir, "docs/tasks.md"))
	if err != nil {
		t.Fatal(err)
	}
	putFile(t, dir, "docs/tasks.md", strings.ReplaceAll(string(doc), "实现", "交付"))
	base, tok, pin, exit := startLoopback(t, dir, "--by-unit")
	c, body := r20HTTP(t, http.MethodPost, base+"/api/unlock", tok, map[string]any{"pin": pin})
	var st lbState
	if c != http.StatusOK || json.Unmarshal(body, &st) != nil || len(st.Batches) != 2 {
		t.Fatal(c, string(body))
	}
	other := st.Batches[1].UnitIDs[0]
	if err := app.Approve(dir, other, &r20Term{interactive: true, choices: []string{"y"}}); err != nil {
		t.Fatal(err)
	}
	for i, b := range st.Batches {
		code, data := r20HTTP(t, http.MethodPost, base+"/api/approve", tok, map[string]any{"batchIndex": i, "digest": b.Digest})
		if code != http.StatusOK {
			t.Fatal(code, string(data))
		}
	}
	if code := <-exit; code != ExitOK {
		t.Fatal(code)
	}
	if p, err := app.PreflightAll(dir, false); err != nil || !p.Nothing {
		t.Fatal(err, p)
	}
	events, err := metrics.Read(dir, time.Time{})
	if err != nil || len(events) == 0 || events[len(events)-1].Approved != 1 {
		t.Fatal(err, events)
	}
}

func TestWaitFailure_AC_099_1_B1(t *testing.T) {
	dir := r20Fixture(t, "")
	t.Setenv("GOROOT", "")
	t.Setenv("GOENV", "off")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "off")
	bin := waitSource(t, dir)
	t.Setenv("PATH", filepath.Dir(bin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := gate.Before(dir, "wait"); err != nil {
		t.Fatal(err)
	}
	since, ok := gate.Running(dir)
	if !ok {
		t.Fatal("no original snapshot")
	}
	for _, host := range []string{"claudecode", "codex", "agy"} {
		for _, prefix := range []string{"harness", "go run ./cmd/harness"} {
			command := prefix + " wait-approve --timeout=500ms --json"
			waitEvent(t, dir, bin, host, "PreToolUse", command)
			check := func() {
				entries, err := os.ReadDir(filepath.Join(dir, ".harness", "snap"))
				if err != nil || len(entries) != 1 {
					t.Fatal("unexpected registration", host, prefix, entries, err)
				}
				if ts, running := gate.Running(dir); !running || !ts.Equal(since) {
					t.Fatal("lost original", host, prefix)
				}
			}
			check()
			args := strings.Fields(command)
			cmd := exec.Command(args[0], args[1:]...)
			cmd.Dir = dir
			b, err := cmd.Output()
			var report app.WaitApproveReport
			if err == nil || json.Unmarshal(b, &report) != nil || report.Completed || report.Remaining <= 0 || len(report.PendingIDs) == 0 {
				t.Fatal(err, string(b))
			}
			waitEvent(t, dir, bin, host, "PostToolUseFailure", command)
			check()
		}
	}
	if _, err := gate.After(dir, "wait", func(string) bool { return true }); err != nil {
		t.Fatal(err)
	}
	// 检出根相同但源码已变，必须退回普通保护。
	putFile(t, dir, "cmd/harness/untracked.go", "package main\n")
	waitEvent(t, dir, bin, "codex", "PreToolUse", "go run ./cmd/harness wait-approve")
	if _, ok := gate.Running(dir); !ok {
		t.Fatal("untracked source trusted")
	}
}
