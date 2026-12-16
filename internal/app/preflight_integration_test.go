package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreflight_IF_073(t *testing.T) {
	dir := cascadeRepo(t)
	defEdit(t, dir, "docs/PRD.md", "正常流程。", "接口单元测试改动。")
	rep, err := Preflight(dir, "prd", false)
	if err != nil {
		t.Fatalf("Preflight 失败：%v", err)
	}
	if rep.Nothing || len(rep.Violations) != 0 || len(rep.Digest) != 8 {
		t.Fatalf("Preflight(IF-073) 返回异常：%+v", rep)
	}
	if _, err := Preflight(dir, "NO-SUCH-TARGET", false); err == nil {
		t.Fatal("不存在的目标应返回错误")
	}
}

func TestPreflight_AC_074_1_N1_N2(t *testing.T) {
	dir := cascadeRepo(t)
	defEdit(t, dir, "docs/PRD.md", "正常流程。", "正常下单流程。")
	lockBefore, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))

	rep, err := Preflight(dir, "prd", false)
	if err != nil {
		t.Fatalf("Preflight 失败：%v", err)
	}
	if rep.Nothing || len(rep.Violations) != 0 || len(rep.Digest) != 8 {
		t.Fatalf("预检应通过并返回 8 位校验码：%+v", rep)
	}
	if rep.Summary.Total == 0 || rep.Summary.Modified == 0 {
		t.Fatalf("应统计修改单位数：%+v", rep.Summary)
	}
	if rep.Command != "harness approve prd" || !strings.Contains(rep.Disclaimer, "未写入 harness.lock") {
		t.Fatalf("命令或免责声明不符：%+v", rep)
	}
	lockAfter, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))
	if !bytes.Equal(lockBefore, lockAfter) {
		t.Fatal("Preflight 不得修改 harness.lock")
	}

	// 验证 JSON 与文本一致（AC-074-1/N2）
	rawJSON, err := json.Marshal(rep)
	if err != nil {
		t.Fatal(err)
	}
	txt := FormatPreflightText(rep)
	for _, want := range []string{rep.Digest, rep.Command, rep.Disclaimer, "FR-001", "预检通过"} {
		if !strings.Contains(txt, want) {
			t.Errorf("文本输出缺少 %q：\n%s", want, txt)
		}
	}
	if !strings.Contains(string(rawJSON), rep.Digest) || !strings.Contains(string(rawJSON), `"FR-001"`) {
		t.Fatalf("JSON 报告内容不符：%s", rawJSON)
	}
}

func TestPreflight_AC_074_1_E1_BlockingRules(t *testing.T) {
	dir := cascadeRepo(t)
	// 1. 修改上游 FR-001（未批准），预检下游 MOD-01 应因上游失效硬阻断（approve.01）
	defEdit(t, dir, "docs/PRD.md", "正常流程。", "上游改动。")
	lockBefore, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))
	rep, err := Preflight(dir, "MOD-01", false)
	if err != nil {
		t.Fatalf("Preflight 不应返回内部错误：%v", err)
	}
	if len(rep.Violations) == 0 || rep.Violations[0].Rule != "approve.01" {
		t.Fatalf("上游未批应被 approve.01 硬阻断：%+v", rep.Violations)
	}

	// 2. 未来版本 Active 需求缺少 B/E 用例，应触发 AC-065-3 / prd.07 阻断
	defEdit(t, dir, "docs/PRD.md", "  - AC-001-1/E1: 异常\n", "  - AC-001-1/E1: 异常\n\n### FR-002 未来能力\n- Status: Active\n- Release: 2\n- Priority: P1\n\n- AC-002-1: 仅写 N 用例。\n  - AC-002-1/N1: 正常\n")
	rep2, err := Preflight(dir, "FR-002", false)
	if err != nil {
		t.Fatalf("Preflight(FR-002) 内部错误：%v", err)
	}
	foundPrd07 := false
	for _, v := range rep2.Violations {
		if v.Rule == "prd.07" {
			foundPrd07 = true
		}
	}
	if !foundPrd07 {
		t.Fatalf("未来版本缺 B/E 用例应触发 prd.07 阻断：%+v", rep2.Violations)
	}
	lockAfter, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))
	if !bytes.Equal(lockBefore, lockAfter) {
		t.Fatal("阻断预检不应改动 harness.lock")
	}
}

func TestPreflight_AC_074_1_B1_NothingPendingAndActiveSnap(t *testing.T) {
	dir := cascadeRepo(t)
	// 创建活跃命令前快照，Preflight 必须立即返回而不等待 .harness/snap/
	if err := os.MkdirAll(filepath.Join(dir, ".harness", "snap", "active-sess"), 0o755); err != nil {
		t.Fatal(err)
	}
	rep, err := Preflight(dir, "prd", false)
	if err != nil {
		t.Fatalf("Preflight 不应报错：%v", err)
	}
	if !rep.Nothing || rep.Digest != "" {
		t.Fatalf("全部已批准时应返回 Nothing=true：%+v", rep)
	}
	if !strings.Contains(FormatPreflightText(rep), "没有待批准的内容") {
		t.Fatalf("文本输出应提示没有待批准内容：%s", FormatPreflightText(rep))
	}
}

func TestPreflight_AC_074_2_N1_E1_B1_DigestConsistencyAndDrift(t *testing.T) {
	dir := cascadeRepo(t)
	defEdit(t, dir, "docs/architecture/overview.md", "- Coverage: 80", "- Coverage: 85")

	// 1. 级联预检与级联批准的 8 位校验码完全一致（AC-074-2/N1 & B1）
	repCasc, err := Preflight(dir, "MOD-01", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(repCasc.Digest) != 8 || repCasc.Summary.Cascade == 0 || repCasc.Command != "harness approve --cascade MOD-01" {
		t.Fatalf("级联预检结果异常：%+v", repCasc)
	}
	termCheck := &defTerm{interactive: true, confirm: false, identity: "human"}
	_ = ApproveCascade(dir, "MOD-01", termCheck)
	if !strings.Contains(termCheck.prompt, "批次校验码："+repCasc.Digest) {
		t.Fatalf("ApproveCascade 提示中的批次校验码应与 Preflight 一致(%s)，实际：\n%s", repCasc.Digest, termCheck.prompt)
	}

	// 2. 预检后修改 1 个字符，真实 Approve 重算产生不同校验码（AC-074-2/E1）
	defEdit(t, dir, "docs/architecture/overview.md", "- Coverage: 85", "- Coverage: 86")
	termDrift := &defTerm{interactive: true, confirm: true, identity: "human"}
	if err := ApproveCascade(dir, "MOD-01", termDrift); err != nil {
		t.Fatalf("ApproveCascade 应成功：%v", err)
	}
	if strings.Contains(termDrift.prompt, "批次校验码："+repCasc.Digest) {
		t.Fatalf("内容漂移后真实批准的校验码必须不同于旧预检码 %s：\n%s", repCasc.Digest, termDrift.prompt)
	}
	if !strings.Contains(termDrift.prompt, "批次校验码：") {
		t.Fatalf("真实批准提示必须包含批次校验码：\n%s", termDrift.prompt)
	}
	// 确认批准后已升级为 v3 锁文件并生成压缩正文快照
	if _, err := os.Stat(filepath.Join(dir, ".harness", "approved-texts.json.gz")); err != nil {
		t.Fatalf("Approve 后应写出 .harness/approved-texts.json.gz：%v", err)
	}
}
