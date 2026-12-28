package app_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/metrics"
)

func TestLargeEventCapacity_AC_117_3_N1_AC_117_3_E1_AC_117_3_B1(t *testing.T) {
	t.Run("ten_thousand_paths_and_rotation", func(t *testing.T) {
		d := gateDir(t, true, activeTasks)
		const n = 10000
		now := time.Now().UTC()

		// 历史无明细旧事件
		legacy := `{"at":"` + now.Add(-2*time.Hour).Format(time.RFC3339) + `","trigger":"check","blocked":true,"rules":["lint.01"],"files":["internal/api/a.go"]}` + "\n"
		writeFile(t, d, metrics.EventsFile, legacy)

		// 构造含 10,000 条路径的单次拒绝事件（单行 > 1.5 MiB）
		paths := make([]string, n)
		denials := make([]metrics.Denial, n)
		for i := 0; i < n; i++ {
			p := fmt.Sprintf("internal/api/deep/generated/segment_%02d/item_%05d_%s.go", i%50, i, strings.Repeat("p", 64))
			paths[i] = p
			denials[i] = metrics.Denial{Rule: "gate.write", Cause: "outside_scope", Task: "T-001", Target: p, ScopeMatch: "outside", Approval: "unknown"}
		}
		bigEvent := metrics.Event{
			At:      now.Add(-time.Hour),
			Trigger: "gate:PreToolUse",
			Blocked: true,
			Rules:   []string{"gate.write"},
			Files:   paths,
			Denials: denials,
			Millis:  15,
			Tasks:   []string{"T-001"},
		}
		if err := metrics.Append(d, bigEvent); err != nil {
			t.Fatalf("写入万级路径大事件失败：%v", err)
		}
		stInfo, err := os.Stat(filepath.Join(d, filepath.FromSlash(metrics.EventsFile)))
		if err != nil || stInfo.Size() <= 1024*1024 {
			t.Fatalf("单行万级路径事件应超过 1 MiB，实际 %v (%d)", err, stInfo.Size())
		}

		// 轮转前：Read、stats 与 evolution 均可完整解析，大拒绝事件恒计为 1 次拦截
		beforeRead, err := metrics.Read(d, time.Time{})
		if err != nil || len(beforeRead) != 2 || len(beforeRead[1].Files) != n || len(beforeRead[1].Denials) != n {
			t.Fatalf("轮转前 Read 失败：err=%v len=%d", err, len(beforeRead))
		}
		rStats := runHarness(t, d, "stats")
		if rStats.Code != 0 || !strings.Contains(rStats.Stdout, "| gate.write | 1 |") || !strings.Contains(rStats.Stdout, "| lint.01 | 1 |") {
			t.Fatalf("轮转前 harness stats 失败或计数异常：%+v", rStats)
		}
		sumBefore, err := metrics.Summarize(d, 30, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		blocks := map[string]int{}
		for _, r := range sumBefore.Rules {
			blocks[r.Rule] = r.Blocks
		}
		if blocks["gate.write"] != 1 || blocks["lint.01"] != 1 {
			t.Fatalf("轮转前统计应将万级路径大事件计为 1 次拦截：%+v", blocks)
		}

		// 演进统计与模块统计同样读取事件日志，不得因默认行缓冲中断
		if rEvo := runHarness(t, d, "stats", "--evolution", "--format", "json"); rEvo.Code != 0 {
			t.Fatalf("轮转前 harness stats --evolution 失败：%+v", rEvo)
		}
		if rMod := runHarness(t, d, "stats", "--modules", "--format", "json"); rMod.Code != 0 {
			t.Fatalf("轮转前 harness stats --modules 失败：%+v", rMod)
		}

		// 填充至超过 10 MB 触发轮转，将大事件移入 events.1.jsonl，并在新 events.jsonl 追加普通事件
		pad := strings.Repeat(`{"at":"`+now.Add(-30*time.Minute).Format(time.RFC3339)+`","trigger":"check","blocked":false,"millis":1}`+"\n", metrics.MaxSize/60)
		f, err := os.OpenFile(filepath.Join(d, filepath.FromSlash(metrics.EventsFile)), os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.WriteString(pad); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		if err := metrics.Append(d, metrics.Event{At: now.Add(-time.Minute), Trigger: "check", Blocked: false}); err != nil {
			t.Fatalf("触发轮转追加失败：%v", err)
		}
		if _, err := os.Stat(filepath.Join(d, filepath.FromSlash(metrics.OldEventsFile))); err != nil {
			t.Fatalf("未生成轮转旧日志 %s：%v", metrics.OldEventsFile, err)
		}

		// 轮转后：Read、stats 与 evolution 仍完整解析新旧日志，万级路径大事件恒计为 1 次拦截
		afterRead, err := metrics.Read(d, time.Time{})
		if err != nil {
			t.Fatalf("轮转后 Read 失败：%v", err)
		}
		bigCount := 0
		for _, ev := range afterRead {
			if len(ev.Files) == n && len(ev.Denials) == n {
				bigCount++
			}
		}
		if bigCount != 1 {
			t.Fatalf("轮转后应完整读回 1 条万级路径大事件，实际 %d", bigCount)
		}
		rStatsAfter := runHarness(t, d, "stats")
		if rStatsAfter.Code != 0 || !strings.Contains(rStatsAfter.Stdout, "| gate.write | 1 |") || !strings.Contains(rStatsAfter.Stdout, "| lint.01 | 1 |") {
			t.Fatalf("轮转后 harness stats 失败或计数异常：%+v", rStatsAfter)
		}
		sumAfter, err := metrics.Summarize(d, 30, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		blocksAfter := map[string]int{}
		for _, r := range sumAfter.Rules {
			blocksAfter[r.Rule] = r.Blocks
		}
		if blocksAfter["gate.write"] != 1 || blocksAfter["lint.01"] != 1 {
			t.Fatalf("轮转后统计口径漂移（期望 gate.write=1, lint.01=1）：%+v", blocksAfter)
		}
		if rEvoAfter := runHarness(t, d, "stats", "--evolution", "--format", "json"); rEvoAfter.Code != 0 {
			t.Fatalf("轮转后 harness stats --evolution 失败：%+v", rEvoAfter)
		}
	})

	t.Run("oversized_or_unwritable_preserves_gate", func(t *testing.T) {
		// 1. 磁盘不可写：用普通文件占据 .harness 路径，验证放行与阻断结论及退出码均不变
		dUnwritable := gateDir(t, true, activeTasks)
		if err := os.RemoveAll(filepath.Join(dUnwritable, ".harness")); err != nil {
			t.Fatal(err)
		}
		writeFile(t, dUnwritable, ".harness", "not-a-directory")

		code, stdout, stderr := runGateRaw(t, dUnwritable, "codex", "PreToolUse", codexPatch(dUnwritable, "internal/api/a.go"))
		if code != 0 || strings.Contains(stdout, `"permissionDecision":"deny"`) || !strings.Contains(stderr, "无法写入事件日志") {
			t.Fatalf("不可写日志时范围内放行结论被改变：code=%d stdout=%s stderr=%s", code, stdout, stderr)
		}
		code, stdout, stderr = runGateRaw(t, dUnwritable, "codex", "PreToolUse", codexPatch(dUnwritable, "other/b.go"))
		if code != 0 || !strings.Contains(stdout, `"permissionDecision":"deny"`) || !strings.Contains(stderr, "[gate.write]") || !strings.Contains(stderr, "无法写入事件日志") {
			t.Fatalf("不可写日志时越界阻断结论被改变：code=%d stdout=%s stderr=%s", code, stdout, stderr)
		}

		// 2. 极端超出单事件硬上限（> 10 MiB）：构造超大路径列表触发容量拒写，门禁判定与退出码仍不变
		dHuge := gateDir(t, true, activeTasks)
		var patch strings.Builder
		patch.WriteString("*** Begin Patch\n")
		padName := strings.Repeat("x", 450)
		for i := 0; i < 25000; i++ {
			fmt.Fprintf(&patch, "*** Update File: other/%s_%06d.go\n", padName, i)
		}
		patch.WriteString("*** End Patch\n")
		in := map[string]any{
			"session_id": "s1",
			"cwd":        dHuge,
			"tool_name":  "apply_patch",
			"tool_input": map[string]any{"command": patch.String()},
		}
		code, stdout, stderr = runGateRaw(t, dHuge, "codex", "PreToolUse", in)
		if code != 0 || !strings.Contains(stdout, `"permissionDecision":"deny"`) || !strings.Contains(stderr, "[gate.write]") || !strings.Contains(stderr, "无法写入事件日志") {
			t.Fatalf("超限大事件落盘失败时门禁阻断结论异常：code=%d stdout=%s stderr=%s", code, stdout, stderr)
		}
		if _, err := os.Stat(filepath.Join(dHuge, filepath.FromSlash(metrics.EventsFile))); err == nil {
			if _, rerr := metrics.Read(dHuge, time.Time{}); rerr != nil {
				t.Fatalf("超限事件拒写后事件日志损坏：%v", rerr)
			}
		}
	})
}
