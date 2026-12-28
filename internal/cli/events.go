package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/gate"
	"github.com/donkeydluffy/harness/internal/metrics"
	"github.com/donkeydluffy/harness/internal/rules/engine"
)

// recordCheck 把一次检查的结果追加到事件日志（IF-044，AC-028-2，ADR-024）：违规的规则编号与文件，不含告警。
func recordCheck(root, trigger string, rep engine.Report, start time.Time, stderr io.Writer) {
	var details []metrics.Denial
	rules, files := map[string]bool{}, map[string]bool{}
	for _, v := range rep.Violations {
		rules[v.Rule] = true
		if !v.Warn && (v.Rule == "lint.01" || v.Rule == "task.08") {
			for _, task := range strings.Split(v.Task, ",") {
				details = append(details, metrics.Denial{Rule: v.Rule, Cause: v.Cause, Task: task, Target: v.File})
			}
		}
		if v.File != "" {
			files[v.File] = true
		}
	}
	record(root, metrics.Event{Denials: details, Trigger: trigger, Blocked: len(rep.Violations) > 0, Rules: keys(rules), Files: keys(files)}, start, stderr)
}

// recordGate 记录一次门禁判定；项目根既没有 harness.json 也没有 docs/PRD.md 时不是 harness 项目，不记录。
func recordGate(root, event string, d gate.Decision, paths []string, start time.Time, stderr io.Writer) {
	if !exists(root, "harness.json") && !exists(root, "docs/PRD.md") {
		return
	}
	e := metrics.Event{Trigger: "gate:" + event, Blocked: !d.Allow, Files: paths}
	if !d.Allow && d.Rule != "" {
		e.Rules = []string{d.Rule}
		if len(e.Files) == 0 && d.Detail != nil && d.Detail.Target != "" {
			e.Files = []string{d.Detail.Target}
		}
		if d.Rule == "gate.write" {
			v := d.Detail
			item := metrics.Denial{Rule: d.Rule, Cause: "unknown", ScopeMatch: "unknown", Approval: "unknown"}
			if v != nil {
				item.Cause, item.Task, item.Target, item.ScopeMatch, item.Approval = v.Cause, v.Task, v.Target, v.ScopeMatch, v.Approval
			}
			e.Denials = []metrics.Denial{item}
		}
	}
	record(root, e, start, stderr)
}

// record 写入失败只输出一行警告，不改变输出与退出码。
func record(root string, e metrics.Event, start time.Time, stderr io.Writer) {
	e.At = time.Now().UTC()
	e.Millis = time.Since(start).Milliseconds()
	if err := metrics.Append(root, e); err != nil {
		fmt.Fprintln(stderr, "harness: 警告：无法写入事件日志 "+metrics.EventsFile+"：", err)
	}
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func exists(root, rel string) bool {
	_, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
	return err == nil
}
