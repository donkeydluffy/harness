package scaffold_test

import (
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/scaffold"
)

func TestMerge3_IF_094(t *testing.T) {
	base := []byte("# Title v1\nline2\nline3\nline4\n")

	// 1. 非重叠修改：上游改头部、本地尾部加注释，三方合并同时保留（AC-090-2/N1）
	ours := []byte("# Title v1\nline2\nline3\nline4\n# local note\n")
	theirs := []byte("# Title v2\nline2\nline3\nline4\n")
	res := scaffold.Merge3(base, ours, theirs)
	if res.Conflicted {
		t.Fatalf("expected clean non-overlapping merge, got conflict: %+v", res)
	}
	want := "# Title v2\nline2\nline3\nline4\n# local note\n"
	if string(res.Content) != want || !strings.Contains(res.Summary, "三方合并成功") {
		t.Fatalf("unexpected merged content:\ngot:\n%q\nwant:\n%q\nsummary=%q", string(res.Content), want, res.Summary)
	}

	// 2. 相同修改收敛：双方改同一行成相同内容 + 本地另增尾部注释
	oursConv := []byte("# Title v2\nline2\nline3\nline4\n# local note\n")
	resConv := scaffold.Merge3(base, oursConv, theirs)
	if resConv.Conflicted || string(resConv.Content) != want {
		t.Fatalf("expected convergent merge without conflict: %+v", resConv)
	}

	// 3. 重叠行级冲突：返回 Conflicted=true、Content=nil 且报告行号，不含破坏性标记（AC-090-2/E1）
	oursConflict := []byte("# Title user-custom\nline2\nline3\nline4\n")
	resConf := scaffold.Merge3(base, oursConflict, theirs)
	if !resConf.Conflicted || resConf.Content != nil || len(resConf.ConflictLines) != 1 || resConf.ConflictLines[0] != "L1" {
		t.Fatalf("expected conflict on L1 with nil content, got: %+v", resConf)
	}

	// 4. 同位置双侧不同插入冲突
	oursIns := []byte("# Title v1\nline2\nline3\nline4\n# user A\n")
	theirsIns := []byte("# Title v1\nline2\nline3\nline4\n# upstream B\n")
	resIns := scaffold.Merge3(base, oursIns, theirsIns)
	if !resIns.Conflicted || resIns.Content != nil || len(resIns.ConflictLines) == 0 {
		t.Fatalf("expected conflict on divergent tail insertion: %+v", resIns)
	}

	// 5. 多行重叠区段冲突（报告 L1-L2）
	oursMulti := []byte("u1\nu2\nline3\nline4\n")
	theirsMulti := []byte("t1\nt2\nline3\nline4\n")
	resMulti := scaffold.Merge3(base, oursMulti, theirsMulti)
	if !resMulti.Conflicted || len(resMulti.ConflictLines) != 1 || resMulti.ConflictLines[0] != "L1-L2" {
		t.Fatalf("expected L1-L2 conflict, got %+v", resMulti)
	}

	// 6. 单侧修改与 CRLF 兼容、空文件边界
	if r := scaffold.Merge3(base, base, theirs); r.Conflicted || string(r.Content) != string(theirs) {
		t.Fatalf("theirs-only merge failed: %+v", r)
	}
	if r := scaffold.Merge3(base, ours, base); r.Conflicted || string(r.Content) != string(ours) {
		t.Fatalf("ours-only merge failed: %+v", r)
	}
	if r := scaffold.Merge3(base, theirs, theirs); r.Conflicted || string(r.Content) != string(theirs) {
		t.Fatalf("identical sides failed: %+v", r)
	}
	crlfBase := []byte("# Title v1\r\nline2\r\nline3\r\nline4\r\n")
	crlfOurs := []byte("# Title v1\r\nline2\r\nline3\r\nline4\r\n# crlf note\r\n")
	if r := scaffold.Merge3(crlfBase, crlfOurs, theirs); r.Conflicted || string(r.Content) != "# Title v2\nline2\nline3\nline4\n# crlf note\n" {
		t.Fatalf("CRLF merge failed: %+v", r)
	}
	if r := scaffold.Merge3(nil, nil, []byte("new\n")); r.Conflicted || string(r.Content) != "new\n" {
		t.Fatalf("empty base/ours merge failed: %+v", r)
	}
	if r := scaffold.Merge3([]byte("x\n"), nil, nil); r.Conflicted || len(r.Content) != 0 {
		t.Fatalf("both deleted failed: %+v", r)
	}
}
