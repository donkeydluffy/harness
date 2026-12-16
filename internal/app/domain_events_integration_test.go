package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func evtBaseFiles(extra map[string]string) map[string]string {
	files := map[string]string{
		"go.mod": "module evtdemo\n\ngo 1.21\n",
		"docs/PRD.md": "# PRD\n\n- Status: Draft\n- Current-Release: 1\n\n" +
			"## 2. 统一语言\n\n| ID | 术语 | 代码名 | 定义 | 禁用别名 |\n|---|---|---|---|---|\n| TERM-001 | 订单 | Order | 交易单 | |\n\n" +
			"## 3. 功能需求\n\n### FR-001 下单与通知\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 下单并异步通知。\n  - AC-001-1/N1: 正常\n  - AC-001-1/E1: 异常\n\n" +
			"## 4. 非功能需求\n\n不预留扩展。\n\n### NFR-001 离线运行\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P0\n\n- AC-N001-1: 离线可运行。\n  - AC-N001-1/N1: 正常\n  - AC-N001-1/E1: 断网\n\n" +
			"## 8. 变更日志\n\n| ID | 日期 | 动作 | 对象 | 说明 |\n|---|---|---|---|---|\n| CHG-001 | 2026-12-15 | 新增 | FR-001 | 初稿 |\n",
		"docs/architecture/overview.md": "# 架构总览\n\n- Status: Draft\n\n" +
			"### MOD-01 order\n- Status: Active\n- Paths: internal/order/**\n- Public: internal/order/order.go\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001, NFR-001\n- Owner: @alice\n- Core: false\n- Coverage: 80\n\n" +
			"### MOD-02 notify\n- Status: Active\n- Paths: internal/notify/**\n- Public: internal/notify/notify.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Owner: @bob\n- Core: false\n- Coverage: 80\n\n" +
			"### MOD-03 analytics\n- Status: Active\n- Paths: internal/analytics/**\n- Public: internal/analytics/analytics.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Owner: @carol\n- Core: false\n- Coverage: 80\n",
		"docs/architecture/modules/MOD-01-order.md": "# MOD-01\n\n- Status: Draft\n\n### IF-001 CreateOrder\n- Module: MOD-01\n- Covers: FR-001\n\n```go\n// IF-001\nfunc CreateOrder(id string) error\n```\n",
		"docs/architecture/events.md": "# 领域事件\n\n- Status: Draft\n\n" +
			"### EVT-01 OrderCreated\n- Status: Active\n- Publisher: MOD-01\n- Subscribers: MOD-02, MOD-03\n- Covers: FR-001\n- Domain: Order\n- Channel: order.created\n- Delivery: at-least-once\n\n```go\n// EVT-01\ntype OrderCreated struct {\n\tOrderID string\n\tAmount  int64\n}\n```\n",
		"docs/architecture/flows.md":      "# 调用流程\n\n- Status: Draft\n\n### FLOW-01 下单与异步扇出\n- Covers: FR-001\n- Steps: MOD-01 -> IF-001, MOD-01 => EVT-01, EVT-01 => MOD-02, EVT-01 => MOD-03\n",
		"internal/order/order.go":         "package order\n\n// harness:IF-001\nfunc CreateOrder(id string) error { return nil }\n\n// harness:EVT-01\ntype OrderCreated struct {\n\tOrderID string\n\tAmount  int64\n}\n",
		"internal/notify/notify.go":       "package notify\n",
		"internal/analytics/analytics.go": "package analytics\n",
	}
	for k, v := range extra {
		if v == "" {
			delete(files, k)
		} else {
			files[k] = v
		}
	}
	return files
}

