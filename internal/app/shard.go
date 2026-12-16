package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// ShardOptions 控制 PRD 分片维度与写盘选项（IF-076，ADR-047）。
type ShardOptions struct {
	By     string // release（默认）或 group
	DryRun bool
	Force  bool
}

// ShardPlan 描述 PRD 分片映射：分片相对路径 -> 按序迁移的 FR 编号（IF-076）。
type ShardPlan struct {
	Files map[string][]string `json:"files"`
}

type shardEntity struct {
	id      string
	startLn int
	endLn   int
	raw     string
	bucket  string
	label   string
}

var nonSlugRe = regexp.MustCompile(`[^a-z0-9-]+`)

// ShardPRD 按维度拆分 docs/PRD.md 中的 FR 条目至 docs/prd/<分片名>.md，
// 并在 docs/PRD.md 写入分片索引表；按原文逐行迁移确保每个 FR-n 规范化哈希不变（IF-076，AC-075-3）。
//
// harness:IF-076
func ShardPRD(root string, opt ShardOptions) (ShardPlan, error) {
	by := strings.TrimSpace(opt.By)
	if by == "" {
		by = "release"
	}
	if by != "release" && by != "group" {
		return ShardPlan{}, fmt.Errorf("不支持的分片维度 %q，支持：release, group", by)
	}
	s, err := workspace.Load(root, workspace.LoadOptions{})
	if err != nil {
		return ShardPlan{}, err
	}
	prdDoc := s.Doc(workspace.PRDIndex)
	if prdDoc == nil {
		return ShardPlan{}, fmt.Errorf("缺少 %s", workspace.PRDIndex)
	}

	plan := ShardPlan{Files: map[string][]string{}}
	buckets := map[string][]shardEntity{}
	labels := map[string]string{}
	var migrated []shardEntity
	for _, e := range prdDoc.Entities {
		if e.Kind != "FR" {
			continue
		}
		bucket, label := shardBucket(by, e.ID, e.Fields)
		rawTrim := strings.TrimRight(e.Raw, "\n")
		se := shardEntity{
			id:      e.ID,
			startLn: e.Line,
			endLn:   e.Line + len(strings.Split(rawTrim, "\n")) - 1,
			raw:     rawTrim,
			bucket:  bucket,
			label:   label,
		}
		migrated = append(migrated, se)
		buckets[bucket] = append(buckets[bucket], se)
		labels[bucket] = label
		plan.Files[bucket] = append(plan.Files[bucket], e.ID)
	}
	if len(migrated) == 0 {
		return plan, nil
	}

	paths := make([]string, 0, len(plan.Files))
	for rel := range plan.Files {
		paths = append(paths, rel)
	}
	sort.Strings(paths)

	// 检查目标冲突（AC-075-3/E1）
	if !opt.Force {
		for _, rel := range paths {
			if _, statErr := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); statErr == nil {
				return ShardPlan{}, fmt.Errorf("目标分片文件已存在：%s（如需覆盖请加 --force）", rel)
			}
		}
	}
	if opt.DryRun {
		return plan, nil
	}

	// 1. 写出各个分片文件（原文逐行复制，保持 FR-n 规范化哈希不变）
	for _, rel := range paths {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return ShardPlan{}, err
		}
		var b strings.Builder
		fmt.Fprintf(&b, "# PRD 功能需求分片：%s\n\n- Status: Draft\n\n", labels[rel])
		for i, se := range buckets[rel] {
			if i > 0 {
				b.WriteString("\n\n")
			}
			b.WriteString(se.raw)
		}
		b.WriteString("\n")
		if err := os.WriteFile(full, []byte(b.String()), 0o644); err != nil {
			return ShardPlan{}, err
		}
	}

	// 2. 更新 docs/PRD.md：移除已迁移 FR 段落并在首个 FR 位置写入分片索引表
	remove := map[int]bool{}
	firstLn := migrated[0].startLn
	for _, se := range migrated {
		for ln := se.startLn; ln <= se.endLn; ln++ {
			remove[ln] = true
		}
	}
	var idxTable strings.Builder
	idxTable.WriteString("功能需求已拆分至分片文件：\n\n| 分片文件 | 包含需求 |\n|---|---|\n")
	for _, rel := range paths {
		fmt.Fprintf(&idxTable, "| `%s` | %s |\n", rel, strings.Join(plan.Files[rel], ", "))
	}

	var outLines []string
	inserted := false
	for i, line := range prdDoc.Lines {
		ln := i + 1
		if ln == firstLn && !inserted {
			outLines = append(outLines, strings.Split(strings.TrimRight(idxTable.String(), "\n"), "\n")...)
			inserted = true
		}
		if !remove[ln] {
			outLines = append(outLines, line)
		}
	}
	newPRD := collapseBlankLines(outLines)
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(workspace.PRDIndex)), []byte(newPRD), 0o644); err != nil {
		return ShardPlan{}, err
	}
	return plan, nil
}

func shardBucket(by, id string, fields map[string]string) (rel, label string) {
	if by == "group" {
		if g := slugify(fields["Group"]); g != "" {
			return fmt.Sprintf("docs/prd/group-%s.md", g), fields["Group"]
		}
		if d := slugify(fields["Domain"]); d != "" {
			return fmt.Sprintf("docs/prd/domain-%s.md", d), fields["Domain"]
		}
		num, _ := strconv.Atoi(strings.TrimPrefix(id, "FR-"))
		batch := (num-1)/20 + 1
		if batch < 1 {
			batch = 1
		}
		return fmt.Sprintf("docs/prd/group-%02d.md", batch), fmt.Sprintf("Group %02d", batch)
	}
	r := strings.TrimSpace(fields["Release"])
	if n, err := strconv.Atoi(r); err == nil && n > 0 {
		return fmt.Sprintf("docs/prd/release-%d.md", n), fmt.Sprintf("Release %d", n)
	}
	return "docs/prd/release-misc.md", "Misc"
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonSlugRe.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}
