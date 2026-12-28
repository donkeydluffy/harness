package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func buildValidTwoLangShards(t *testing.T, langs []string, goReport, pyReport string, patterns []string, shardID string) (string, map[string]string) {
	t.Helper()
	d := shardProject(t)
	goCmd := "go test -json ./... > " + goReport
	pyCmd := "pytest --junitxml=" + pyReport
	cfg, _ := json.Marshal(map[string]any{
		"languages":   langs,
		"start":       "none: fixture",
		"testReports": patterns,
		"tools": map[string]any{
			"go":     map[string]string{"test": goCmd},
			"python": map[string]string{"format": "true", "lint": "true", "test": pyCmd},
		},
	})
	writeFile(t, d, "harness.json", string(cfg))
	snap, err := workspace.Load(d, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}

	const goBody = "{\"Action\":\"start\",\"Package\":\"fixture/internal/core\"}\n{\"Action\":\"run\",\"Package\":\"fixture/internal/core\",\"Test\":\"TestPing_IF_001\"}\n{\"Action\":\"pass\",\"Package\":\"fixture/internal/core\",\"Test\":\"TestPing_IF_001\"}\n{\"Action\":\"pass\",\"Package\":\"fixture/internal/core\"}\n"
	const pyBody = `<testsuite tests="1"><testcase name="test_ok"/></testsuite>`

	stagedCopies := map[string]string{}
	stageLang := func(langName, reportPath, reportBody, runID string) {
		runRec, err := snap.IntegrationRun(langName)
		if err != nil {
			t.Fatal(langName, err)
		}
		runRec.RunID = runID
		runRec.Complete = true
		runRec.ExitCode = new(int)
		runRec.Reports = []workspace.ReportDigest{{Path: reportPath, Hash: workspace.Digest([]byte(reportBody))}}
		recPath := workspace.IntegrationPath(langName)
		recBytes, _ := json.MarshalIndent(runRec, "", "  ")
		lintPath := ".harness/reports/lint-" + langName + ".json"
		unitPath := ".harness/reports/unit-" + langName + ".json"
		lintBody := `{"sourceHash":"` + snap.LangSourceHash(langName) + `","issues":[]}`
		unitBody := `{"sourceHash":"` + snap.LangSourceHash(langName) + `","interfaces":{},"modules":{},"lines":{},"skipped":[]}`
		dir := shardRoot + "harness-reports-" + langName + "/"
		put := func(rel, body string) {
			writeFile(t, d, dir+rel, body)
			stagedCopies[dir+rel] = body
		}
		put(reportPath, reportBody)
		put(recPath, string(recBytes))
		put(lintPath, lintBody)
		put(unitPath, unitBody)
		writeManifest := func(kind string, files []workspace.ReportDigest) {
			raw, _ := json.Marshal(map[string]any{"Job": shardID, "Language": langName, "RunID": runID, "Files": files})
			put(kind+".manifest", string(raw))
		}
		writeManifest("integration", []workspace.ReportDigest{
			{Path: reportPath, Hash: workspace.Digest([]byte(reportBody))},
			{Path: recPath, Hash: workspace.Digest(recBytes)},
		})
		writeManifest("lint", []workspace.ReportDigest{{Path: lintPath, Hash: workspace.Digest([]byte(lintBody))}})
		writeManifest("unit", []workspace.ReportDigest{{Path: unitPath, Hash: workspace.Digest([]byte(unitBody))}})
	}
	stageLang("go", goReport, goBody, "RUNGO0001")
	stageLang("python", pyReport, pyBody, "RUNPY0001")
	return d, stagedCopies
}

