package lock

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestNormalizeHash_IF_005(t *testing.T) {
	a := "### FR-001 a  \r\n- Status: Active\n\n\n\nx\t\n\n"
	b := "### FR-001 a\n- Status: Active\n\nx"
	if Normalize(a) != b {
		t.Fatalf("normalize: %q", Normalize(a))
	}
	if Hash(a) != Hash(b) || !strings.HasPrefix(Hash(a), "sha256:") || Hash(a) == Hash(b+"y") {
		t.Fatal("hash")
	}
}

func TestReadWrite_IF_006(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, File)
	l, err := Read(p)
	if err != nil || l.Version != 1 || len(l.Items) != 0 || Exists(p) {
		t.Fatalf("missing file: %+v %v", l, err)
	}
	l.Items["FR-002"] = "sha256:b"
	l.Items["FR-001"] = "sha256:a"
	l.Legacy = append(l.Legacy, Approval{Artifact: "docs/PRD.md", Hash: "sha256:x", By: "dev", At: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)})
	if err := l.Write(p); err != nil {
		t.Fatal(err)
	}
	first, _ := os.ReadFile(p)
	got, err := Read(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.Write(p); err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(p)
	if !bytes.Equal(first, second) {
		t.Fatalf("not byte-stable:\n%s\n%s", first, second)
	}
	s := string(first)
	order := []string{`"approvals"`, `"artifact"`, `"at"`, `"by"`, `"hash"`, `"audit"`, `"items"`, `"FR-001"`, `"FR-002"`, `"version"`}
	last := -1
	for _, k := range order {
		i := strings.Index(s, k)
		if i <= last {
			t.Fatalf("key %s out of order:\n%s", k, s)
		}
		last = i
	}
	if !strings.HasSuffix(s, "}\n") {
		t.Fatal("trailing newline")
	}
}

func TestApproved_IF_006(t *testing.T) {
	l := New()
	l.Legacy = []Approval{{Artifact: "a", Hash: "h1"}, {Artifact: "a", Hash: "h2"}}
	if !l.Approved("a", "h2") || l.Approved("a", "h1") || l.Approved("b", "h2") {
		t.Fatal("approved")
	}
	if a := l.LastApproval("a"); a == nil || a.Hash != "h2" {
		t.Fatalf("最近一次批准：%+v", a)
	}
	if l.LastApproval("b") != nil {
		t.Fatal("没有批准记录时返回 nil")
	}
}

// 字段缺失的锁文件读出后各集合不为 nil；路径不可读或不可写时返回错误。
func TestReadEmptyFields_IF_006(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, File)
	os.WriteFile(p, []byte(`{"items": null, "legacy": null, "audit": null}`), 0o644)
	l, err := Read(p)
	if err != nil || l.Items == nil || l.Legacy == nil || l.Audit == nil {
		t.Fatalf("%v %+v", err, l)
	}
	if _, err := Read(dir); err == nil {
		t.Fatal("路径是目录时应返回错误")
	}
	if err := New().Write(filepath.Join(dir, "missing", File)); err == nil {
		t.Fatal("目录不存在时写入应返回错误")
	}
}

func TestReadMalformed_IF_006(t *testing.T) {
	p := filepath.Join(t.TempDir(), File)
	os.WriteFile(p, []byte("{"), 0o644)
	if _, err := Read(p); err == nil {
		t.Fatal("want error")
	}
}

