package lock

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

var ErrApprovalBusy = errors.New("批准事务忙，请稍后重试；若写入中断，请由批准写入者恢复")

type ApprovalView struct {
	Current      *Lock
	TextsMissing bool
}

func missing(e error) bool { return os.IsNotExist(e) || errors.Is(e, syscall.ENOTDIR) }
func marker(dir string, absent func(error) bool) string {
	for _, m := range markers {
		if _, e := os.Lstat(filepath.Join(dir, m)); !absent(e) {
			return m
		}
	}
	return ""
}
func readSingle(root, path string) ([]byte, error) {
	raw, e := oldBytes(path)
	if marker(filepath.Join(root, approvalDir), missing) != "" {
		return nil, ErrApprovalBusy
	}
	return raw, e
}
func sameVersion(a, b []byte) bool { return bytes.Equal(a, b) && (a == nil) == (b == nil) }

// harness:IF-099
func ReadApprovalView(root string, withTexts bool) (ApprovalView, error) {
	return readView(root, withTexts, oldBytes)
}
func readView(root string, withTexts bool, read func(string) ([]byte, error)) (ApprovalView, error) {
	var zero ApprovalView
	dir := filepath.Join(root, approvalDir)
	writer := filepath.Join(dir, "writer.lock")
	handle, e := os.Open(writer)
	if e == nil {
		defer handle.Close()
		if e = acquire(handle, false); e != nil {
			return zero, e
		}
	} else if !missing(e) {
		return zero, e
	}
	check := func() error {
		if m := marker(dir, missing); m != "" {
			return fmt.Errorf("%s: %w", m, ErrApprovalBusy)
		}
		onDisk, e := os.Stat(writer)
		if handle == nil && missing(e) {
			return nil
		}
		if handle != nil && e == nil {
			if held, e := handle.Stat(); e == nil && os.SameFile(onDisk, held) {
				return nil
			}
		}
		return ErrApprovalBusy
	}
	if e = check(); e != nil {
		return zero, e
	}
	path := filepath.Join(root, File)
	main, e := read(path)
	if e != nil {
		return zero, e
	}
	lock, parse := parseMain(path, main)
	view := ApprovalView{Current: lock}
	unchanged := func(name string, b []byte) bool { again, e := read(name); return e == nil && sameVersion(b, again) }
	if parse == nil && withTexts && lock.Version >= SlimVersion {
		store := filepath.Join(root, TextStoreFile)
		raw, e := read(store)
		if e != nil {
			return zero, e
		}
		texts, e := parseStore(store, raw)
		view.TextsMissing = e != nil || raw == nil
		if !view.TextsMissing {
			lock.attach(texts)
		}
		if !unchanged(store, raw) {
			return zero, ErrApprovalBusy
		}
	}
	if !unchanged(path, main) {
		return zero, ErrApprovalBusy
	}
	if e = check(); e != nil {
		return zero, e
	}
	if parse != nil {
		return zero, parse
	}
	return view, nil
}
