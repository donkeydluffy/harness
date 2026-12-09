package toolrun

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/shell"
	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// PerfRuns 是每条测量命令的运行次数，取中位数（ADR-026）。
const PerfRuns = 3

// Perf 对每条声明了 Measure 的 Active 非功能需求运行测量命令 3 次，取标准输出最后一行的数值，
// 计算中位数，与源码哈希一起写入 .harness/reports/perf.json（AC-027-2）。单次失败记入 Error，不再运行余下的次数。
//
// harness:IF-048
func Perf(s *workspace.Snapshot) (*testreport.PerfReport, error) {
	rep := &testreport.PerfReport{SourceHash: s.SourceHash()}
	for _, e := range s.Project.ByKind["NFR"] {
		m := strings.TrimSpace(e.Fields["Measure"])
		if e.Fields["Status"] != "Active" || m == "" {
			continue
		}
		res := testreport.PerfResult{NFR: e.ID, Measure: m}
		for i := 0; i < PerfRuns && res.Error == ""; i++ {
			v, err := measure(s.Root, m)
			if err != nil {
				res.Error = err.Error()
				break
			}
			res.Values = append(res.Values, v)
		}
		if res.Error == "" {
			res.Median = median(res.Values)
		}
		rep.Results = append(rep.Results, res)
	}
	sort.Slice(rep.Results, func(i, j int) bool { return rep.Results[i].NFR < rep.Results[j].NFR })
	return rep, rep.Write(filepath.Join(s.Root, testreport.PerfFile))
}

// measure 在 root 经 shell.Command 运行命令一次，返回标准输出最后一个非空行的数值。
func measure(root, cmd string) (float64, error) {
	c := shell.Command(context.Background(), root, cmd)
	var out, errb bytes.Buffer
	c.Stdout, c.Stderr = &out, &errb
	if err := c.Run(); err != nil {
		code := -1
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		}
		return 0, fmt.Errorf("测量命令退出码 %d，输出末尾：\n%s", code, strings.Join(lastLines(out.String()+errb.String(), 20), "\n"))
	}
	last := ""
	if ls := lastLines(out.String(), 1); len(ls) > 0 {
		last = strings.TrimSpace(ls[0])
	}
	v, err := strconv.ParseFloat(last, 64)
	if err != nil {
		return 0, fmt.Errorf("测量命令输出的最后一行不是数值：%q", last)
	}
	return v, nil
}

func median(vs []float64) float64 {
	c := append([]float64(nil), vs...)
	sort.Float64s(c)
	if n := len(c); n%2 == 1 {
		return c[n/2]
	} else if n > 0 {
		return (c[n/2-1] + c[n/2]) / 2
	}
	return 0
}
