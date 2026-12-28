package metrics

import "testing"

func TestSafeTargetRejectsSedExpressions_IF_044(t *testing.T) {
	bad := []string{
		"s/old/sed-secret-sentinel-264/g",
		"s/old/sed-secret-sentinel-264/",
		"1,5s#old#sed-secret-sentinel-264#gi",
		"y/abc/xyz/",
		"s/a/b/;s/c/sed-secret-sentinel-264/g",
		"../outside.go",
		".",
	}
	for _, target := range bad {
		if safeTarget(target) {
			t.Errorf("safeTarget(%q) = true，期望拒绝非路径/替换式目标", target)
		}
	}
	good := []string{
		"internal/core/core.go",
		"other/b.go",
		"docs/tasks.md",
		".harness/reports/lint-go.json",
		"harness.lock",
		"T-448",
		"FR-117",
		"s/a/b/main.go",
	}
	for _, target := range good {
		if !safeTarget(target) {
			t.Errorf("safeTarget(%q) = false，期望放行合法相对路径或实体编号", target)
		}
	}
}
