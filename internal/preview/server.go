package preview

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// 回环审批会话默认参数与哨兵错误（IF-087，AC-083-2，ADR-050）。
const (
	DefaultIdleTimeout = 15 * time.Minute
	DefaultMaxPinTries = 5
)

var (
	ErrOpenBrowser    = errors.New("无法自动打开浏览器")
	ErrPinLocked      = errors.New("连续输错 PIN 达上限，审批会话已锁定并终止")
	ErrSessionTimeout = errors.New("审批会话空闲超时，服务已自动关闭")
	ErrDigestDrift    = errors.New("批次校验码已漂移，请刷新页面核对后重试")
)

// ApprovalBatchView 是回环审批页展示与提交的单个拓扑批次视图（IF-087）。
type ApprovalBatchView struct {
	ID         string              `json:"id"`
	Layer      string              `json:"layer"`
	File       string              `json:"file"`
	Title      string              `json:"title"`
	Digest     string              `json:"digest"`
	DependsOn  []string            `json:"dependsOn,omitempty"`
	Status     string              `json:"status"` // pending / approved / skipped
	SkipReason string              `json:"skipReason,omitempty"`
	UnitIDs    []string            `json:"unitIds"`
	Diffs      map[string][]string `json:"diffs,omitempty"`
	Hints      []string            `json:"hints,omitempty"`
}

// ApprovalController 是 MOD-24 对批准落盘编排层的依赖倒置窄接口（由 MOD-01 注入包装 IF-086 GuidedSession）。
type ApprovalController interface {
	Batches() []ApprovalBatchView
	CurrentIndex() int
	ApproveCurrent(expectedDigest string) error
	SkipCurrent() error
}

// ServeOptions 配置本机 127.0.0.1 回环 4 位 PIN 审批会话（IF-087）。
type ServeOptions struct {
	IdleTimeout time.Duration        // 空闲自动关闭超时；<= 0 时默认 15 分钟
	MaxPinTries int                  // 连续输错 PIN 上限；<= 0 时默认 5 次
	Notify      func(msg string)     // 仅用于向人工交互终端打印 4 位 PIN 与会话提示
	OpenBrowser bool                 // 为真时打开带 #token=<hex> 的本机回环地址；打开失败时立即关闭服务并返回 ErrOpenBrowser
	OpenFunc    func(u string) error // 可选：供测试接管浏览器打开动作，nil 时使用系统默认浏览器
}

type apiStateResponse struct {
	Unlocked       bool                `json:"unlocked"`
	Locked         bool                `json:"locked"`
	RemainingTries int                 `json:"remainingTries"`
	CurrentIndex   int                 `json:"currentIndex"`
	Done           bool                `json:"done"`
	Batches        []ApprovalBatchView `json:"batches"`
}

type unlockRequest struct {
	PIN string `json:"pin"`
}

type batchActionRequest struct {
	BatchIndex *int   `json:"batchIndex"`
	Digest     string `json:"digest,omitempty"`
}

func randomSessionSecrets() (string, string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	n, err := rand.Int(rand.Reader, big.NewInt(10000))
	if err != nil {
		return "", "", err
	}
	return hex.EncodeToString(buf), fmt.Sprintf("%04d", n.Int64()), nil
}

