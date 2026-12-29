package app_test

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type upgradeGuidanceJSON struct {
	Applied  bool `json:"applied"`
	Guidance []struct {
		Path  string `json:"path"`
		Topic string `json:"topic"`
		Skill string `json:"skill"`
	} `json:"guidance"`
}

func decodeUpgradeGuidance(t *testing.T, stdout string) upgradeGuidanceJSON {
	t.Helper()
	var out upgradeGuidanceJSON
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("解析 upgrade JSON 失败：%v\n%s", err, stdout)
	}
	return out
}

func initMultiLangUpgradeRepo(t *testing.T, ci string) string {
	t.Helper()
	d := t.TempDir()
	r23Git(t, d, "init", "-q", "-b", "main")
	initOK(t, d, "--ci", ci, "--lang", "go,python", "--ci-version", "0.2.900")
	r23CommitAll(t, d, "base")
	return d
}

func TestUpgradeSemantic_AC_118_1_N1_AC_118_1_E1_AC_118_1_B1(t *testing.T) {
	t.Run("N1_equivalent_rewrites_single_lang_and_product_no_false_positive", func(t *testing.T) {
		// 1. 合规等义改写的多语言语言文档：预演与正式升级均不得误报 guidance
		d := initMultiLangUpgradeRepo(t, "github")
		const langDoc = "docs/lang/go.md"
		orig := readFile(t, d, langDoc)
		equivalent := strings.NewReplacer(
			"所有作业共用流水线标识 `HARNESS_SHARD_ID`。可选的 `HARNESS_SHARD_ROOT` 仅限定暂存分片的检出根目录。",
			"各作业共享同一流水线编号 `HARNESS_SHARD_ID`，可选 `HARNESS_SHARD_ROOT` 仅约束分片暂存检出根目录。",
			"整体汇总不支持 `--lang`，不重跑测试。",
			"整体汇总禁止使用 `--lang`，不会重新执行测试，无需运行语言工具。",
			"重跑分片",
			"重新生成分片",
		).Replace(orig)
		if equivalent == orig {
			t.Fatal("等义改写未生效")
		}
		writeFile(t, d, langDoc, equivalent)
		r23CommitAll(t, d, "equivalent-rewrite")

		for _, flags := range [][]string{
			{"upgrade", "--ci-version", "0.23.0", "--dry-run", "--json"},
			{"upgrade", "--ci-version", "0.23.0", "--json"},
		} {
			r := r23MustRun(t, d, flags...)
			res := decodeUpgradeGuidance(t, r.Stdout)
			if len(res.Guidance) != 0 {
				t.Fatalf("等义改写不应误报 guidance（flags=%v）：%+v", flags, res.Guidance)
			}
		}
		if readFile(t, d, langDoc) != equivalent {
			t.Fatal("正式升级不得改写用户等义改写的语言文档")
		}

		// 1b. 同子句前置定语双变量（含“合并”与修饰语顿号）及合规代码块/规则检查/注释不得误报 guidance
		const varLine = "所有作业共用流水线标识 `HARNESS_SHARD_ID`。可选的 `HARNESS_SHARD_ROOT` 仅限定暂存分片的检出根目录。"
		for _, tc := range []struct{ name, body string }{
			{"prenominal_same_clause", strings.Replace(orig, varLine, "所有作业使用流水线标识 `HARNESS_SHARD_ID` 和暂存根目录 `HARNESS_SHARD_ROOT`。", 1)},
			{"prenominal_merge_word", strings.Replace(orig, varLine, "所有作业共用流水线标识 `HARNESS_SHARD_ID` 和暂存合并分片的根目录 `HARNESS_SHARD_ROOT`。", 1)},
			{"prenominal_modifier_comma", strings.Replace(orig, varLine, "所有作业共用流水线标识 `HARNESS_SHARD_ID` 和暂存、校验分片的根目录 `HARNESS_SHARD_ROOT`。", 1)},
			{"fenced_rule_subset_and_comment", orig + "\n```bash\n# 本地可直接运行 harness check；多语言 CI 按以下顺序：\nharness check cfg.02\nharness check integration --lang go\nharness check collect --json\nharness check test\nharness check smoke\nharness check\n```\n"},
			{"prose_rule_subset_before_smoke", strings.Replace(orig, "成功后依次运行 `harness check smoke` 和 `harness check`。", "汇总后可先运行 `harness check test.02`，再依次运行 `harness check smoke` 和 `harness check`。", 1)},
		} {
			if tc.body == orig {
				t.Fatalf("%s 改写未生效", tc.name)
			}
			dPre := initMultiLangUpgradeRepo(t, "github")
			writeFile(t, dPre, langDoc, tc.body)
			r23CommitAll(t, dPre, tc.name)
			for _, flags := range [][]string{
				{"upgrade", "--ci-version", "0.23.0", "--dry-run", "--json"},
				{"upgrade", "--ci-version", "0.23.0", "--json"},
			} {
				if res := decodeUpgradeGuidance(t, r23MustRun(t, dPre, flags...).Stdout); len(res.Guidance) != 0 {
					t.Fatalf("%s 不应误报 guidance（flags=%v）：%+v", tc.name, flags, res.Guidance)
				}
			}
		}

		// 2. 单语言单作业与产品模式均不产生多语言分片指引误报
		for _, mode := range []string{"single", "product"} {
			sd := t.TempDir()
			r23Git(t, sd, "init", "-q", "-b", "main")
			if mode == "product" {
				initOK(t, sd, "--ci", "github", "--mode", "product", "--ci-version", "0.2.900")
			} else {
				initOK(t, sd, "--ci", "github", "--lang", "go", "--ci-version", "0.2.900")
				writeFile(t, sd, langDoc, "# custom single lang\n")
			}
			r23CommitAll(t, sd, "base")
			for _, flags := range [][]string{
				{"upgrade", "--ci-version", "0.23.0", "--dry-run", "--json"},
				{"upgrade", "--ci-version", "0.23.0", "--json"},
			} {
				r := r23MustRun(t, sd, flags...)
				res := decodeUpgradeGuidance(t, r.Stdout)
				if len(res.Guidance) != 0 {
					t.Fatalf("%s 模式不应误报 guidance：%+v", mode, res.Guidance)
				}
			}
		}
	})

	t.Run("E1_detects_var_swap_step_inversion_and_prose_example_contradiction", func(t *testing.T) {
		const langDoc = "docs/lang/go.md"
		baseDir := initMultiLangUpgradeRepo(t, "github")
		orig := readFile(t, baseDir, langDoc)

		cases := []struct {
			name      string
			mutate    func(string) string
			wantTopic string
		}{
			{
				name: "var_role_swap",
				mutate: func(s string) string {
					return strings.NewReplacer(
						"HARNESS_SHARD_ID", "HARNESS_SHARD_ROOT",
						"HARNESS_SHARD_ROOT", "HARNESS_SHARD_ID",
					).Replace(s)
				},
				wantTopic: "流水线标识与暂存根目录",
			},
			{
				name: "var_role_swap_comma_clause",
				mutate: func(s string) string {
					return strings.Replace(s,
						"所有作业共用流水线标识 `HARNESS_SHARD_ID`。可选的 `HARNESS_SHARD_ROOT` 仅限定暂存分片的检出根目录。",
						"所有作业共用流水线标识 `HARNESS_SHARD_ROOT`，可选的 `HARNESS_SHARD_ID` 仅限定暂存分片的检出根目录。",
						1)
				},
				wantTopic: "流水线标识与暂存根目录",
			},
			{
				name: "var_role_swap_prenominal_same_clause",
				mutate: func(s string) string {
					return strings.Replace(s,
						"所有作业共用流水线标识 `HARNESS_SHARD_ID`。可选的 `HARNESS_SHARD_ROOT` 仅限定暂存分片的检出根目录。",
						"所有作业使用流水线标识 `HARNESS_SHARD_ROOT` 和暂存根目录 `HARNESS_SHARD_ID`。",
						1)
				},
				wantTopic: "流水线标识与暂存根目录",
			},
			{
				name: "var_role_swap_postnominal_same_clause",
				mutate: func(s string) string {
					return strings.Replace(s,
						"所有作业共用流水线标识 `HARNESS_SHARD_ID`。可选的 `HARNESS_SHARD_ROOT` 仅限定暂存分片的检出根目录。",
						"`HARNESS_SHARD_ID` 仅限定暂存根目录且 `HARNESS_SHARD_ROOT` 标识流水线。",
						1)
				},
				wantTopic: "流水线标识与暂存根目录",
			},
			{"var_role_swap_appended_merge_word", func(s string) string {
				return s + "\n注意：`HARNESS_SHARD_ID` 用于暂存合并分片的根目录和 `HARNESS_SHARD_ROOT` 用于读取配置。\n"
			}, "流水线标识与暂存根目录"},
			{
				name: "collect_before_shard_produce",
				mutate: func(s string) string {
					const step2 = "2. 各语言依次运行 `harness check integration --lang <语言>`、`harness check lint --lang <语言>`、`harness check unit --lang <语言>`。上传整个 `.harness/session/shards/harness-reports-<语言>/`，保留报告、运行记录及 `integration.manifest`、`lint.manifest`、`unit.manifest`。"
					const step3 = "3. 全部作业成功后，在同一提交的干净检出按原目录还原分片。执行 `harness check collect` 或 `harness check collect --json`，整体汇总不支持 `--lang`，不重跑测试。成功后依次运行 `harness check smoke` 和 `harness check`。"
					return strings.Replace(strings.Replace(s, step2+"\n"+step3, step3+"\n"+step2, 1), "2. ", "3. ", 1)
				},
				wantTopic: "步骤顺序",
			},
			{
				name: "collect_after_final_check",
				mutate: func(s string) string {
					return strings.Replace(s,
						"执行 `harness check collect` 或 `harness check collect --json`，整体汇总不支持 `--lang`，不重跑测试。成功后依次运行 `harness check smoke` 和 `harness check`。",
						"先依次运行 `harness check smoke` 和 `harness check`，再执行 `harness check collect` 或 `harness check collect --json`，整体汇总不支持 `--lang`，不重跑测试。",
						1)
				},
				wantTopic: "步骤顺序",
			},
			{
				name: "smoke_before_collect",
				mutate: func(s string) string {
					return strings.Replace(s,
						"执行 `harness check collect` 或 `harness check collect --json`，整体汇总不支持 `--lang`，不重跑测试。成功后依次运行 `harness check smoke` 和 `harness check`。",
						"先执行 `harness check smoke`，再执行 `harness check collect` 或 `harness check collect --json`（整体汇总不支持 `--lang`，不重跑测试），最后执行 `harness check`。",
						1)
				},
				wantTopic: "步骤顺序",
			},
			{
				name: "code_block_final_check_before_smoke",
				mutate: func(s string) string {
					return s + "\n```bash\nharness check\nharness check smoke\n```\n"
				},
				wantTopic: "步骤顺序",
			},
			{
				name: "code_block_smoke_before_collect",
				mutate: func(s string) string {
					return s + "\n```bash\nharness check smoke\nharness check collect\nharness check\n```\n"
				},
				wantTopic: "步骤顺序",
			},
			{"multi_block_smoke_before_collect", func(s string) string {
				return s + "\n```bash\nharness check smoke\n```\n\n```bash\nharness check collect\n```\n"
			}, "步骤顺序"},
			{"inline_smoke_before_collect", func(s string) string {
				return s + "\n示例：依次执行 `harness check smoke`、`harness check collect` 和 `harness check`。\n"
			}, "步骤顺序"},
			{"inline_final_check_before_smoke", func(s string) string {
				return s + "\n示例：先执行 `harness check`，再执行 `harness check smoke`。\n"
			}, "步骤顺序"},
			{"extra_section_inline_inversion", func(s string) string {
				return s + "\n## 示例\n\n依次执行 `harness check smoke` 再执行 `harness check collect`。\n"
			}, "步骤顺序"},
			{
				name: "prose_vs_command_example_lang_flag",
				mutate: func(s string) string {
					return s + "\n```bash\nharness check collect --json --lang=go\n```\n"
				},
				wantTopic: "--lang",
			},
			{
				name: "prose_vs_command_example_lang_before_collect",
				mutate: func(s string) string {
					return s + "\n示例：`harness check --lang go collect`\n"
				},
				wantTopic: "--lang",
			},
			{
				name: "prose_vs_rerun_contradiction",
				mutate: func(s string) string {
					return s + "\n补充说明：汇总步骤会自动执行测试并校验报告。\n"
				},
				wantTopic: "不重跑测试",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				d := initMultiLangUpgradeRepo(t, "github")
				mutated := tc.mutate(orig)
				if mutated == orig {
					t.Fatalf("%s: 变异未生效", tc.name)
				}
				writeFile(t, d, langDoc, mutated)
				r23CommitAll(t, d, "mutated-"+tc.name)

				// 预演与正式升级均须定位来源路径与差异主题，且不改写用户语言文档
				for _, flags := range [][]string{
					{"upgrade", "--ci-version", "0.23.0", "--dry-run", "--json"},
					{"upgrade", "--ci-version", "0.23.0", "--json"},
				} {
					r := r23MustRun(t, d, flags...)
					res := decodeUpgradeGuidance(t, r.Stdout)
					matched := false
					for _, g := range res.Guidance {
						if g.Path == langDoc && strings.Contains(g.Topic, tc.wantTopic) && strings.Contains(g.Skill, "/SKILL.md") {
							matched = true
							break
						}
					}
					if !matched {
						t.Fatalf("%s (flags=%v): 未定位 path=%s topic含%q，实际 %+v", tc.name, flags, langDoc, tc.wantTopic, res.Guidance)
					}
				}
				if readFile(t, d, langDoc) != mutated {
					t.Fatalf("%s: 正式升级不得覆盖项目语言文档", tc.name)
				}
			})
		}
	})

	t.Run("B1_historical_upgrade_preserves_custom_bytes_approvals_idempotency_and_rollback", func(t *testing.T) {
		f, err := os.Open(filepath.Join(repoRoot, "internal/app/testdata/upgrade263/projects.json.gz"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		z, err := gzip.NewReader(f)
		if err != nil {
			t.Fatal(err)
		}
		defer z.Close()
		var old struct {
			Files    map[string]string
			Projects map[string]map[string]string
		}
		if err := json.NewDecoder(z).Decode(&old); err != nil {
			t.Fatal(err)
		}

		project := old.Projects["github/go,python"]
		if len(project) == 0 {
			t.Fatal("缺少真实旧版 github/go,python 历史样本")
		}
		d := t.TempDir()
		r23Git(t, d, "init", "-q", "-b", "main")
		for p, h := range project {
			writeFile(t, d, p, old.Files[h])
		}
		const langDoc = "docs/lang/go.md"
		custom := readFile(t, d, langDoc) + "\n# 用户定制注记\n"
		writeFile(t, d, langDoc, custom)
		writeFile(t, d, "docs/PRD.md", fixtureStandardPRD)
		writeFile(t, d, "docs/architecture/overview.md", fixtureArchOverview)
		writeFile(t, d, "docs/architecture/modules/MOD-01-core.md", fixtureArchMod01)
		writeFile(t, d, "docs/tasks.md", fixtureTasks)
		writeFile(t, d, "go.mod", "module fixture\n\ngo 1.22\n")
		writeFile(t, d, "internal/core/core.go", "package core\n\n// harness:IF-001\nfunc Ping() string { return \"ok\" }\n")
		r23MustRun(t, d, "snapshot")
		mustApprove(t, d, "prd", "MOD-01", "IF-001", "T-001")
		r23CommitAll(t, d, "historical-base")
		lockBefore := readFile(t, d, "harness.lock")

		// 1. 只读预演：有 guidance 且工作区零改动
		prev := r23MustRun(t, d, "upgrade", "--ci-version", "0.23.0", "--dry-run", "--json")
		prevRes := decodeUpgradeGuidance(t, prev.Stdout)
		if len(prevRes.Guidance) == 0 || r24GitOut(t, d, "status", "--porcelain") != "" {
			t.Fatalf("预演应只读并提示旧语言文档差异：%+v", prevRes)
		}

		// 2. 正式升级：保留用户定制字节、既有批准有效
		up1 := r23MustRun(t, d, "upgrade", "--ci-version", "0.23.0", "--json")
		up1Res := decodeUpgradeGuidance(t, up1.Stdout)
		if !up1Res.Applied || len(up1Res.Guidance) == 0 {
			t.Fatalf("首次升级应应用并返回指引差异：%+v", up1Res)
		}
		if readFile(t, d, langDoc) != custom {
			t.Fatal("升级改写了用户定制语言文档字节")
		}
		wantPass(t, checkJSON(t, d, "approve"))
		r23CommitAll(t, d, "upgraded")

		// 3. 重复升级幂等（applied=false）
		up2 := r23MustRun(t, d, "upgrade", "--ci-version", "0.23.0", "--json")
		up2Res := decodeUpgradeGuidance(t, up2.Stdout)
		if up2Res.Applied {
			t.Fatalf("重复升级应保持幂等 applied=false：%+v", up2Res)
		}

		// 4. 回退恢复旧清单并保留用户文档与批准状态
		r23MustRun(t, d, "upgrade", "--rollback")
		if readFile(t, d, ".harness/manifest.json") != old.Files[project[".harness/manifest.json"]] {
			t.Fatal("回退未恢复旧升级清单")
		}
		if readFile(t, d, langDoc) != custom || readFile(t, d, "harness.lock") != lockBefore {
			t.Fatal("回退未完整保留用户定制文档或既有批准锁文件")
		}
	})
}
