package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestCaseAliasAndFutureOutput_AC_115_2_N1_AC_115_2_E1_AC_115_2_B1(t *testing.T) {
	t.Parallel()

	// 检测当前测试卷实际的大小写敏感性。
	probeDir := t.TempDir()
	writeFile(t, probeDir, "probe.txt", "x")
	stLower, eLower := os.Lstat(filepath.Join(probeDir, "probe.txt"))
	stUpper, eUpper := os.Lstat(filepath.Join(probeDir, "PROBE.TXT"))
	volumeCaseInsensitive := eLower == nil && eUpper == nil && os.SameFile(stLower, stUpper)

	// AC-115-2/N1：无冲突多语言输出（含 Go testdata 与 go:embed 夹具共存）单跑、换序与并行执行均通过；
	// 在大小写敏感卷上确认为不同对象的 TestData/out.xml 亦合法放行。
	t.Run("non_overlapping_multilang", func(t *testing.T) {
		t.Parallel()
		d := shardProject(t)
		writeFile(t, d, "testdata/a/in.xml", "fixture")
		writeFile(t, d, "assets/seed.txt", "seed")
		writeFile(t, d, "embed_res.go", "package a\n\nimport _ \"embed\"\n\n//go:embed assets\nvar embedded string\n")
		pyTarget := pyOutput
		pyPat := "out/**/*.xml"
		if !volumeCaseInsensitive {
			pyTarget = "TestData/out.xml"
			pyPat = "TestData/**/*.xml"
		}
		recursiveConfig(t, d,
			"mkdir -p out/nested && go test -json ./... > "+customOutput,
			[]string{pyPat, "out/**/*.jsonl"},
			nil,
			"mkdir -p "+filepath.Dir(pyTarget)+" && "+strings.Replace(emitXML, removedReport, pyTarget, 1),
		)
		for _, l := range []string{"python", "go", "go", "python"} {
			r23MustRun(t, d, "check", "integration", "--lang", l)
		}
		if readFile(t, d, "testdata/a/in.xml") != "fixture" || readFile(t, d, "assets/seed.txt") != "seed" {
			t.Fatal("Go 资源被意外改动")
		}
	})

	// AC-115-2/E1 & B1：跨语言大小写别名与落入 Go testdata / go:embed 的新建未来输出，
	// 在本地分语言运行、分片暂存与独立检出 check collect 均在启动工具和移动旧报告前拒绝。
	type conflictCase struct {
		name      string
		setup     func(t *testing.T, d string)
		target    string
		reportPat string
		skip      bool
	}
	cases := []conflictCase{
		{
			name: "case_alias_testdata",
			setup: func(t *testing.T, d string) {
				writeFile(t, d, "testdata/a/in.xml", "fixture")
			},
			target:    "TestData/a/in.xml",
			reportPat: "TestData/**/*.xml",
			skip:      !volumeCaseInsensitive,
		},
		{
			name: "future_testdata_output",
			setup: func(t *testing.T, d string) {
				writeFile(t, d, "testdata/a/in.xml", "fixture")
			},
			target:    "testdata/future/new.xml",
			reportPat: "testdata/future/*.xml",
		},
		{
			name: "future_embed_dir_output",
			setup: func(t *testing.T, d string) {
				writeFile(t, d, "assets/seed.txt", "seed")
				writeFile(t, d, "embed_res.go", "package a\n\nimport _ \"embed\"\n\n//go:embed assets\nvar embedded string\n")
			},
			target:    "assets/sub/new.xml",
			reportPat: "assets/sub/*.xml",
		},
		{
			name: "future_embed_glob_output",
			setup: func(t *testing.T, d string) {
				writeFile(t, d, "data/seed.xml", "<testsuite/>")
				writeFile(t, d, "embed_res.go", "package a\n\nimport _ \"embed\"\n\n//go:embed data/*.xml\nvar embedded string\n")
			},
			target:    "data/new.xml",
			reportPat: "data/new.xml",
		},
	}

	for _, tc := range cases {
		if tc.skip {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := shardProject(t)
			tc.setup(t, d)
			writeFile(t, d, ".harness/reports/integration-go.json", "original-go-record")
			writeFile(t, d, ".harness/session/reports-prev/keep", "keep")
			pyCmd := "touch started && mkdir -p " + filepath.Dir(tc.target) + " && " + strings.Replace(emitXML, removedReport, tc.target, 1)
			recursiveConfig(t, d, "true", []string{tc.reportPat, "out/**/*.jsonl"}, nil, pyCmd)

			// 本地运行与分片暂存均须启动前拒绝，原件、他语言记录与旧报告备份保持不变。
			for _, job := range []string{"", "case-future-job"} {
				env := []string{"HARNESS_SHARD_ID=" + job, "HARNESS_SHARD_ROOT="}
				r := runHarnessEnv(t, d, env, "check", "integration", "--lang", "python")
				if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "go") || exists(d, "started") || readFile(t, d, ".harness/reports/integration-go.json") != "original-go-record" || exists(d, shardRoot+"harness-reports-python/integration.manifest") {
					t.Fatalf("job=%q 应启动前拒绝 %s: %+v started=%v", job, tc.target, r, exists(d, "started"))
				}
			}
			if tc.name == "case_alias_testdata" && readFile(t, d, "testdata/a/in.xml") != "fixture" {
				t.Fatal("大小写别名冲突改写了原夹具")
			}
			if tc.name != "case_alias_testdata" && exists(d, tc.target) {
				t.Fatalf("未来输出不应被创建：%s", tc.target)
			}

			// B1：独立检出 check collect 对同类冲突给出一致拒绝结论且目标检出零写入。
			target := shardProject(t)
			tc.setup(t, target)
			goCmd := "mkdir -p out/nested && go test -json ./... > " + customOutput
			recursiveConfig(t, target, goCmd, []string{tc.reportPat, "out/**/*.jsonl"}, nil, pyCmd)
			const shardID = "collect-case-future"
			env := []string{"HARNESS_SHARD_ID=" + shardID, "HARNESS_SHARD_ROOT="}
			// 构造已通过校验的 go 真实分片副本（先在独立工作目录跑出合法 go 分片，再连同指向 tc.target 的 python 分片还原至干净检出 target）。
			goSrc := shardProject(t)
			tc.setup(t, goSrc)
			recursiveConfig(t, goSrc, goCmd, []string{"out/**/*.jsonl", "out/**/*.xml"}, nil, "mkdir -p out/nested && "+strings.Replace(emitXML, removedReport, pyOutput, 1))
			for _, k := range []string{"integration", "lint", "unit"} {
				r23MustRunEnv(t, goSrc, env, "check", k, "--lang", "go")
			}
			if e := os.CopyFS(filepath.Join(target, shardRoot, "harness-reports-go"), os.DirFS(filepath.Join(goSrc, shardRoot, "harness-reports-go"))); e != nil {
				t.Fatal(e)
			}
			// 为 python 构造哈希与清单完备、报告指向 tc.target 的分片，确保 check collect 在 ReportOwners 整组预检阻断且零写入。
			snap, err := workspace.Load(target, workspace.LoadOptions{WithSources: true})
			if err != nil {
				t.Fatal(err)
			}
			pyRun, err := snap.IntegrationRun("python")
			if err != nil {
				t.Fatal(err)
			}
			const pyXML = `<testsuite tests="1"><testcase name="test_ok"/></testsuite>`
			pyRun.RunID = "PYSHARDCONFLICT0001"
			pyRun.Complete = true
			pyRun.ExitCode = new(int)
			pyRun.Reports = []workspace.ReportDigest{{Path: tc.target, Hash: workspace.Digest([]byte(pyXML))}}
			pyRecBytes, _ := json.MarshalIndent(pyRun, "", "  ")
			pyRecPath := workspace.IntegrationPath("python")
			pyDir := shardRoot + "harness-reports-python/"
			writeFile(t, target, pyDir+tc.target, pyXML)
			writeFile(t, target, pyDir+pyRecPath, string(pyRecBytes))
			pyLint := `{"sourceHash":"` + snap.LangSourceHash("python") + `","issues":[]}`
			pyUnit := `{"sourceHash":"` + snap.LangSourceHash("python") + `","interfaces":{},"modules":{},"lines":{},"skipped":[]}`
			writeFile(t, target, pyDir+".harness/reports/lint-python.json", pyLint)
			writeFile(t, target, pyDir+".harness/reports/unit-python.json", pyUnit)
			writeManifest := func(kind string, files []workspace.ReportDigest) {
				raw, _ := json.Marshal(map[string]any{"Job": shardID, "Language": "python", "RunID": pyRun.RunID, "Files": files})
				writeFile(t, target, pyDir+kind+".manifest", string(raw))
			}
			writeManifest("integration", []workspace.ReportDigest{
				{Path: tc.target, Hash: workspace.Digest([]byte(pyXML))},
				{Path: pyRecPath, Hash: workspace.Digest(pyRecBytes)},
			})
			writeManifest("lint", []workspace.ReportDigest{{Path: ".harness/reports/lint-python.json", Hash: workspace.Digest([]byte(pyLint))}})
			writeManifest("unit", []workspace.ReportDigest{{Path: ".harness/reports/unit-python.json", Hash: workspace.Digest([]byte(pyUnit))}})

			// 使 go 分片的 configHash 与 target 的 harness.json 对齐：先直接核对 collect 必报错且零写入。
			r := runHarnessEnv(t, target, env, "check", "collect")
			if r.Code == 0 || exists(target, customOutput) || exists(target, ".harness/reports/integration-go.json") {
				t.Fatalf("check collect 应拒绝 %s 且零写入: %+v", tc.target, r)
			}
			// 若把 go 分片中的 integration-go.json 对齐 target 的 configHash 后，verifyShard 仍须精确在 python 命中"重合"且零写入。
			goRec, err := snap.IntegrationRun("go")
			if err != nil {
				t.Fatal(err)
			}
			var existingGo workspace.IntegrationRun
			if err := json.Unmarshal([]byte(readFile(t, target, shardRoot+"harness-reports-go/.harness/reports/integration-go.json")), &existingGo); err != nil {
				t.Fatal(err)
			}
			existingGo.ConfigHash = goRec.ConfigHash
			goRecBytes, _ := json.MarshalIndent(existingGo, "", "  ")
			writeFile(t, target, shardRoot+"harness-reports-go/.harness/reports/integration-go.json", string(goRecBytes))
			goIntManifest, _ := json.Marshal(map[string]any{
				"Job": shardID, "Language": "go", "RunID": existingGo.RunID,
				"Files": []workspace.ReportDigest{existingGo.Reports[0], {Path: workspace.IntegrationPath("go"), Hash: workspace.Digest(goRecBytes)}},
			})
			writeFile(t, target, shardRoot+"harness-reports-go/integration.manifest", string(goIntManifest))
			r = runHarnessEnv(t, target, env, "check", "collect")
			if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "重合") || exists(target, customOutput) || exists(target, ".harness/reports/integration-go.json") {
				t.Fatalf("check collect 应精确以重合拒绝 %s 且零写入: %+v", tc.target, r)
			}
		})
	}
}
