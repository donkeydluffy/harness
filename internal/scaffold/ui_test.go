package scaffold

import (
	"testing"

	"github.com/donkeydluffy/harness/internal/design"
)

func TestTokenSkeleton_IF_058(t *testing.T) {
	tk, errs := design.Parse(TokenSkeleton())
	if errs != nil {
		t.Fatalf("骨架不是合法的 token 文件：%v", errs)
	}
	if len(tk.Pairs) == 0 {
		t.Fatal("骨架应含对比度组合")
	}
	if f := design.CheckContrast(tk); len(f) > 0 {
		t.Errorf("骨架的对比度组合不满足 AA：%+v", f)
	}
	for _, p := range []string{"color.text", "font-size.body", "spacing.2", "radius.md", "shadow.card"} {
		if _, ok := tk.Get(p); !ok {
			t.Errorf("骨架缺少示例 token %s", p)
		}
	}
}
