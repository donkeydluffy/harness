package preview

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeApprovalCtrl struct {
	mu       sync.Mutex
	batches  []ApprovalBatchView
	driftAt  string
	approved []string
}

func (f *fakeApprovalCtrl) Batches() []ApprovalBatchView {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]ApprovalBatchView(nil), f.batches...)
}

func (f *fakeApprovalCtrl) CurrentIndex() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.batches {
		if f.batches[i].Status == "pending" {
			return i
		}
	}
	return -1
}

func (f *fakeApprovalCtrl) ApproveCurrent(expectedDigest string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	idx := -1
	for i := range f.batches {
		if f.batches[i].Status == "pending" {
			idx = i
			break
		}
	}
	if idx < 0 {
		return errors.New("no pending batch")
	}
	if f.driftAt == f.batches[idx].ID || expectedDigest != f.batches[idx].Digest {
		return ErrDigestDrift
	}
	f.batches[idx].Status = "approved"
	f.approved = append(f.approved, f.batches[idx].ID)
	return nil
}

func (f *fakeApprovalCtrl) SkipCurrent() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	idx := -1
	for i := range f.batches {
		if f.batches[i].Status == "pending" {
			idx = i
			break
		}
	}
	if idx < 0 {
		return errors.New("no pending batch")
	}
	f.batches[idx].Status = "skipped"
	f.batches[idx].SkipReason = "人工跳过"
	skipped := map[string]bool{f.batches[idx].ID: true}
	for j := idx + 1; j < len(f.batches); j++ {
		if f.batches[j].Status != "pending" {
			continue
		}
		for _, dep := range f.batches[j].DependsOn {
			if skipped[dep] {
				f.batches[j].Status = "skipped"
				f.batches[j].SkipReason = "上游跳过：" + dep
				skipped[f.batches[j].ID] = true
				break
			}
		}
	}
	return nil
}

var pinRe = regexp.MustCompile(`PIN 码：(\d{4})`)

