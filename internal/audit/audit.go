package audit

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	Timeout = time.Second * 30
	MaxBody = 16 * 1024 * 1024
)

var registry = http.Client{Timeout: Timeout}

// harness:IF-051
func Fetch(ctx context.Context, url string) (body []byte, found bool, err error) {
	request, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return
	}
	request.Header.Set("User-Agent", "harness-audit")
	response, err := registry.Do(request)
	if err != nil {
		return
	}
	defer response.Body.Close()
	code := response.StatusCode
	if code == 404 || code == 410 {
		return
	}
	if code != 200 {
		err = fmt.Errorf("%s 返回 %s", url, response.Status)
		return
	}
	body, err = io.ReadAll(io.LimitReader(response.Body, MaxBody))
	found = err == nil
	return
}