// ServeApproval 仅绑定本机回环 127.0.0.1:0，生成内存随机令牌与 4 位一次性 PIN（不落盘、不写入 HTML），
// 提供顺序锁定的回环网页审批 API（/api/unlock、/api/state、/api/approve、/api/skip），
// 全部批次处理完毕、连续输错 PIN 达上限或空闲超时后自动关闭监听（IF-087，ADR-050）。
//
// harness:IF-087
func ServeApproval(root string, ctrl ApprovalController, opt ServeOptions) error {
	if ctrl == nil {
		return errors.New("审批控制器不能为空")
	}
	idle := opt.IdleTimeout
	if idle <= 0 {
		idle = DefaultIdleTimeout
	}
	maxTries := opt.MaxPinTries
	if maxTries <= 0 {
		maxTries = DefaultMaxPinTries
	}
	token, pin, err := randomSessionSecrets()
	if err != nil {
		return fmt.Errorf("生成会话凭证失败：%w", err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("绑定本机回环端口失败：%w", err)
	}
	addr := ln.Addr().String()
	pageURL := "http://" + addr + "/#token=" + token

	var (
		mu         sync.Mutex
		unlocked   bool
		locked     bool
		wrongTries int
		doneOnce   sync.Once
		doneCh     = make(chan error, 1)
		activityCh = make(chan struct{}, 1)
	)
	finish := func(err error) {
		doneOnce.Do(func() { doneCh <- err })
	}
	touch := func() {
		select {
		case activityCh <- struct{}{}:
		default:
		}
	}
	checkToken := func(r *http.Request) bool {
		got := strings.TrimSpace(r.Header.Get("X-Harness-Token"))
		return len(got) == len(token) && subtle.ConstantTimeCompare([]byte(got), []byte(token)) == 1
	}
	stateSnapshot := func() apiStateResponse {
		batches := ctrl.Batches()
		if batches == nil {
			batches = []ApprovalBatchView{}
		}
		cur := ctrl.CurrentIndex()
		rem := maxTries - wrongTries
		if rem < 0 {
			rem = 0
		}
		return apiStateResponse{
			Unlocked: unlocked, Locked: locked, RemainingTries: rem,
			CurrentIndex: cur, Done: cur < 0, Batches: batches,
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		htmlBytes, rerr := renderLoopbackPage(root)
		if rerr != nil {
			http.Error(w, rerr.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(htmlBytes)
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		if !checkToken(r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "无效的会话令牌"})
			return
		}
		touch()
		mu.Lock()
		st := stateSnapshot()
		mu.Unlock()
		writeJSON(w, http.StatusOK, st)
	})
	mux.HandleFunc("/api/unlock", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		if !checkToken(r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "无效的会话令牌"})
			return
		}
		touch()
		var req unlockRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求格式"})
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if locked {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": ErrPinLocked.Error(), "locked": true, "remainingTries": 0})
			return
		}
		gotPIN := strings.TrimSpace(req.PIN)
		if len(gotPIN) == len(pin) && subtle.ConstantTimeCompare([]byte(gotPIN), []byte(pin)) == 1 {
			unlocked = true
			writeJSON(w, http.StatusOK, stateSnapshot())
			return
		}
		wrongTries++
		rem := maxTries - wrongTries
		if rem <= 0 {
			locked = true
			writeJSON(w, http.StatusForbidden, map[string]any{"error": ErrPinLocked.Error(), "locked": true, "remainingTries": 0})
			go finish(ErrPinLocked)
			return
		}
		writeJSON(w, http.StatusForbidden, map[string]any{"error": fmt.Sprintf("PIN 码错误，剩余尝试次数：%d", rem), "locked": false, "remainingTries": rem})
	})
	mux.HandleFunc("/api/approve", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		if !checkToken(r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "无效的会话令牌"})
			return
		}
		touch()
		var req batchActionRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求格式"})
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if !unlocked || locked {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "请先输入终端 4 位 PIN 码解锁审批会话"})
			return
		}
		cur := ctrl.CurrentIndex()
		if cur < 0 || req.BatchIndex == nil || *req.BatchIndex != cur {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "必须按拓扑顺序批准当前首位待批批次"})
			return
		}
		digest := strings.TrimSpace(req.Digest)
		if digest == "" {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "缺少批次校验码"})
			return
		}
		batches := ctrl.Batches()
		if cur < len(batches) && batches[cur].Digest != "" && batches[cur].Digest != digest {
			writeJSON(w, http.StatusConflict, map[string]string{"error": ErrDigestDrift.Error()})
			return
		}
		if err := ctrl.ApproveCurrent(digest); err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		st := stateSnapshot()
		writeJSON(w, http.StatusOK, st)
		if st.Done {
			go finish(nil)
		}
	})
	mux.HandleFunc("/api/skip", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		if !checkToken(r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "无效的会话令牌"})
			return
		}
		touch()
		var req batchActionRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "无效的请求格式"})
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if !unlocked || locked {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "请先输入终端 4 位 PIN 码解锁审批会话"})
			return
		}
		cur := ctrl.CurrentIndex()
		if cur < 0 || req.BatchIndex == nil || *req.BatchIndex != cur {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "必须按拓扑顺序处理当前首位待批批次"})
			return
		}
		if err := ctrl.SkipCurrent(); err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		st := stateSnapshot()
		writeJSON(w, http.StatusOK, st)
		if st.Done {
			go finish(nil)
		}
	})

	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	serveErr := make(chan error, 1)
	go func() {
		if serr := srv.Serve(ln); serr != nil && !errors.Is(serr, http.ErrServerClosed) {
			serveErr <- serr
		}
	}()

	if opt.OpenBrowser {
		opener := opt.OpenFunc
		if opener == nil {
			opener = openURL
		}
		if oerr := opener(pageURL); oerr != nil {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			_ = srv.Shutdown(ctx)
			cancel()
			_ = ln.Close()
			return fmt.Errorf("%w：%v", ErrOpenBrowser, oerr)
		}
	}
	if opt.Notify != nil {
		opt.Notify(fmt.Sprintf("已启动本机回环审批页（http://%s/），请在页面输入一次性 4 位 PIN 码：%s（连续输错 %d 次锁定，空闲 %s 自动关闭）\n", addr, pin, maxTries, idle))
	}

	timer := time.NewTimer(idle)
	defer timer.Stop()
	var resultErr error
	for {
		select {
		case resultErr = <-doneCh:
			goto shutdown
		case resultErr = <-serveErr:
			goto shutdown
		case <-activityCh:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(idle)
		case <-timer.C:
			resultErr = ErrSessionTimeout
			goto shutdown
		}
	}

shutdown:
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	_ = srv.Shutdown(ctx)
	cancel()
	_ = ln.Close()
	return resultErr
}

func renderLoopbackPage(root string) ([]byte, error) {
	s, err := workspace.Load(root, workspace.LoadOptions{WithSources: true, WithTests: true})
	if err != nil {
		return nil, err
	}
	pending, err := resolvePending(s, "", false)
	if err != nil {
		return nil, err
	}
	data := buildPageData(root, s, Options{}, pending)
	data.Title = "harness approve"
	return renderHTML(data)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