func checkJSONWithWarnings(t *testing.T, dir string, args ...string) (vs, ws []violation, code int) {
	t.Helper()
	r := runHarness(t, dir, append(append([]string{"check"}, args...), "--json")...)
	if r.Code == 2 {
		t.Fatalf("内部错误：%s", r.Stderr)
	}
	var rep struct {
		Violations []violation `json:"violations"`
		Warnings   []violation `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(r.Stdout), &rep); err != nil {
		t.Fatalf("输出不是 JSON：%v\n%s", err, r.Stdout)
	}
	return rep.Violations, rep.Warnings, r.Code
}

// ---- AC-072-1 领域事件文档、追溯、批准与孤儿告警 ----

func TestDomainEvents_AC_072_1_N1_AC_072_1_N2(t *testing.T) {
	// N1: 合法 events.md 通过 arch/trace/evt，纳入 trace 覆盖矩阵与单位批准，pre-commit 覆盖 evt.01~03。
	dir := writeTree(t, evtBaseFiles(nil))
	wantPass(t, checkJSON(t, dir, "arch", "trace", "evt.01", "evt.02", "evt.03"))

	tr := runHarness(t, dir, "trace", "--format", "json")
	if tr.Code != 0 || !strings.Contains(tr.Stdout, `"EVT-01"`) {
		t.Fatalf("harness trace 应纳入 EVT-01：%d %s%s", tr.Code, tr.Stdout, tr.Stderr)
	}
	mustApprove(t, dir, "docs/PRD.md", "docs/architecture/overview.md", "docs/architecture/modules/MOD-01-order.md", "docs/architecture/flows.md", "docs/architecture/events.md")
	units := unitRecords(t, dir)
	if units["EVT-01"] == nil || units["docs/architecture/events.md#正文"] == nil {
		t.Fatalf("批准锁文件应包含 EVT-01 与 events.md 正文：%v", units)
	}
	// Stage 2 暂存 events.md 时 pre-commit 应执行 evt.01~evt.03 并检出违规。
	gitExec(t, dir, "init")
	gitExec(t, dir, "add", ".")
	gitExec(t, dir, "commit", "-m", "init")
	writeFile(t, dir, "docs/architecture/events.md", strings.Replace(readFile(t, dir, "docs/architecture/events.md"), "Publisher: MOD-01", "Publisher: MOD-99", 1))
	gitExec(t, dir, "add", "docs/architecture/events.md")
	wantViolation(t, checkJSON(t, dir, "pre-commit"), "evt.01", "MOD-99")

	// N2: 无 events.md 且无异步流的项目，全部事件规则静默通过（0 违规 0 告警），snapshot 不生成 events.txt。
	noEvt := writeTree(t, evtBaseFiles(map[string]string{
		"docs/architecture/events.md": "",
		"docs/architecture/flows.md":  "# 调用流程\n\n- Status: Draft\n\n### FLOW-01 同步下单\n- Covers: FR-001\n- Steps: MOD-01 -> IF-001\n",
		"internal/order/order.go":     "package order\n\n// harness:IF-001\nfunc CreateOrder(id string) error { return nil }\n",
	}))
	vs, ws, code := checkJSONWithWarnings(t, noEvt, "evt")
	if code != 0 || len(vs) != 0 || len(ws) != 0 {
		t.Fatalf("无事件项目应静默通过（0 违规 0 告警）：code=%d vs=%+v ws=%+v", code, vs, ws)
	}
	if r := runHarness(t, noEvt, "snapshot"); r.Code != 0 {
		t.Fatalf("无事件项目 snapshot 失败：%s%s", r.Stdout, r.Stderr)
	}
	if _, err := os.Stat(filepath.Join(noEvt, "docs/architecture/events.txt")); !os.IsNotExist(err) {
		t.Fatalf("无事件项目 snapshot 不应生成 docs/architecture/events.txt")
	}
}

func TestDomainEvents_AC_072_1_E1_AC_072_1_E2_AC_072_1_B1(t *testing.T) {
	// E1: Publisher / Subscribers 引用不存在模块。
	badMod := writeTree(t, evtBaseFiles(map[string]string{
		"docs/architecture/events.md": "# 领域事件\n\n- Status: Draft\n\n### EVT-01 BadRef\n- Status: Active\n- Publisher: MOD-99\n- Subscribers: MOD-88\n- Covers: FR-001\n\n```go\n// EVT-01\ntype BadRef struct{}\n```\n",
	}))
	wantViolation(t, checkJSON(t, badMod, "evt.01"), "evt.01", "Publisher", "MOD-99")
	wantViolation(t, checkJSON(t, badMod, "evt.01"), "evt.01", "Subscribers", "MOD-88")

	// E2: 缺少 // EVT-01 签名代码块与 Covers 为空。
	badBody := writeTree(t, evtBaseFiles(map[string]string{
		"docs/architecture/events.md": "# 领域事件\n\n- Status: Draft\n\n### EVT-01 MissingBlock\n- Status: Active\n- Publisher: MOD-01\n- Subscribers: MOD-02\n- Covers:\n",
	}))
	c := checkJSON(t, badBody, "evt.01")
	wantViolation(t, c, "evt.01", "Covers")
	wantViolation(t, c, "evt.01", "// EVT-01")

	// B1: Subscribers 为空且未标 External 时发出孤儿告警，退出码仍为 0。
	orphan := writeTree(t, evtBaseFiles(map[string]string{
		"docs/architecture/events.md": "# 领域事件\n\n- Status: Draft\n\n### EVT-01 OrphanEvt\n- Status: Active\n- Publisher: MOD-01\n- Subscribers:\n- Covers: FR-001\n\n```go\n// EVT-01\ntype OrphanEvt struct{}\n```\n",
		"docs/architecture/flows.md":  "# 调用流程\n\n- Status: Draft\n\n### FLOW-01 仅发布\n- Covers: FR-001\n- Steps: MOD-01 => EVT-01\n",
	}))
	vs, ws, code := checkJSONWithWarnings(t, orphan, "evt.01")
	if code != 0 || len(vs) != 0 || len(ws) != 1 || ws[0].Rule != "evt.01" || !strings.Contains(ws[0].Msg, "孤儿") {
		t.Fatalf("孤儿事件应仅告警且退出码 0：code=%d vs=%+v ws=%+v", code, vs, ws)
	}
}

