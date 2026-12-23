package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func archiveFixture(t *testing.T, withTodoInR1 bool) string {
	t.Helper()
	dir := t.TempDir()
	todoStatus := "Done"
	if withTodoInR1 {
		todoStatus = "Todo"
	}
	longDesc := strings.Repeat("详细验收说明与上下文记录，用于模拟真实多期迭代的任务正文内容。", 25)
	var taskBuf strings.Builder
	taskBuf.WriteString("# 任务列表\n\n- Status: Draft\n\n## Release 1\n\n")
	for i := 1; i <= 6; i++ {
		st := "Done"
		if i == 6 {
			st = todoStatus
		}
		fmt.Fprintf(&taskBuf, "### T-%03d 历史任务%d\n- Status: %s\n- Covers: FR-001\n- Design: MOD-01\n- Scope: internal/order/f%d.go\n- Depends:\n\n%s\n\n", i, i, st, i, longDesc)
	}
	taskBuf.WriteString("## Release 2\n\n### T-010 二期活跃任务\n- Status: Todo\n- Covers: FR-002\n- Design: MOD-01\n- Scope: internal/order/r2.go\n- Depends: T-001\n\n二期开发说明。\n")

	var progBuf strings.Builder
	progBuf.WriteString("# 进度记录\n\n")
	for i := 1; i <= 6; i++ {
		fmt.Fprintf(&progBuf, "### 2026-12-01 T-%03d\n- 结论：Done。完成历史任务 %d。\n- 遗留：无。\n\n", i, i)
	}
	progBuf.WriteString("### 2026-12-10 T-010\n- 结论：进行中。\n- 遗留：待完成。\n")

	files := map[string]string{
		"docs/PRD.md": `# PRD

- Status: Draft
- Current-Release: 1

## 2. 统一语言

| ID | 术语 | 代码名 | 定义 | 禁用别名 |
|---|---|---|---|---|
| TERM-001 | 订单 | Order | 交易记录 | |

## 3. 功能需求

### FR-001 一期下单
- Status: Active
- Release: 1
- Priority: P0

- AC-001-1: 创建订单。
  - AC-001-1/N1: 正常下单
  - AC-001-1/E1: 参数无效

### FR-002 二期扩展
- Status: Active
- Release: 2
- Priority: P1

- AC-002-1: 扩展订单。
  - AC-002-1/N1: 正常扩展
  - AC-002-1/E1: 异常

## 4. 非功能需求

不预留扩展。

### NFR-001 性能
- Status: Active
- Release: 1
- Type: Constraint
- Priority: P1

- AC-N001-1: 响应稳定。
  - AC-N001-1/N1: 正常
  - AC-N001-1/E1: 异常

## 8. 变更日志

| ID | 日期 | 动作 | 对象 | 说明 |
|---|---|---|---|---|
| CHG-001 | 2026-12-01 | 新增 | FR-001 | 初稿 |
`,
		"docs/architecture/overview.md": `# 架构总览

- Status: Draft

### MOD-01 order
- Status: Active
- Paths: internal/order/**
- Public: internal/order/order.go
- Depends:
- Interfaces:
- Covers: FR-001, FR-002, NFR-001
- Core: true
- Coverage: 80
`,
		"docs/tasks.md":    taskBuf.String(),
		"docs/progress.md": progBuf.String(),
	}
	for rel, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// 写入 v2 锁文件（内嵌所有单位完整正文），模拟真实升级前状态（无 Git 目录）。
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	lk := lock.New()
	lk.Items = s.LockItems()
	lk.Units = approval.Record(s, approval.Units(s), "human", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	if err := lk.Write(filepath.Join(dir, lock.File)); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestArchive_IF_075(t *testing.T) {
	dir := archiveFixture(t, false)
	if _, err := Archive(dir, ArchiveOptions{Release: 0}); err == nil {
		t.Fatal("Release <= 0 应报错")
	}
	dry, err := Archive(dir, ArchiveOptions{Release: 1, DryRun: true})
	if err != nil || len(dry.Tasks) != 6 || dry.ProgressCount != 6 {
		t.Fatalf("DryRun 结果异常：%v %+v", err, dry)
	}
	if _, err := os.Stat(filepath.Join(dir, "docs/tasks/archive/release-1.md")); !os.IsNotExist(err) {
		t.Fatal("DryRun 不应写出归档文件")
	}
}

func TestArchive_AC_075_1_N1(t *testing.T) {
	dir := archiveFixture(t, false)
	res, err := Archive(dir, ArchiveOptions{Release: 1})
	if err != nil {
		t.Fatalf("Archive 失败：%v", err)
	}
	if len(res.Tasks) != 6 || res.ProgressCount != 6 {
		t.Fatalf("归档数量异常：%+v", res)
	}
	if _, err := os.Stat(filepath.Join(dir, res.TaskArchiveFile)); err != nil {
		t.Fatalf("缺少任务归档文件：%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, res.ProgressArchiveFile)); err != nil {
		t.Fatalf("缺少进度归档文件：%v", err)
	}
	activeTasks, _ := os.ReadFile(filepath.Join(dir, "docs/tasks.md"))
	if strings.Contains(string(activeTasks), "### T-001 ") || !strings.Contains(string(activeTasks), "### T-010 ") {
		t.Fatalf("docs/tasks.md 应仅保留 T-010：\n%s", activeTasks)
	}
	rep, err := Check(dir, CheckOptions{Rules: []string{"prd", "arch.01", "arch.02", "arch.03", "arch.04", "trace", "task.01", "task.02", "task.03", "task.04", "doc"}})
	if err != nil || len(rep.Violations) > 0 {
		t.Fatalf("归档后检查应 0 违规：err=%v violations=%+v", err, rep.Violations)
	}
}

func TestArchive_AC_075_1_E1(t *testing.T) {
	dir := archiveFixture(t, false)
	if _, err := Archive(dir, ArchiveOptions{Release: 1}); err != nil {
		t.Fatal(err)
	}
	// 在活跃 docs/tasks.md 中复用已归档编号 T-001
	p := filepath.Join(dir, "docs/tasks.md")
	b, _ := os.ReadFile(p)
	dup := string(b) + "\n### T-001 复用已归档编号\n- Status: Todo\n- Covers: FR-002\n- Design: MOD-01\n- Scope: internal/order/dup.go\n- Depends:\n"
	if err := os.WriteFile(p, []byte(dup), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := Check(dir, CheckOptions{Rules: []string{"task.01"}})
	if err != nil || len(rep.Violations) == 0 || !strings.Contains(rep.Violations[0].Msg, "已归档") {
		t.Fatalf("复用已归档编号应触发 task.01 重复错误：err=%v violations=%+v", err, rep.Violations)
	}
}

func TestArchive_AC_075_1_E2(t *testing.T) {
	dir := archiveFixture(t, true)
	_, err := Archive(dir, ArchiveOptions{Release: 1})
	if err == nil || !strings.Contains(err.Error(), "T-006") {
		t.Fatalf("存在未完成任务时应拒绝并列出 T-006，实际：%v", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "docs/tasks/archive/release-1.md")); !os.IsNotExist(statErr) {
		t.Fatal("拒绝归档时不得改写磁盘")
	}
	// 传入 OnlyDone=true 时允许归档其余 5 条 Done 任务
	res, err := Archive(dir, ArchiveOptions{Release: 1, OnlyDone: true})
	if err != nil || len(res.Tasks) != 5 {
		t.Fatalf("OnlyDone 应归档 5 条已完成任务：err=%v res=%+v", err, res)
	}
}

func TestArchive_AC_075_1_B1(t *testing.T) {
	dir := archiveFixture(t, false)
	if _, err := Archive(dir, ArchiveOptions{Release: 1}); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(dir, "docs/tasks.md"))
	res, err := Archive(dir, ArchiveOptions{Release: 1})
	if err != nil || len(res.Tasks) != 0 {
		t.Fatalf("无匹配已完成任务时应返回空结果：err=%v res=%+v", err, res)
	}
	after, _ := os.ReadFile(filepath.Join(dir, "docs/tasks.md"))
	if string(before) != string(after) {
		t.Fatal("无匹配任务时不应改写 docs/tasks.md")
	}
}

func TestArchive_AC_075_2_N1(t *testing.T) {
	dir := archiveFixture(t, false)
	if err := Lock(dir); err != nil {
		t.Fatalf("Lock 迁移 v3 失败：%v", err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, lock.File))
	if !strings.Contains(string(raw), `"version": 3`) || strings.Contains(string(raw), `"text":`) {
		t.Fatalf("Lock 后应升级为 version: 3 且不含 units.*.text：\n%s", raw)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(lock.TextStoreFile))); err != nil {
		t.Fatalf("应生成 %s：%v", lock.TextStoreFile, err)
	}
	// 修改 FR-001 并登记 CHG 后 Approve 仍应准确展示逐行差异
	defEdit(t, dir, "docs/PRD.md", "创建订单。", "创建并校验订单。")
	defEdit(t, dir, "docs/PRD.md", "| CHG-001 | 2026-12-01 | 新增 | FR-001 | 初稿 |", "| CHG-001 | 2026-12-01 | 新增 | FR-001 | 初稿 |\n| CHG-002 | 2026-12-02 | 修改 | FR-001 | 校验 |")
	term := &defTerm{interactive: true, confirm: false, identity: "human"}
	_ = Approve(dir, "FR-001", term)
	if !strings.Contains(term.prompt, "- - AC-001-1: 创建订单。") || !strings.Contains(term.prompt, "+ - AC-001-1: 创建并校验订单。") {
		t.Fatalf("v3 锁文件 Approve 应准确展示逐行差异：\n%s", term.prompt)
	}
}

func TestArchive_AC_075_2_N2(t *testing.T) {
	dir := archiveFixture(t, false)
	v2Info, err := os.Stat(filepath.Join(dir, lock.File))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Archive(dir, ArchiveOptions{Release: 1}); err != nil {
		t.Fatal(err)
	}
	texts, err := lock.ReadTexts(filepath.Join(dir, filepath.FromSlash(lock.TextStoreFile)))
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 6; i++ {
		id := fmt.Sprintf("T-%03d", i)
		if _, leaked := texts[id]; leaked {
			t.Errorf("已归档任务 %s 不应保留在正文快照中", id)
		}
	}
	v3Info, err := os.Stat(filepath.Join(dir, lock.File))
	if err != nil {
		t.Fatal(err)
	}
	gzInfo, err := os.Stat(filepath.Join(dir, filepath.FromSlash(lock.TextStoreFile)))
	if err != nil {
		t.Fatal(err)
	}
	if (v3Info.Size() + gzInfo.Size()) >= v2Info.Size()/2 {
		t.Fatalf("总大小应较 v2 缩减超过 50%%：v2=%d, v3=%d, gz=%d", v2Info.Size(), v3Info.Size(), gzInfo.Size())
	}
}

func TestArchive_AC_075_2_B1(t *testing.T) {
	dir := archiveFixture(t, false)
	if err := Lock(dir); err != nil {
		t.Fatal(err)
	}
	// 损坏 .harness/approved-texts.json.gz
	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(lock.TextStoreFile)), []byte("corrupt-gz"), 0o644); err != nil {
		t.Fatal(err)
	}
	// 普通检查正常通过
	rep, err := Check(dir, CheckOptions{Rules: []string{"prd", "approve"}})
	if err != nil || len(rep.Violations) > 0 {
		t.Fatalf("快照损坏时普通检查应正常通过：err=%v v=%+v", err, rep.Violations)
	}
	// 修改 FR-001 并登记 CHG 后 Approve 优雅降级提示缺少旧文本基线而不崩溃
	defEdit(t, dir, "docs/PRD.md", "创建订单。", "损坏快照降级测试。")
	defEdit(t, dir, "docs/PRD.md", "| CHG-001 | 2026-12-01 | 新增 | FR-001 | 初稿 |", "| CHG-001 | 2026-12-01 | 新增 | FR-001 | 初稿 |\n| CHG-002 | 2026-12-02 | 修改 | FR-001 | 降级 |")
	term := &defTerm{interactive: true, confirm: false, identity: "human"}
	_ = Approve(dir, "FR-001", term)
	if !strings.Contains(term.prompt, "缺少旧文本基线") {
		t.Fatalf("快照损坏时 Approve 应给出降级提示：\n%s", term.prompt)
	}
}