// 第 2 版锁文件按单位记录批准：读写往返不变，第 1 版不写出 units。
func TestUnits_IF_006(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, File)
	if err := os.WriteFile(p, []byte(`{"version": 2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	l, err := Read(p)
	if err != nil || !l.ByUnit() || l.Units == nil {
		t.Fatalf("第 2 版应按单位记录：%v %+v", err, l)
	}
	at := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	l.Units["MOD-02"] = UnitApproval{Hash: "sha256:a", Text: "### MOD-02 app", By: "x", At: at, Upstream: map[string]string{"FR-002": "sha256:b"}}
	if err := l.Write(p); err != nil {
		t.Fatal(err)
	}
	again, err := Read(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := again.Units["MOD-02"]; got.Upstream["FR-002"] != "sha256:b" || !got.At.Equal(at) || got.Text != "### MOD-02 app" {
		t.Errorf("往返后不一致：%+v", got)
	}
	b, _ := New().Marshal()
	if !strings.Contains(string(b), `"version": 2`) || !New().ByUnit() || strings.Contains(string(b), "approvals") {
		t.Errorf("新建的锁文件应为第 2 版，且不写出按文件批准：%s", b)
	}
}

// Release 1 的 phase 字段读到时忽略，写出后消失；没有 version 的文件按第 1 版读取（AC-048-1）。
func TestPhaseDropped_IF_006(t *testing.T) {
	p := filepath.Join(t.TempDir(), File)
	os.WriteFile(p, []byte(`{"phase": "implementation", "items": {}}`), 0o644)
	l, err := Read(p)
	if err != nil || l.ByUnit() {
		t.Fatalf("应按第 1 版读取：%+v %v", l, err)
	}
	if err := l.Write(p); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); strings.Contains(string(b), "phase") || strings.Contains(string(b), "approvals") {
		t.Fatalf("写出后不应再有 phase 与空的按文件批准：%s", b)
	}
}

func TestDeps_IF_006(t *testing.T) {
	p := filepath.Join(t.TempDir(), File)
	l := New()
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	l.Deps = map[string]DepAudit{
		"go:github.com/x/y": {Exists: true, FirstPublished: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), OK: true, At: at},
		"vcpkg:fmt":         {Exists: true, OK: true, At: at},
		"npm:new":           {Exists: true, FirstPublished: at.AddDate(0, 0, -10), Reason: "首次发布于 10 天前", At: at},
	}
	if err := l.Write(p); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), `"vcpkg:fmt": {
      "at": "2026-12-02T10:00:00Z",
      "exists": true,
      "ok": true
    }`) {
		t.Fatalf("没有发布时间时不写 firstPublished，通过时不写 reason：\n%s", b)
	}
	got, err := Read(p)
	if err != nil || !reflect.DeepEqual(got.Deps, l.Deps) {
		t.Fatalf("读回：%+v %v", got.Deps, err)
	}
	if b2, _ := got.Marshal(); string(b2) != string(b) {
		t.Fatal("两次写出应一致")
	}
	if b, _ := New().Marshal(); strings.Contains(string(b), "deps") {
		t.Fatal("没有审计结果时不写 deps")
	}
}

func TestTextStore_IF_074(t *testing.T) {
	dir := t.TempDir()
	lockPath := filepath.Join(dir, File)
	textPath := filepath.Join(dir, filepath.FromSlash(TextStoreFile))

	// 文件不存在时 ReadTexts 返回空 map 与 nil error
	empty, err := ReadTexts(textPath)
	if err != nil || len(empty) != 0 {
		t.Fatalf("缺失快照应返回空 map：%v %v", empty, err)
	}

	// 构造含多个大单位正文的 v2 锁文件并对比 WriteV3 瘦身效果
	at := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	l := New()
	l.Items["FR-001"] = "sha256:aaa"
	body := strings.Repeat("- AC-001-1: 规范化验收标准与详细描述正文内容。\n", 40)
	for _, id := range []string{"FR-001", "FR-002", "T-001", "T-002"} {
		l.Units[id] = UnitApproval{
			Hash:     Hash(body + id),
			Text:     body + id,
			By:       "dev <dev@example.com>",
			At:       at,
			Upstream: map[string]string{"FR-001": "sha256:aaa"},
		}
	}
	v2Path := filepath.Join(dir, "v2.lock")
	if err := l.Write(v2Path); err != nil {
		t.Fatal(err)
	}
	v2Bytes, _ := os.ReadFile(v2Path)

	archived := map[string]bool{"T-001": true, "T-002": true}
	if err := l.WriteV3(lockPath, textPath, archived); err != nil {
		t.Fatalf("WriteV3 失败：%v", err)
	}
	// 不修改内存中 UnitApproval.Text
	if l.Units["T-001"].Text == "" || l.Units["FR-001"].Text == "" {
		t.Fatal("WriteV3 不应修改内存中的 UnitApproval.Text")
	}
	// 两次写出逐字节一致（确定性）
	firstLock, _ := os.ReadFile(lockPath)
	firstText, _ := os.ReadFile(textPath)
	if err := l.WriteV3(lockPath, textPath, archived); err != nil {
		t.Fatal(err)
	}
	secondLock, _ := os.ReadFile(lockPath)
	secondText, _ := os.ReadFile(textPath)
	if !bytes.Equal(firstLock, secondLock) || !bytes.Equal(firstText, secondText) {
		t.Fatal("WriteV3 两次写出应逐字节一致")
	}
	// 主锁文件为 version 3 且不包含 "text" 字段
	if strings.Contains(string(firstLock), `"text"`) {
		t.Fatalf("v3 主锁文件不应包含 text 字段：\n%s", firstLock)
	}
	// Read 兼容读取 v3
	got, err := Read(lockPath)
	if err != nil || got.Version != SlimVersion || !got.ByUnit() || len(got.Units) != 4 {
		t.Fatalf("Read v3 异常：%+v %v", got, err)
	}
	if got.Units["FR-001"].Text != "" || got.Units["FR-001"].Hash != l.Units["FR-001"].Hash {
		t.Fatalf("Read v3 不应内嵌正文且应保留 Hash：%+v", got.Units["FR-001"])
	}
	// ReadTexts 仅返回未归档的活跃单位正文
	texts, err := ReadTexts(textPath)
	if err != nil {
		t.Fatalf("ReadTexts 失败：%v", err)
	}
	if texts["FR-001"] != body+"FR-001" || texts["FR-002"] != body+"FR-002" {
		t.Fatalf("活跃单位正文不匹配：%v", texts)
	}
	if _, ok := texts["T-001"]; ok {
		t.Fatal("已归档任务 T-001 的正文应被裁剪")
	}
	// 总体积缩减超过 50%
	if len(firstLock)+len(firstText) >= len(v2Bytes)/2 {
		t.Fatalf("v3 主锁文件(%d)+正文快照(%d) 应小于 v2(%d) 的 50%%", len(firstLock), len(firstText), len(v2Bytes))
	}
	// 损坏快照返回非 nil error
	if err := os.WriteFile(textPath, []byte("not-gzip"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadTexts(textPath); err == nil {
		t.Fatal("损坏的 gzip 快照应返回错误")
	}
	// WriteTexts 传 nil map 与空锁 WriteV3 边界
	if err := WriteTexts(textPath, nil); err != nil {
		t.Fatal(err)
	}
	if gotNil, err := ReadTexts(textPath); err != nil || len(gotNil) != 0 {
		t.Fatalf("空快照读回异常：%v %v", gotNil, err)
	}
	var nilLock *Lock
	if err := nilLock.WriteV3(lockPath, textPath, nil); err == nil {
		t.Fatal("nil Lock WriteV3 应返回错误")
	}
	// ReadTexts 覆盖目录读失败、合法 gzip 内含非法 JSON 与 null JSON
	if _, err := ReadTexts(dir); err == nil {
		t.Fatal("目录路径应返回读取错误")
	}
	writeGZ := func(payload string) {
		var buf bytes.Buffer
		gw := gzip.NewWriter(&buf)
		_, _ = gw.Write([]byte(payload))
		_ = gw.Close()
		_ = os.WriteFile(textPath, buf.Bytes(), 0o644)
	}
	writeGZ("{bad-json")
	if _, err := ReadTexts(textPath); err == nil {
		t.Fatal("非法 JSON 应返回解析错误")
	}
	writeGZ("null")
	if gotNull, err := ReadTexts(textPath); err != nil || len(gotNull) != 0 {
		t.Fatalf("null JSON 应返回空 map：%v %v", gotNull, err)
	}
	// WriteV3 覆盖 nil Items/Audit/Upstream 及不可写目录
	sparse := &Lock{Units: map[string]UnitApproval{"FR-001": {Hash: "sha256:x", Text: "abc"}}}
	if err := sparse.WriteV3(lockPath, textPath, nil); err != nil {
		t.Fatalf("稀疏 Lock WriteV3 失败：%v", err)
	}
	if err := sparse.WriteV3(filepath.Join(dir, "missing", File), textPath, nil); err == nil {
		t.Fatal("不可写锁文件路径应返回错误")
	}
	if err := WriteTexts(filepath.Join(lockPath, "child.gz"), map[string]string{"a": "b"}); err == nil {
		t.Fatal("父路径为普通文件时 WriteTexts 应返回错误")
	}
}
