package app_test

import (
	"strings"
	"testing"
)

// measureRepo 返回一个 NFR 声明了测量命令的项目：m.sh 依次输出 values 中的数值（用计数文件区分各次）。
func measureRepo(t *testing.T, fields string, values ...string) string {
	t.Helper()
	script := "n=$(cat n 2>/dev/null || echo 0); n=$((n+1)); echo $n > n; echo 测量中\ncase $n in\n"
	for i, v := range values {
		script += "  " + string(rune('1'+i)) + ") echo " + v + " ;;\n"
	}
	script += "esac\n"
	prd := "# PRD\n\n- Status: Draft\n- Current-Release: 1\n\n### NFR-001 启动时间\n- Status: Active\n- Release: 1\n- Priority: P0\n- Type: Quantitative\n" +
		fields + "\n启动时间不超过 200 毫秒。\n"
	return writeTree(t, map[string]string{"docs/PRD.md": prd, "m.sh": script, "harness.json": "{}\n"})
}

const measured = "- Measure: sh m.sh\n- Threshold: <= 200\n"

// ---- AC-027-2 性能测量 ----

func TestCheckPerf_AC_027_2_N1(t *testing.T) {
	r := runHarness(t, measureRepo(t, measured, "130", "120", "110"), "check", "perf")
	if r.Code != 0 {
		t.Fatalf("中位数 120 满足 <= 200，应通过：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
}

func TestCheckPerf_AC_027_2_E1(t *testing.T) {
	r := runHarness(t, measureRepo(t, measured, "240", "250", "260"), "check", "perf")
	if r.Code != 1 || !strings.Contains(r.Stdout, "[perf.01]") || !strings.Contains(r.Stdout, "中位数 250") || !strings.Contains(r.Stdout, "240, 250, 260") {
		t.Fatalf("超出阈值应失败并给出 3 次数值与中位数：%d %s", r.Code, r.Stdout)
	}
}

func TestCheckPerf_AC_027_2_E2(t *testing.T) {
	r := runHarness(t, measureRepo(t, measured, "很快"), "check", "perf")
	if r.Code != 1 || !strings.Contains(r.Stdout, "不是数值") || !strings.Contains(r.Stdout, "很快") {
		t.Fatalf("最后一行不是数值应失败并给出该行：%d %s", r.Code, r.Stdout)
	}
}

func TestCheckPerf_AC_027_2_E3(t *testing.T) {
	dir := measureRepo(t, "- Measure: echo 启动失败; exit 4\n- Threshold: <= 200\n")
	r := runHarness(t, dir, "check", "perf")
	if r.Code != 1 || !strings.Contains(r.Stdout, "退出码 4") || !strings.Contains(r.Stdout, "启动失败") {
		t.Fatalf("测量命令失败应给出输出末尾：%d %s", r.Code, r.Stdout)
	}
}

func TestCheck_AC_027_2_E4(t *testing.T) {
	c := checkJSON(t, measureRepo(t, "- Measure: sh m.sh\n", "1"), "perf")
	wantViolation(t, c, "perf.02", "NFR-001", "没有 Threshold")
}

func TestCheckPerf_AC_027_2_B1(t *testing.T) {
	r := runHarness(t, measureRepo(t, measured, "190", "200", "210"), "check", "perf")
	if r.Code != 0 {
		t.Fatalf("中位数恰好等于阈值应通过：%d %s", r.Code, r.Stdout)
	}
	if c := checkJSON(t, measureRepo(t, measured, "130", "120", "110"), "perf.01"); !strings.Contains(c.vs[0].Msg, "没有 perf 报告") {
		t.Fatalf("全量检查只读报告，不运行测量：%+v", c.vs)
	}
}
