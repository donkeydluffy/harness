package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestShardPRD_IF_076(t *testing.T) {
	dir := archiveFixture(t, false)
	if _, err := ShardPRD(dir, ShardOptions{By: "invalid"}); err == nil {
		t.Fatal("不支持的分片维度应报错")
	}
	plan, err := ShardPRD(dir, ShardOptions{By: "group", DryRun: true})
	if err != nil || len(plan.Files) == 0 {
		t.Fatalf("按 group 维度 DryRun 失败：%v %+v", err, plan)
	}
}

func TestShardPRD_AC_075_3_N1(t *testing.T) {
	dir := archiveFixture(t, false)
	plan, err := ShardPRD(dir, ShardOptions{By: "release"})
	if err != nil {
		t.Fatalf("ShardPRD 失败：%v", err)
	}
	if len(plan.Files["docs/prd/release-1.md"]) != 1 || len(plan.Files["docs/prd/release-2.md"]) != 1 {
		t.Fatalf("分片映射异常：%+v", plan.Files)
	}
	// 验证 harness check prd 0 违规
	rep, err := Check(dir, CheckOptions{Rules: []string{"prd"}})
	if err != nil || len(rep.Violations) > 0 {
		t.Fatalf("分片后 prd 检查应 0 违规：err=%v violations=%+v", err, rep.Violations)
	}
	// 验证既有已批准的 FR-001 与 FR-002 批准状态未失效（哈希完全保持不变）
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	states := approval.Evaluate(s)
	for _, id := range []string{"FR-001", "FR-002"} {
		if st := states[id]; st.State != approval.Approved {
			t.Errorf("分片后 %s 批准状态不应失效，实际：%+v", id, st)
		}
	}
	// 验证 docs/PRD.md 包含分片索引表
	prdText, _ := os.ReadFile(filepath.Join(dir, "docs/PRD.md"))
	if !strings.Contains(string(prdText), "`docs/prd/release-1.md`") || !strings.Contains(string(prdText), "`docs/prd/release-2.md`") {
		t.Fatalf("docs/PRD.md 缺少分片索引：\n%s", prdText)
	}
}

func TestShardPRD_AC_075_3_B1(t *testing.T) {
	dir := archiveFixture(t, false)
	before, _ := os.ReadFile(filepath.Join(dir, "docs/PRD.md"))
	plan, err := ShardPRD(dir, ShardOptions{By: "release", DryRun: true})
	if err != nil || len(plan.Files) != 2 {
		t.Fatalf("DryRun 分片映射异常：err=%v plan=%+v", err, plan)
	}
	if _, err := os.Stat(filepath.Join(dir, "docs/prd/release-1.md")); !os.IsNotExist(err) {
		t.Fatal("DryRun 不得创建分片文件")
	}
	after, _ := os.ReadFile(filepath.Join(dir, "docs/PRD.md"))
	if string(before) != string(after) {
		t.Fatal("DryRun 不得修改 docs/PRD.md")
	}
}

func TestShardPRD_AC_075_3_E1(t *testing.T) {
	dir := archiveFixture(t, false)
	existing := filepath.Join(dir, "docs/prd/release-1.md")
	if err := os.MkdirAll(filepath.Dir(existing), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(existing, []byte("# 已有分片\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ShardPRD(dir, ShardOptions{By: "release"}); err == nil || !strings.Contains(err.Error(), "已存在") {
		t.Fatalf("目标分片已存在且未传 --force 时应拒绝覆盖，实际：%v", err)
	}
	// 传 Force=true 时允许覆盖
	if _, err := ShardPRD(dir, ShardOptions{By: "release", Force: true}); err != nil {
		t.Fatalf("Force=true 应允许覆盖：%v", err)
	}
}
