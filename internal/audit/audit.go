// Package audit 是 harness 中唯一引入网络包的模块：以 HTTP GET 实现语言包查询包仓库所用的 Fetch（MOD-20，ADR-025）。
// 只由 cli 导入，其他模块经 Fetch 参数访问网络（NFR-001）。
package audit

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Timeout 是单次请求的超时。
const Timeout = 30 * time.Second

// MaxBody 是读取响应体的上限。
const MaxBody = 16 << 20

var client = &http.Client{Timeout: Timeout}

// Fetch 以 HTTP GET 取 url：200 返回响应体，404 与 410 返回 found 为 false，其他状态与网络错误返回错误（IF-051）。
//
// harness:IF-051
func Fetch(ctx context.Context, url string) (body []byte, found bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", "harness-audit")
	resp, err := client.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		b, err := io.ReadAll(io.LimitReader(resp.Body, MaxBody))
		return b, err == nil, err
	case http.StatusNotFound, http.StatusGone:
		return nil, false, nil
	default:
		return nil, false, fmt.Errorf("%s 返回 %s", url, resp.Status)
	}
}
