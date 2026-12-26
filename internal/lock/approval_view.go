package lock

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// ErrApprovalBusy 表示当前没有可供查询的一致视图。
var ErrApprovalBusy = errors.New("批准事务忙，请稍后重试；若写入中断，请由批准写入者恢复")

type ApprovalView struct {
	Current      *Lock
	TextsMissing bool
}

// ReadApprovalView 在已有写锁上尝试共享读取。查询不创建运行文件，也不接管恢复。
//
// harness:IF-099
func ReadApprovalView(root string, withTexts bool) (ApprovalView, error) {
	return readView(root, withTexts, oldBytes)
}

// 上级路径是普通文件时，子路径不可能存有事务。权限错误仍须阻断。
func noTransactionPath(err error) bool {
	return os.IsNotExist(err) || errors.Is(err, syscall.ENOTDIR)
}

func readView(root string, withTexts bool, read func(string) ([]byte, error)) (ApprovalView, error) {
	var empty ApprovalView
	dir := filepath.Join(root, approvalDir)
	path := filepath.Join(dir, "writer.lock")
	f, err := os.Open(path)
	if err == nil {
		defer f.Close()
		if err := acquire(f, false); err != nil {
			return empty, err
		}
	} else if !noTransactionPath(err) {
		return empty, err
	}
	stable := func() error {
		for _, name := range []string{"pending", "committed"} {
			if _, err := os.Lstat(filepath.Join(dir, name)); !noTransactionPath(err) {
				return fmt.Errorf("%s: %w", name, ErrApprovalBusy)
			}
		}
		info, err := os.Stat(path)
		if f == nil && noTransactionPath(err) {
			return nil
		}
		if err != nil || f == nil {
			return ErrApprovalBusy
		}
		held, err := f.Stat()
		if err != nil || !os.SameFile(info, held) {
			return ErrApprovalBusy
		}
		return nil
	}
	if err := stable(); err != nil {
		return empty, err
	}
	main, text := filepath.Join(root, File), filepath.Join(root, TextStoreFile)
	raw, err := read(main)
	if err != nil {
		return empty, err
	}
	current, parseErr := parseMain(main, raw)
	view := ApprovalView{Current: current}
	if parseErr == nil && withTexts && current.Version >= SlimVersion {
		body, err := read(text)
		if err != nil {
			return empty, err
		}
		texts, e := decodeTexts(text, body)
		if e != nil || body == nil {
			view.TextsMissing = true
		} else {
			for id, u := range current.Units {
				u.Text = texts[id]
				current.Units[id] = u
			}
		}
		if b, e := read(text); e != nil || !sameVersion(body, b) {
			return empty, ErrApprovalBusy
		}
	}
	if b, e := read(main); e != nil || !sameVersion(raw, b) {
		return empty, ErrApprovalBusy
	}
	if err := stable(); err != nil {
		return empty, err
	}
	if parseErr != nil {
		return empty, parseErr
	}
	return view, nil
}

func sameVersion(a, b []byte) bool { return (a == nil) == (b == nil) && bytes.Equal(a, b) }
