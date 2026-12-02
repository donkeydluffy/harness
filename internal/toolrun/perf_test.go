package toolrun

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/testreport"
)

const perfPRD = "# PRD\n\n- Status: Draft\n- Current-Release: 1\n\n" +
	"### NFR-001 启动\n- Status: Active\n- Release: 1\n- Priority: P0\n- Type: Quantitative\n- Measure: sh m.sh\n- Threshold: <= 200\n\n" +
	"### NFR-002 坏\n- Status: Active\n- Release: 1\n- Priority: P0\n- Type: Quantitative\n- Measure: echo oops\n- Threshold: <= 1\n\n" +
	"### NFR-003 失败\n- Status: Active\n- Release: 1\n- Priority: P0\n- Type: Quantitative\n- Measure: echo boom; exit 3\n- Threshold: <= 1\n\n" +
	"### NFR-004 无测量\n- Status: Active\n- Release: 1\n- Priority: P0\n- Type: Constraint\n"

func TestPerf_IF_048(t *testing.T) {
	// m.sh 依次输出 130、120、110（用计数文件区分各次）
	s := snapshot(t, map[string]string{
		"docs/PRD.md": perfPRD,
		"m.sh":        "n=$(cat n 2>/dev/null || echo 0); n=$((n+1)); echo $n > n; echo 日志; echo $((140 - n*10))\n",
	})
	rep, err := Perf(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Results) != 3 {
		t.Fatalf("只测量声明了 Measure 的 NFR：%+v", rep.Results)
	}
	r := rep.Results[0]
	if r.NFR != "NFR-001" || !reflect.DeepEqual(r.Values, []float64{130, 120, 110}) || r.Median != 120 || r.Error != "" {
		t.Errorf("运行 3 次取中位数：%+v", r)
	}
	if r := rep.Results[1]; !strings.Contains(r.Error, "不是数值") || !strings.Contains(r.Error, "oops") || len(r.Values) != 0 {
		t.Errorf("最后一行不是数值：%+v", r)
	}
	if r := rep.Results[2]; !strings.Contains(r.Error, "退出码 3") || !strings.Contains(r.Error, "boom") {
		t.Errorf("命令失败：%+v", r)
	}
	saved, err := testreport.ReadPerf(filepath.Join(s.Root, testreport.PerfFile))
	if err != nil || saved.SourceHash != s.SourceHash() || !reflect.DeepEqual(saved.Results, rep.Results) {
		t.Errorf("报告写入 %s：%v %+v", testreport.PerfFile, err, saved)
	}
}

func TestMedian_IF_048(t *testing.T) {
	if median([]float64{3, 1, 2}) != 2 || median([]float64{1, 4}) != 2.5 || median(nil) != 0 {
		t.Fatal("中位数")
	}
}
