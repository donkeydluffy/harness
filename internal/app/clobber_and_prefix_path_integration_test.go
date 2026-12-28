package app_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClobberAndPrefixPath_AC_115_1_N1_AC_115_1_E1_AC_115_1_B1(t *testing.T) {
	t.Parallel()
	evidenceProject(t)

	// AC-115-1/N1：已确认存在的普通子目录经 .. 指向合法报告路径，以及使用 >| 强制覆盖写入合法报告路径均正常通过。
	t.Run("valid_clobber_and_existing_prefix", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name string
			cmd  string
		}{
			{"clobber", "set -o noclobber; go test -count=1 -json ./... >| .harness/reports/go.jsonl"},
			{"existing_parent", "go test -count=1 -json ./... > real/../.harness/reports/go.jsonl"},
			{"clobber_existing_parent", "set -o noclobber; go test -count=1 -json ./... >| real/../.harness/reports/go.jsonl"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				d := evidenceProject(t)
				writeFile(t, d, "real/keep", "")
				writeFile(t, d, "harness.json", `{"baseline":"main","languages":["go"],"sourcePaths":["internal/**/*.go"],"start":"none: fixture library","tools":{"go":{"test":"`+tc.cmd+`"}}}`)
				addCHG(t, d, "| CHG-002 | 2026-12-28 | 修改 | harness.json | 合法强制覆盖与既有目录折叠 |")
				r23MustRun(t, d, "lock")
				runReport(t, d)
				wantPass(t, checkJSON(t, d, "test.02", "task.08"))
			})
		}
	})

	// AC-115-1/E1：直接或经 env sh -c 使用 >| 强制覆盖重定向经链接加 .. 绕行或越界时，启动前即拒绝，无启动哨兵且内外原件与备份不变。
	t.Run("reject_clobber_symlink_and_escape", func(t *testing.T) {
		t.Parallel()
		for _, wrapped := range []bool{false, true} {
			for _, existing := range []bool{true, false} {
				d, outside := shardProject(t), t.TempDir()
				const p = "out/nest/x.xml"
				writeFile(t, outside, "sub/file", "")
				if e := os.Symlink(filepath.Join(outside, "sub"), filepath.Join(d, "link")); e != nil {
					t.Fatal(e)
				}
				if existing {
					writeFile(t, d, p, "local")
				}
				writeFile(t, outside, p, "external")
				writeFile(t, d, ".harness/session/reports-prev/original", "keep-backup")
				for _, target := range []string{"link/../" + p, "../outside.xml"} {
					cmd := "touch started; echo changed >| " + target
					if wrapped {
						cmd = "env sh -c '" + cmd + "'"
					}
					recursiveConfig(t, d, cmd, []string{"out/**/*.xml"}, nil, "")
					r := runHarness(t, d, "check", "integration", "--lang", "go")
					if r.Code == 0 || exists(d, "started") || readFile(t, outside, p) != "external" || exists(d, p) != existing || existing && readFile(t, d, p) != "local" || readFile(t, d, ".harness/session/reports-prev/original") != "keep-backup" {
						t.Fatalf("wrapped=%v existing=%v target=%s 应启动前拒绝: %+v", wrapped, existing, target, r)
					}
				}
			}
		}
	})

	// AC-115-1/B1：缺失中间目录前缀后紧跟 .. 消去时按真实访问顺序拒绝，不因字符串折叠后仍在仓内而放行。
	t.Run("reject_missing_prefix_collapse", func(t *testing.T) {
		t.Parallel()
		d := shardProject(t)
		const p = "out/nest/x.xml"
		writeFile(t, d, p, "local")
		writeFile(t, d, ".harness/session/reports-prev/original", "keep-backup")
		for _, cmd := range []string{
			"touch started; echo changed > missing/../" + p,
			"touch started; echo changed >| missing/../" + p,
			"touch started; echo changed > out/missing/../nest/x.xml",
			"env sh -c 'touch started; echo changed >| missing/../" + p + "'",
		} {
			recursiveConfig(t, d, cmd, []string{"out/**/*.xml"}, nil, "")
			r := runHarness(t, d, "check", "integration", "--lang", "go")
			if r.Code == 0 || exists(d, "started") || readFile(t, d, p) != "local" || readFile(t, d, ".harness/session/reports-prev/original") != "keep-backup" {
				t.Fatalf("缺失目录前缀折叠应启动前拒绝 %q: %+v", cmd, r)
			}
		}
	})
}
