package audit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetch_IF_051(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			if r.Header.Get("User-Agent") != "harness-audit" {
				t.Errorf("User-Agent：%q", r.Header.Get("User-Agent"))
			}
			w.Write([]byte("body"))
		case "/gone":
			w.WriteHeader(http.StatusGone)
		case "/boom":
			w.WriteHeader(http.StatusBadGateway)
		default:
			http.NotFound(w, r)
		}
	}))
	ctx := context.Background()
	if b, found, err := Fetch(ctx, srv.URL+"/ok"); err != nil || !found || string(b) != "body" {
		t.Fatalf("200：%q %v %v", b, found, err)
	}
	for _, p := range []string{"/missing", "/gone"} {
		if b, found, err := Fetch(ctx, srv.URL+p); err != nil || found || b != nil {
			t.Fatalf("%s 应为不存在：%v %v", p, found, err)
		}
	}
	if _, _, err := Fetch(ctx, srv.URL+"/boom"); err == nil {
		t.Fatal("502 应返回错误")
	}
	srv.Close()
	if _, _, err := Fetch(ctx, srv.URL+"/ok"); err == nil {
		t.Fatal("服务不可用时应返回错误")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, err := Fetch(cancelled, "http://127.0.0.1:1/"); err == nil {
		t.Fatal("取消的请求应返回错误")
	}
}