func TestCollectParentConflict_AC_115_3_N1_AC_115_3_E1_AC_115_3_B1(t *testing.T) {
	t.Parallel()

	probeDir := t.TempDir()
	writeFile(t, probeDir, "probe.txt", "x")
	stLower, eLower := os.Lstat(filepath.Join(probeDir, "probe.txt"))
	stUpper, eUpper := os.Lstat(filepath.Join(probeDir, "PROBE.TXT"))
	volumeCaseInsensitive := eLower == nil && eUpper == nil && os.SameFile(stLower, stUpper)

	// AC-115-3/N1：无冲突多语言分片按正反顺序汇总均完整写入且字节一致。
	t.Run("non_conflicting_both_orders", func(t *testing.T) {
		t.Parallel()
		const shardID = "collect-ok-order"
		env := []string{"HARNESS_SHARD_ID=" + shardID, "HARNESS_SHARD_ROOT="}
		var first string
		for _, order := range [][]string{{"go", "python"}, {"python", "go"}} {
			d, _ := buildValidTwoLangShards(t, order, "out/go/results.jsonl", "out/py/results.xml", []string{"out/**/*.jsonl", "out/**/*.xml"}, shardID)
			if r := runHarnessEnv(t, d, env, "check", "collect"); r.Code != 0 {
				t.Fatalf("order=%v 应汇总成功: %+v", order, r)
			}
			got := ""
			for _, p := range []string{
				"out/go/results.jsonl", "out/py/results.xml",
				".harness/reports/integration-go.json", ".harness/reports/integration-python.json",
				".harness/reports/lint-go.json", ".harness/reports/lint-python.json",
				".harness/reports/unit-go.json", ".harness/reports/unit-python.json",
			} {
				got += p + "=" + readFile(t, d, p) + "\n"
			}
			if first != "" && got != first {
				t.Fatalf("正反顺序汇总产物字节不一致")
			}
			first = got
		}
	})

	// AC-115-3/E1 & B1：目标与另一分片祖先目录冲突（精确/大小写等价/已有文件或链接祖先）在正反顺序下均整组零写入且原件/备份/分片副本字节不变。
	type conflictCase struct {
		name     string
		goOut    string
		pyOut    string
		patterns []string
		prepare  func(t *testing.T, d string)
		skip     bool
	}
	cases := []conflictCase{
		{
			name:     "exact_file_vs_parent",
			goOut:    "out/a.jsonl",
			pyOut:    "out/a.jsonl/b.xml",
			patterns: []string{"out/**/*.jsonl", "out/**/*.xml"},
		},
		{
			name:     "case_alias_file_vs_parent",
			goOut:    "out/a.jsonl",
			pyOut:    "out/A.JSONL/b.xml",
			patterns: []string{"out/**/*.jsonl", "out/**/*.xml"},
			skip:     !volumeCaseInsensitive,
		},
		{
			name:     "existing_symlink_parent_on_last_shard",
			goOut:    "out/ok/go.jsonl",
			pyOut:    "out/link/py.xml",
			patterns: []string{"out/**/*.jsonl", "out/**/*.xml"},
			prepare: func(t *testing.T, d string) {
				if e := os.MkdirAll(filepath.Join(d, "out"), 0o755); e != nil {
					t.Fatal(e)
				}
				if e := os.Symlink(t.TempDir(), filepath.Join(d, "out", "link")); e != nil {
					t.Fatal(e)
				}
			},
		},
		{
			name:     "existing_regular_file_parent_on_last_shard",
			goOut:    "out/ok/go.jsonl",
			pyOut:    "out/blocker/py.xml",
			patterns: []string{"out/**/*.jsonl", "out/**/*.xml"},
			prepare: func(t *testing.T, d string) {
				writeFile(t, d, "out/blocker", "existing-file")
			},
		},
	}

	for _, tc := range cases {
		if tc.skip {
			continue
		}
		for _, order := range [][]string{{"go", "python"}, {"python", "go"}} {
			subName := tc.name + "_" + strings.Join(order, "_")
			t.Run(subName, func(t *testing.T) {
				t.Parallel()
				const shardID = "collect-conflict-zero-write"
				env := []string{"HARNESS_SHARD_ID=" + shardID, "HARNESS_SHARD_ROOT="}
				d, staged := buildValidTwoLangShards(t, order, tc.goOut, tc.pyOut, tc.patterns, shardID)
				writeFile(t, d, "keep.txt", "keep-existing")
				writeFile(t, d, ".harness/session/reports-prev/original", "keep-backup")
				if tc.prepare != nil {
					tc.prepare(t, d)
				}
				r := runHarnessEnv(t, d, env, "check", "collect")
				if r.Code == 0 {
					t.Fatalf("应拒绝冲突汇总 %s: %+v", subName, r)
				}
				// E1：目标工作区零文件、零内部记录落盘。
				for _, p := range []string{
					tc.goOut, tc.pyOut,
					".harness/reports/integration-go.json", ".harness/reports/integration-python.json",
					".harness/reports/lint-go.json", ".harness/reports/lint-python.json",
					".harness/reports/unit-go.json", ".harness/reports/unit-python.json",
				} {
					if exists(d, p) {
						t.Fatalf("冲突汇总产生部分落盘 %s（%s）", p, subName)
					}
				}
				// B1：既有文件、备份与分片暂存目录副本字节保持原样。
				if readFile(t, d, "keep.txt") != "keep-existing" || readFile(t, d, ".harness/session/reports-prev/original") != "keep-backup" {
					t.Fatalf("既有文件或备份被改动（%s）", subName)
				}
				if tc.name == "existing_regular_file_parent_on_last_shard" && readFile(t, d, "out/blocker") != "existing-file" {
					t.Fatalf("已有占位文件被改动（%s）", subName)
				}
				for rel, want := range staged {
					if readFile(t, d, rel) != want {
						t.Fatalf("分片暂存副本 %s 字节被改动（%s）", rel, subName)
					}
				}
			})
		}
	}
}