// ---- AC-072-2 异步流声明一致性与扇出 ----

func TestDomainEvents_AC_072_2_N1_AC_072_2_B1_AC_072_2_E1_AC_072_2_E2(t *testing.T) {
	// N1 + B1: 同步/异步混合流程 + 一对多扇出，且 MOD-01 不静态 Depends MOD-02/MOD-03。
	dir := writeTree(t, evtBaseFiles(nil))
	wantPass(t, checkJSON(t, dir, "arch.01", "arch.03", "evt.01", "evt.02"))

	// E1: 未声明的发布方 MOD-02 => EVT-01。
	badPub := writeTree(t, evtBaseFiles(map[string]string{
		"docs/architecture/flows.md": "# 调用流程\n\n- Status: Draft\n\n### FLOW-01 非法发布\n- Covers: FR-001\n- Steps: MOD-01 -> IF-001, MOD-02 => EVT-01\n",
	}))
	wantViolation(t, checkJSON(t, badPub, "evt.02"), "evt.02", "FLOW-01", "2", "MOD-02", "Publisher")

	// E2: 未声明的订阅方 EVT-01 => MOD-03（当 Subscribers 仅含 MOD-02）。
	badSub := writeTree(t, evtBaseFiles(map[string]string{
		"docs/architecture/events.md": "# 领域事件\n\n- Status: Draft\n\n### EVT-01 OrderCreated\n- Status: Active\n- Publisher: MOD-01\n- Subscribers: MOD-02\n- Covers: FR-001\n\n```go\n// EVT-01\ntype OrderCreated struct{ OrderID string }\n```\n",
		"docs/architecture/flows.md":  "# 调用流程\n\n- Status: Draft\n\n### FLOW-01 非法订阅\n- Covers: FR-001\n- Steps: MOD-01 => EVT-01, EVT-01 => MOD-03\n",
	}))
	wantViolation(t, checkJSON(t, badSub, "evt.02"), "evt.02", "FLOW-01", "2", "MOD-03", "Subscribers")
}

// ---- AC-072-3 跨事件异步逻辑环检测与 ADR 豁免 ----

func TestDomainEvents_AC_072_3_N1_AC_072_3_E1_AC_072_3_B1(t *testing.T) {
	// N1: 无环通过。
	wantPass(t, checkJSON(t, writeTree(t, evtBaseFiles(nil)), "evt.03"))

	// E1: MOD-01 => EVT-01 => MOD-02 => EVT-02 => MOD-01 无豁免失败并列出完整路径。
	cycleEvents := "# 领域事件\n\n- Status: Draft\n\n" +
		"### EVT-01 OrderCreated\n- Status: Active\n- Publisher: MOD-01\n- Subscribers: MOD-02\n- Covers: FR-001\n\n```go\n// EVT-01\ntype OrderCreated struct{ OrderID string }\n```\n\n" +
		"### EVT-02 NotifyFailed\n- Status: Active\n- Publisher: MOD-02\n- Subscribers: MOD-01\n- Covers: FR-001\n\n```go\n// EVT-02\ntype NotifyFailed struct{ OrderID string }\n```\n"
	cycDir := writeTree(t, evtBaseFiles(map[string]string{
		"docs/architecture/events.md": cycleEvents,
		"docs/architecture/flows.md":  "# 调用流程\n\n- Status: Draft\n\n### FLOW-01 环流\n- Covers: FR-001\n- Steps: MOD-01 => EVT-01, EVT-01 => MOD-02, MOD-02 => EVT-02, EVT-02 => MOD-01\n",
	}))
	wantViolation(t, checkJSON(t, cycDir, "evt.03"), "evt.03", "MOD-01", "EVT-01", "MOD-02", "EVT-02")

	// B1: 环上事件声明 Exempt-Cycle 指向有效已批准 ADR 时通过；未批准 ADR 仍拒绝。
	exemptEvents := strings.Replace(cycleEvents, "- Covers: FR-001\n\n```go\n// EVT-02", "- Covers: FR-001\n- Exempt-Cycle: ADR-001\n\n```go\n// EVT-02", 1)
	adrDoc := "# ADR-001 异步补偿终止条件\n\n- Status: Accepted\n- Relates: FR-001, MOD-01, MOD-02\n\n## 背景\n重试补偿。\n\n## 决策\n以幂等键与最大重试次数保证终止。\n\n## 后果\n避免死循环。\n"
	exDir := writeTree(t, evtBaseFiles(map[string]string{
		"docs/architecture/events.md": exemptEvents,
		"docs/architecture/flows.md":  "# 调用流程\n\n- Status: Draft\n\n### FLOW-01 补偿环流\n- Covers: FR-001\n- Steps: MOD-01 => EVT-01, EVT-01 => MOD-02, MOD-02 => EVT-02, EVT-02 => MOD-01\n",
		"docs/adr/ADR-001-cycle.md":   adrDoc,
	}))
	mustApprove(t, exDir, "docs/PRD.md", "docs/architecture/overview.md", "docs/architecture/modules/MOD-01-order.md")
	// 尚未批准 ADR-001 时 evt.03 仍须拒绝。
	wantViolation(t, checkJSON(t, exDir, "evt.03"), "evt.03", "MOD-01", "EVT-01", "MOD-02", "EVT-02")
	// 批准 ADR-001 后 evt.03 通过。
	mustApprove(t, exDir, "ADR-001")
	wantPass(t, checkJSON(t, exDir, "evt.03"))
}