func TestArchive_AC_075_2_B2(t *testing.T) {
	// 无 Git 目录（archiveFixture 未执行 git init）中 v3 读写、归档与差异展示均正常工作
	dir := archiveFixture(t, false)
	if _, err := os.Stat(filepath.Join(dir, ".git")); !os.IsNotExist(err) {
		t.Fatal("夹具不应含 .git 目录")
	}
	if _, err := Archive(dir, ArchiveOptions{Release: 1}); err != nil {
		t.Fatalf("无 Git 目录 Archive 失败：%v", err)
	}
	defEdit(t, dir, "docs/PRD.md", "扩展订单。", "无 Git 差异验证。")
	defEdit(t, dir, "docs/PRD.md", "| CHG-001 | 2026-12-01 | 新增 | FR-001 | 初稿 |", "| CHG-001 | 2026-12-01 | 新增 | FR-001 | 初稿 |\n| CHG-002 | 2026-12-02 | 修改 | FR-002 | 无Git验证 |")
	term := &defTerm{interactive: true, confirm: false, identity: "human"}
	_ = Approve(dir, "FR-002", term)
	if !strings.Contains(term.prompt, "- - AC-002-1: 扩展订单。") || !strings.Contains(term.prompt, "+ - AC-002-1: 无 Git 差异验证。") {
		t.Fatalf("无 Git 目录下 v3 差异展示异常：\n%s", term.prompt)
	}
}