func apiCall(t *testing.T, method, url, token string, body any) (int, []byte) {
	t.Helper()
	var r io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, url, r)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("X-Harness-Token", token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, url, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func startTestServer(t *testing.T, root string, ctrl ApprovalController, opt ServeOptions) (baseURL, token, pin string, doneCh <-chan error) {
	t.Helper()
	urlCh := make(chan string, 1)
	pinCh := make(chan string, 1)
	errCh := make(chan error, 1)
	opt.OpenBrowser = true
	opt.OpenFunc = func(u string) error {
		urlCh <- u
		return nil
	}
	opt.Notify = func(msg string) {
		if m := pinRe.FindStringSubmatch(msg); len(m) == 2 {
			pinCh <- m[1]
		}
	}
	go func() { errCh <- ServeApproval(root, ctrl, opt) }()
	select {
	case u := <-urlCh:
		base, tok, ok := strings.Cut(u, "/#token=")
		if !ok || len(tok) != 64 {
			t.Fatalf("unexpected loopback URL: %s", u)
		}
		baseURL, token = base, tok
	case err := <-errCh:
		t.Fatalf("server exited early: %v", err)
	case <-time.After(3 * time.Second):
		t.Fatal("timeout waiting for loopback server")
	}
	select {
	case pin = <-pinCh:
	case <-time.After(3 * time.Second):
		t.Fatal("timeout waiting for terminal PIN")
	}
	return baseURL, token, pin, errCh
}

func TestServeApproval_IF_087(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"docs/PRD.md":                   "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md": "# 架构总览\n- Status: Draft\n\n### MOD-01 core\n- Status: Active\n- Paths: internal/core/**\n- Public: internal/core/core.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: true\n- Coverage: 80\n",
	})

	// 1. 完整回环流程：HTML 零凭证泄露、令牌校验、PIN 解锁、顺序锁、校验码漂移拒绝、批准与跳过级联传播、完毕自动关闭
	t.Run("flow_order_drift_skip_and_autoclose", func(t *testing.T) {
		ctrl := &fakeApprovalCtrl{batches: []ApprovalBatchView{
			{ID: "B-01", Layer: "PRD", File: "docs/PRD.md", Title: "PRD", Digest: "aaaa1111", Status: "pending", UnitIDs: []string{"FR-001"}},
			{ID: "B-02", Layer: "Arch", File: "docs/architecture/overview.md", Title: "MOD-01", Digest: "bbbb2222", DependsOn: []string{"B-01"}, Status: "pending", UnitIDs: []string{"MOD-01"}},
			{ID: "B-03", Layer: "Task", File: "docs/tasks.md", Title: "T-001", Digest: "cccc3333", DependsOn: []string{"B-02"}, Status: "pending", UnitIDs: []string{"T-001"}},
		}}
		base, tok, pin, doneCh := startTestServer(t, dir, ctrl, ServeOptions{IdleTimeout: 5 * time.Second, MaxPinTries: 5})

		code, htmlBody := apiCall(t, http.MethodGet, base+"/", "", nil)
		htmlStr := string(htmlBody)
		if code != http.StatusOK || strings.Contains(htmlStr, tok) || strings.Contains(htmlStr, pin) || strings.Contains(htmlStr, "http://") || strings.Contains(htmlStr, "https://") {
			t.Fatalf("GET / status=%d or leaked secrets/external URLs", code)
		}
		for _, want := range []string{`data-loopback="true"`, `id="pin-modal"`, `id="loopback-approval-bar"`, `id="btn-approve-batch"`, `id="btn-skip-batch"`, `/api/unlock`, `/api/approve`, `/api/skip`} {
			if !strings.Contains(htmlStr, want) {
				t.Errorf("回环审批页缺少控件 %q", want)
			}
		}
		// 回归校验：多批次队列横向滚动且按钮区不被固定高度、换行或长标题裁剪
		for _, tc := range []struct {
			name string
			re   *regexp.Regexp
		}{
			{"lb-bar", regexp.MustCompile(`footer\.approve-bar\.lb-bar\{[^}]*min-height:var\(--spacing-14\)[^}]*height:auto[^}]*flex-wrap:nowrap[^}]*\}`)},
			{"lb-queue", regexp.MustCompile(`\.lb-queue\{[^}]*flex-wrap:nowrap[^}]*overflow-x:auto[^}]*\}`)},
			{"lb-pill", regexp.MustCompile(`\.lb-pill\{[^}]*flex-shrink:0[^}]*white-space:nowrap[^}]*\}`)},
			{"lb-actions", regexp.MustCompile(`\.lb-actions\{[^}]*flex-shrink:0[^}]*white-space:nowrap[^}]*\}`)},
			{"lb-msg", regexp.MustCompile(`\.lb-msg\{[^}]*max-width:[^;}]+[^}]*overflow:hidden[^}]*text-overflow:ellipsis[^}]*\}`)},
			{"media-860", regexp.MustCompile(`@media\(max-width:860px\)\{.*footer\.approve-bar,footer\.approve-bar\.lb-bar\{[^}]*height:auto[^}]*\}\.lb-queue\{[^}]*overflow-x:auto[^}]*flex-wrap:nowrap[^}]*\}\.lb-actions\{[^}]*flex-wrap:wrap[^}]*\}\.lb-msg\{[^}]*overflow-wrap:anywhere[^}]*\}`)},
			{"cur-pill-scroll", regexp.MustCompile(`qEl\.querySelector\('\.lb-pill-cur'\);\s*if\(curPill\)qEl\.scrollLeft=`)},
		} {
			if !tc.re.MatchString(htmlStr) {
				t.Errorf("回环审批页缺少防裁剪回归校验项 %s", tc.name)
			}
		}
		// 静态 preview.Build 输出保持只读模式，不得包含回环写操作控件
		staticRes, serr := Build(dir, Options{})
		if serr != nil {
			t.Fatalf("static Build failed: %v", serr)
		}
		staticHTML, _ := os.ReadFile(staticRes.Path)
		staticStr := string(staticHTML)
		if !strings.Contains(staticStr, `data-loopback="false"`) {
			t.Errorf("静态预览页应标记 data-loopback=false")
		}
		for _, forbid := range []string{`id="pin-modal"`, `id="loopback-approval-bar"`, `id="btn-approve-batch"`, `id="btn-skip-batch"`} {
			if strings.Contains(staticStr, forbid) {
				t.Errorf("静态只读预览页不应渲染回环写控件 %q", forbid)
			}
		}
		if code, _ := apiCall(t, http.MethodGet, base+"/api/state", "wrong", nil); code != http.StatusForbidden {
			t.Fatalf("bad token should return 403, got %d", code)
		}
		if code, _ := apiCall(t, http.MethodPost, base+"/api/approve", tok, map[string]any{"batchIndex": 0, "digest": "aaaa1111"}); code != http.StatusForbidden {
			t.Fatalf("locked session should reject approve with 403, got %d", code)
		}
		if code, _ := apiCall(t, http.MethodPost, base+"/api/unlock", tok, map[string]any{"pin": pin}); code != http.StatusOK {
			t.Fatalf("valid PIN should unlock with 200, got %d", code)
		}
		// 跳序提交第 2 批 -> 409
		if code, _ := apiCall(t, http.MethodPost, base+"/api/approve", tok, map[string]any{"batchIndex": 1, "digest": "bbbb2222"}); code != http.StatusConflict {
			t.Fatalf("out-of-order approve should return 409, got %d", code)
		}
		// 校验码漂移 -> 409
		if code, _ := apiCall(t, http.MethodPost, base+"/api/approve", tok, map[string]any{"batchIndex": 0, "digest": "deadbeef"}); code != http.StatusConflict {
			t.Fatalf("digest mismatch should return 409, got %d", code)
		}
		// 批准第 1 批 -> 200
		if code, _ := apiCall(t, http.MethodPost, base+"/api/approve", tok, map[string]any{"batchIndex": 0, "digest": "aaaa1111"}); code != http.StatusOK {
			t.Fatalf("batch 0 approve should succeed, got %d", code)
		}
		// 跳过第 2 批 -> 自动级联跳过第 3 批并自动关闭服务
		code, body := apiCall(t, http.MethodPost, base+"/api/skip", tok, map[string]any{"batchIndex": 1})
		if code != http.StatusOK {
			t.Fatalf("batch 1 skip should succeed, got %d: %s", code, string(body))
		}
		var st apiStateResponse
		if err := json.Unmarshal(body, &st); err != nil || !st.Done || st.Batches[2].Status != "skipped" {
			t.Fatalf("skip cascade state unexpected: %+v err=%v", st, err)
		}
		select {
		case err := <-doneCh:
			if err != nil {
				t.Fatalf("server should exit cleanly, got %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("server did not auto-close after completion")
		}
	})

	// 2. 连续输错 5 次 PIN 立即锁定并终止
	t.Run("pin_5_wrong_tries_locks", func(t *testing.T) {
		ctrl := &fakeApprovalCtrl{batches: []ApprovalBatchView{{ID: "B-01", Digest: "aaaa1111", Status: "pending", UnitIDs: []string{"FR-001"}}}}
		base, tok, pin, doneCh := startTestServer(t, dir, ctrl, ServeOptions{IdleTimeout: 5 * time.Second, MaxPinTries: 5})
		wrong := "0000"
		if pin == wrong {
			wrong = "9999"
		}
		for i := 0; i < 5; i++ {
			if code, _ := apiCall(t, http.MethodPost, base+"/api/unlock", tok, map[string]any{"pin": wrong}); code != http.StatusForbidden {
				t.Fatalf("try %d expected 403, got %d", i+1, code)
			}
		}
		select {
		case err := <-doneCh:
			if !errors.Is(err, ErrPinLocked) {
				t.Fatalf("expected ErrPinLocked, got %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("server did not terminate after 5 wrong PINs")
		}
	})

	// 3. 空闲超时自动关闭并返回 ErrSessionTimeout
	t.Run("idle_timeout", func(t *testing.T) {
		ctrl := &fakeApprovalCtrl{batches: []ApprovalBatchView{{ID: "B-01", Digest: "aaaa1111", Status: "pending", UnitIDs: []string{"FR-001"}}}}
		err := ServeApproval(dir, ctrl, ServeOptions{IdleTimeout: 60 * time.Millisecond, OpenBrowser: false})
		if !errors.Is(err, ErrSessionTimeout) {
			t.Fatalf("expected ErrSessionTimeout, got %v", err)
		}
	})

	// 4. 浏览器打开失败立即关闭监听并返回 ErrOpenBrowser
	t.Run("browser_open_failure_fallback", func(t *testing.T) {
		ctrl := &fakeApprovalCtrl{batches: []ApprovalBatchView{{ID: "B-01", Digest: "aaaa1111", Status: "pending", UnitIDs: []string{"FR-001"}}}}
		err := ServeApproval(dir, ctrl, ServeOptions{
			IdleTimeout: 5 * time.Second,
			OpenBrowser: true,
			OpenFunc:    func(string) error { return errors.New("no display") },
		})
		if !errors.Is(err, ErrOpenBrowser) {
			t.Fatalf("expected ErrOpenBrowser, got %v", err)
		}
	})
}
