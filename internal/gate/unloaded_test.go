package gate

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnloaded_IF_059(t *testing.T) {
	root := t.TempDir()
	loadErr := errors.New("harness.lock：不是合法的 JSON")
	if d := Unloaded(root, Request{Kind: Read, Paths: []string{"harness.lock"}}, loadErr); !d.Allow {
		t.Errorf("读取锁文件应放行：%+v", d)
	}
	if d := Unloaded(root, Request{Kind: Read, Paths: []string{"config/.env"}}, loadErr); d.Allow || d.Rule != "gate.sensitive" {
		t.Errorf("读取默认敏感路径应拒绝：%+v", d)
	}
	for _, k := range []Kind{Write, Command, PostWrite, SessionStart} {
		d := Unloaded(root, Request{Kind: k, Paths: []string{"docs/PRD.md"}, Command: "ls"}, loadErr)
		if d.Allow || d.Rule != "gate.error" || !strings.Contains(d.Reason, "harness.lock") {
			t.Errorf("%s 应以 gate.error 拒绝并给出加载错误：%+v", k, d)
		}
	}
	stopReq := Request{Kind: Stop, SessionID: "s1"}
	for i := 1; i <= 3; i++ {
		if d := Unloaded(root, stopReq, loadErr); d.Allow || d.Rule != "gate.stop" {
			t.Fatalf("第 %d 次结束应阻止：%+v", i, d)
		}
	}
	if d := Unloaded(root, stopReq, loadErr); !d.Allow {
		t.Fatalf("连续阻止 3 次后应放行：%+v", d)
	}
	b, err := os.ReadFile(filepath.Join(root, "docs", "progress.md"))
	if err != nil || !strings.Contains(string(b), "harness.lock：不是合法的 JSON") {
		t.Errorf("进度文件应记下加载错误：%s %v", b, err)
	}
	if d := Unloaded(root, stopReq, loadErr); d.Allow {
		t.Errorf("放行后计数应清零：%+v", d)
	}
}