func TestArchiveAtomic_IF_075(t *testing.T) {
	for _, fault := range []string{"docs/progress/archive/release-1.md", ".harness/session/approval/next-1"} {
		dir := archiveFixture(t, false)
		if e := Lock(dir); e != nil {
			t.Fatal(e)
		}
		before := pair(t, dir)
		tasks := filepath.Join(dir, "docs/tasks.md")
		progress := filepath.Join(dir, "docs/progress.md")
		a, _ := os.ReadFile(tasks)
		b, _ := os.ReadFile(progress)
		if e := os.MkdirAll(filepath.Join(dir, fault), 0700); e != nil {
			t.Fatal(e)
		}
		if _, e := Archive(dir, ArchiveOptions{Release: 1}); e == nil {
			t.Errorf("accepted %s", fault)
		}
		c, _ := os.ReadFile(tasks)
		d, _ := os.ReadFile(progress)
		if pair(t, dir) != before || string(c) != string(a) || string(d) != string(b) || lock.Exists(filepath.Join(dir, "docs/tasks/archive/release-1.md")) {
			t.Errorf("partial archive: %s", fault)
		}
	}
}

func TestArchiveKeepsApproval_IF_075(t *testing.T) {
	dir := archiveFixture(t, false)
	before, e := lock.ReadApprovalView(dir, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e := Archive(dir, ArchiveOptions{Release: 1}); e != nil {
		t.Fatal(e)
	}
	after, e := lock.ReadApprovalView(dir, true)
	if e != nil {
		t.Fatal(e)
	}
	old, cur := before.Current.Units["T-001"], after.Current.Units["T-001"]
	if old.Hash == "" || cur.Hash != old.Hash || cur.By != old.By || cur.At != old.At || cur.Text != "" || after.Current.Units["T-010"].Text == "" {
		t.Fatal("metadata or active text lost")
	}
}
