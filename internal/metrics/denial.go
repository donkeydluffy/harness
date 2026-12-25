package metrics

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
)

type Denial struct {
	Rule       string `json:"rule"`
	Cause      string `json:"cause"`
	Task       string `json:"task,omitempty"`
	Target     string `json:"target,omitempty"`
	ScopeMatch string `json:"scopeMatch,omitempty"`
	Approval   string `json:"approval,omitempty"`
}

var taskID = regexp.MustCompile(`^T-[0-9]+$`)

func safeTarget(p string) bool {
	return len(p) <= 1024 && p != "." && fs.ValidPath(p) && filepath.IsLocal(p) && !strings.ContainsAny(p, "\\:\r\n\t=\x00")
}
func cleanDenials(e Event) []Denial {
	var out []Denial
	if !e.Blocked {
		return nil
	}
	seen := map[Denial]bool{}
	for _, d := range e.Denials {
		switch d.Rule {
		case "gate.write", "lint.01", "task.08":
		default:
			continue
		}
		switch d.Cause {
		case "no_task", "outside_scope", "approval_invalid", "lint_missing", "lint_stale", "lint_invalid", "lint_violation", "task_evidence", "task_progress", "task_linked":
		default:
			d.Cause = "unknown"
		}
		if !safeTarget(d.Target) {
			d.Target = ""
		}
		if !taskID.MatchString(d.Task) {
			d.Task = ""
		}
		switch d.ScopeMatch {
		case "matched", "outside", "":
		default:
			d.ScopeMatch = "unknown"
		}
		switch d.Approval {
		case "valid", "invalid", "":
		default:
			d.Approval = "unknown"
		}
		if !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	return out
}