// ---- AC-072-4 源码锚点、独立快照、契约演进保护与计划中/未来版本豁免 ----

func TestDomainEvents_AC_072_4_N1_AC_072_4_E1_AC_072_4_E2_AC_072_4_B1(t *testing.T) {
	// N1: snapshot 写出独立 events.txt 且不污染 interfaces.txt，if.* 与 evt.* 全部 0 违规。
	dir := writeTree(t, evtBaseFiles(nil))
	if r := runHarness(t, dir, "snapshot"); r.Code != 0 {
		t.Fatalf("snapshot 失败：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	ifTxt := readFile(t, dir, "docs/architecture/interfaces.txt")
	evtTxt := readFile(t, dir, "docs/architecture/events.txt")
	if strings.Contains(ifTxt, "EVT-01") || !strings.Contains(ifTxt, "IF-001\nfunc CreateOrder") {
		t.Fatalf("interfaces.txt 应隔离 EVT-01 且保留 IF-001：\n%s", ifTxt)
	}
	if !strings.Contains(evtTxt, "EVT-01\ntype OrderCreated struct { OrderID string; Amount int64 }") || strings.Contains(evtTxt, "IF-001") {
		t.Fatalf("events.txt 内容不符：\n%s", evtTxt)
	}
	wantPass(t, checkJSON(t, dir, "if.01", "if.02", "if.03", "evt.01", "evt.04"))

	// N1 多语言验证：TypeScript // harness:EVT-01 经 harness snapshot 写入 events.txt 并通过 evt.04。
	tsDir := writeTree(t, evtBaseFiles(map[string]string{
		"harness.json":                              `{"languages":["typescript"]}` + "\n",
		"go.mod":                                    "",
		"internal/order/order.go":                   "",
		"internal/notify/notify.go":                 "",
		"internal/analytics/analytics.go":           "",
		"internal/order/order.ts":                   "// harness:EVT-01\nexport interface OrderCreated {\n  orderId: string;\n  amount: number;\n}\n",
		"docs/architecture/events.md":               "# 领域事件\n\n- Status: Draft\n\n### EVT-01 OrderCreated\n- Status: Active\n- Publisher: MOD-01\n- Subscribers: MOD-02\n- Covers: FR-001\n\n```ts\n// EVT-01\nexport interface OrderCreated {\n  orderId: string;\n  amount: number;\n}\n```\n",
		"docs/architecture/modules/MOD-01-order.md": "",
		"docs/architecture/overview.md":             strings.Replace(evtBaseFiles(nil)["docs/architecture/overview.md"], "- Interfaces: IF-001", "- Interfaces:", 1),
	}))
	if r := runHarness(t, tsDir, "snapshot"); r.Code != 0 {
		t.Fatalf("TS snapshot 失败：%s%s", r.Stdout, r.Stderr)
	}
	if tsEvt := readFile(t, tsDir, "docs/architecture/events.txt"); !strings.Contains(tsEvt, "orderId: string;") {
		t.Fatalf("TS events.txt 应含字段定义：\n%s", tsEvt)
	}
	wantPass(t, checkJSON(t, tsDir, "evt.04"))

	// E1: 锁定后修改 EVT-01 Payload 且无 Breaking: CHG → evt.05 失败并列出受影响订阅方与 Owner，if.04 不重复误报。
	if r := runHarness(t, dir, "lock"); r.Code != 0 {
		t.Fatalf("lock 失败：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	mutOrder := "package order\n\n// harness:IF-001\nfunc CreateOrder(id string) error { return nil }\n\n// harness:EVT-01\ntype OrderCreated struct {\n\tOrderID  string\n\tCurrency string\n}\n"
	writeFile(t, dir, "internal/order/order.go", mutOrder)
	writeFile(t, dir, "docs/architecture/events.md", strings.Replace(readFile(t, dir, "docs/architecture/events.md"), "Amount  int64", "Currency string", 1))
	if r := runHarness(t, dir, "snapshot"); r.Code != 0 {
		t.Fatalf("更新 snapshot 失败：%s%s", r.Stdout, r.Stderr)
	}
	wantPass(t, checkJSON(t, dir, "if.04")) // if.04 与 evt.05 严格隔离
	wantViolation(t, checkJSON(t, dir, "evt.05"), "evt.05", "EVT-01", "MOD-02", "@bob", "MOD-03", "@carol")
	// 登记 Breaking: CHG 后 evt.05 通过。
	writeFile(t, dir, "docs/PRD.md", readFile(t, dir, "docs/PRD.md")+"| CHG-002 | 2026-12-16 | 修改 | EVT-01 | Breaking: 变更金额字段为币种 |\n")
	wantPass(t, checkJSON(t, dir, "evt.04", "evt.05"))

	// E2: 缺失源码锚点或设计签名漂移时 evt.04 失败。
	missDir := writeTree(t, evtBaseFiles(map[string]string{
		"internal/order/order.go": "package order\n\n// harness:IF-001\nfunc CreateOrder(id string) error { return nil }\n",
	}))
	wantViolation(t, checkJSON(t, missDir, "evt.04"), "evt.04", "EVT-01", "锚点")

	driftDir := writeTree(t, evtBaseFiles(nil))
	if r := runHarness(t, driftDir, "snapshot"); r.Code != 0 {
		t.Fatalf("snapshot 失败：%s%s", r.Stdout, r.Stderr)
	}
	writeFile(t, driftDir, "docs/architecture/events.md", strings.Replace(readFile(t, driftDir, "docs/architecture/events.md"), "Amount  int64", "Price   int64", 1))
	wantViolation(t, checkJSON(t, driftDir, "evt.04"), "evt.04", "EVT-01", "签名")

	// B1: 未来版本（Release > Current-Release）与 Todo 计划中的 EVT-n 跳过 evt.04 源码锚点检查。
	planDir := writeTree(t, evtBaseFiles(map[string]string{
		"docs/PRD.md": readFile(t, dir, "docs/PRD.md") + "\n### FR-002 未来事件\n- Status: Active\n- Release: 2\n- Priority: P2\n",
		"docs/architecture/events.md": readFile(t, driftDir, "docs/architecture/events.md") +
			"\n### EVT-02 FutureEvt\n- Status: Active\n- Publisher: MOD-01\n- Subscribers: MOD-02\n- Covers: FR-002\n\n```go\n// EVT-02\ntype FutureEvt struct{ ID string }\n```\n\n" +
			"### EVT-03 PlannedEvt\n- Status: Active\n- Publisher: MOD-01\n- Subscribers: MOD-02\n- Covers: FR-001\n\n```go\n// EVT-03\ntype PlannedEvt struct{ ID string }\n```\n",
		"docs/tasks.md": "# 任务\n\n### T-001 计划中事件\n- Status: Todo\n- Covers: FR-001\n- Design: MOD-01, EVT-03\n- Scope: internal/order/**\n",
	}))
	// 修正 EVT-01 的设计签名与代码一致，仅 EVT-02（未来版本）和 EVT-03（Todo 计划中）无锚点。
	writeFile(t, planDir, "docs/architecture/events.md", strings.Replace(readFile(t, planDir, "docs/architecture/events.md"), "Price   int64", "Amount  int64", 1))
	if r := runHarness(t, planDir, "snapshot"); r.Code != 0 {
		t.Fatalf("planDir snapshot 失败：%s%s", r.Stdout, r.Stderr)
	}
	wantPass(t, checkJSON(t, planDir, "evt.04"))
}
