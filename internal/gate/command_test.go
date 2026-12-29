package gate

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestWriteTargets_IF_017(t *testing.T) {
	cases := []struct {
		args []string
		want []string
	}{
		{nil, nil},
		{[]string{"tee", "-a", "a.txt", "b.txt"}, []string{"a.txt", "b.txt"}},
		{[]string{"/bin/rm", "-f", "x"}, []string{"x"}},
		{[]string{"cp", "-r", "src", "dst"}, []string{"dst"}},
		{[]string{"cp"}, nil},
		{[]string{"mv", "a", "b"}, []string{"a", "b"}},
		{[]string{"sed", "-i", "", "s/a/b/", "f.go"}, []string{"f.go"}},
		{[]string{"sed", "-e", "s/a/b/", "--in-place=.bak", "g.go"}, []string{"g.go"}},
		{[]string{"sed", "-i", "--expression", "s/a/b/", "-f", "x.sed", "h.go"}, []string{"h.go"}},
		{[]string{"sed", "s/a/b/", "f.go"}, nil}, // 没有 -i 时只输出到标准输出
		{[]string{"git", "checkout", "main", "--", "a.go"}, []string{"a.go"}},
		{[]string{"git", "restore", "--staged", "b.go"}, []string{"b.go"}},
		{[]string{"git", "checkout", "main"}, nil},
		{[]string{"ls", "-l"}, nil},
	}
	for _, c := range cases {
		if got := writeTargets(c.args); !reflect.DeepEqual(got, c.want) {
			t.Errorf("writeTargets(%q) = %q，期望 %q", c.args, got, c.want)
		}
	}
}

func TestRegenRemovals_IF_017(t *testing.T) {
	s := load(t, project(t, map[string]string{".github/workflows/harness.yml": "x\n"}))
	if got := regenRemovals(s, "rm -f .github/workflows/harness.yml"); !got[".github/workflows/harness.yml"] || len(got) != 1 {
		t.Fatalf("删除生成文件应被识别：%v", got)
	}
	for _, cmd := range []string{
		"rm -r .github/workflows/harness.yml", // 其他选项
		"rm docs/PRD.md",                      // 不是生成文件
		"rm .github/workflows/*.yml",          // 通配符
		"rm -f",                               // 没有路径
		"rm a; rm b",                          // 多条命令
		"X=1 rm .gitlab-ci.yml",               // 带赋值
		"cat .gitlab-ci.yml",                  // 不是 rm
		"rm .gitlab-ci.yml > out",             // 带重定向
		"rm 'unterminated",                    // 解析失败
	} {
		if got := regenRemovals(s, cmd); got != nil {
			t.Errorf("%s 不应被识别为删除生成文件：%v", cmd, got)
		}
	}
}

func TestSnapshotRestore_IF_018(t *testing.T) {
	big := strings.Repeat("x", maxCopy+1)
	dir := project(t, map[string]string{"keep.txt": "原内容\n", "gone.txt": "将被删除\n", "big.bin": big})
	if changes, err := After(dir, "s1", func(string) bool { return false }); err != nil || changes != nil {
		t.Fatalf("没有命令前快照时应返回空：%v %v", changes, err)
	}
	if err := Before(dir, "s1"); err != nil {
		t.Fatal(err)
	}
	os.Remove(filepath.Join(dir, "gone.txt"))
	os.WriteFile(filepath.Join(dir, "big.bin"), []byte(big+"y"), 0o644)
	os.WriteFile(filepath.Join(dir, "new.txt"), []byte("新文件\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("改动\n"), 0o644)
	changes, err := After(dir, "s1", func(p string) bool { return p == "keep.txt" })
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Change{}
	for _, c := range changes {
		got[c.Path] = c
	}
	if c := got["gone.txt"]; c.Action != "deleted" || !c.Restored {
		t.Errorf("被删除的文件应恢复：%+v", c)
	}
	if c := got["new.txt"]; c.Action != "created" || !c.Restored {
		t.Errorf("新建的文件应删除：%+v", c)
	}
	if c := got["big.bin"]; c.Restored || !strings.Contains(c.Reason, "1 MiB") {
		t.Errorf("超过 1 MiB 的文件无法恢复：%+v", c)
	}
	if c := got["keep.txt"]; c.Reason != "允许" {
		t.Errorf("允许的改动应保留：%+v", c)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "gone.txt")); string(b) != "将被删除\n" {
		t.Errorf("恢复内容：%q", b)
	}
}

func TestGitHookBypass_AC_068_5(t *testing.T) {
	s := load(t, project(t, map[string]string{"harness.lock": `{"version": 2}`}))
	denied := []string{
		`git commit --no-verify -m "x"`,
		`git commit -n -m "x"`,
		`git commit -anm "x"`,
		`git commit -am "x" -n`,
		`git -c core.hooksPath=/tmp commit -m "x"`,
		`git -c core.hooksPath=/dev/null commit -m "x"`,
		`git -C sub commit --no-verify -m "x"`,
	}
	for _, cmd := range denied {
		d := Decide(s, Request{Kind: Command, Command: cmd})
		if d.Allow || d.Rule != "gate.command" {
			t.Errorf("应拒绝 %q，实际：%+v", cmd, d)
		}
	}
	allowed := []string{
		`git commit -m "feat: add rule"`,
		`git commit -m "docs: explain --no-verify guard"`,
		`git commit -am "fix -n flag docs"`,
		`git status -s`,
	}
	for _, cmd := range allowed {
		d := Decide(s, Request{Kind: Command, Command: cmd})
		if !d.Allow {
			t.Errorf("应放行 %q，实际拒绝：%+v", cmd, d)
		}
	}
}

func TestGateApprovePreflight_AC_074_3_N1_E1(t *testing.T) {
	s := load(t, project(t, map[string]string{"harness.lock": `{"version": 2}`}))
	// AC-074-3/N1: harness preflight 与 harness approve --dry-run 均放行
	allowed := []string{
		"harness preflight prd",
		"harness preflight --cascade --json FR-001",
		"harness approve --dry-run prd",
		"harness approve --cascade --dry-run FR-001",
		"harness approve --dry-run=true prd",
		"go run ./cmd/harness approve --dry-run prd",
	}
	for _, cmd := range allowed {
		d := Decide(s, Request{Kind: Command, Command: cmd})
		if !d.Allow {
			t.Errorf("只读预检命令 %q 应放行，实际拒绝：%+v", cmd, d)
		}
	}
	// AC-074-3/E1: 不带 --dry-run 的 harness approve 必须拦截并提示改用 harness preflight
	denied := []string{
		"harness approve prd",
		"harness approve --cascade FR-001",
		"go run ./cmd/harness approve prd",
		"harness approve --dry-run=false prd",
		"harness approve -- --dry-run",
	}
	for _, cmd := range denied {
		d := Decide(s, Request{Kind: Command, Command: cmd})
		if d.Allow || d.Rule != "gate.protect" || !strings.Contains(d.Reason, "harness preflight") {
			t.Errorf("命令 %q 应被 gate.protect 拒绝并提示 harness preflight，实际：%+v", cmd, d)
		}
	}
}

func TestGateGuidedApproveAndWaitApprove_IF_017(t *testing.T) {
	s := load(t, project(t, map[string]string{"harness.lock": `{"version": 2}`}))
	// 无参 harness approve（含 --by-unit / --no-view）均须拦截（AC-082-3）
	for _, cmd := range []string{
		"harness approve",
		"harness approve --by-unit",
		"harness approve --no-view",
		"go run ./cmd/harness approve",
	} {
		d := Decide(s, Request{Kind: Command, Command: cmd})
		if d.Allow || d.Rule != "gate.protect" || !strings.Contains(d.Reason, "harness preflight") {
			t.Errorf("无参批准命令 %q 应被拒绝，实际：%+v", cmd, d)
		}
	}
	// 无参 preflight、无参 approve --dry-run 与只读 wait-approve 均应放行（AC-083-3）
	for _, cmd := range []string{
		"harness preflight",
		"harness preflight --by-unit --json",
		"harness approve --dry-run",
		"harness approve --dry-run --by-unit",
		"harness wait-approve",
		"harness wait-approve --timeout 5m --json",
		"go run ./cmd/harness wait-approve --timeout 10s",
	} {
		d := Decide(s, Request{Kind: Command, Command: cmd})
		if !d.Allow {
			t.Errorf("只读命令 %q 应放行，实际拒绝：%+v", cmd, d)
		}
	}
	if !IsReadOnlyWait("harness wait-approve --timeout 5m") || !IsReadOnlyWait("go run ./cmd/harness wait-approve") {
		t.Fatal("IsReadOnlyWait 应识别独立 wait-approve 命令")
	}
	if IsReadOnlyWait("harness wait-approve && rm -f x") || IsReadOnlyWait("harness preflight") {
		t.Fatal("IsReadOnlyWait 不应误判串联或非 wait-approve 命令")
	}
}

func TestGateUpgradeBoundary_IF_017(t *testing.T) {
	s := load(t, project(t, map[string]string{"harness.lock": `{"version": 2}`}))
	// 非 --dry-run 的 harness upgrade 全部由 gate.protect 拦截
	for _, cmd := range []string{
		"harness upgrade",
		"harness upgrade --force-managed",
		"harness upgrade --rollback",
		"harness upgrade --hooks-only",
		"harness upgrade --dry-run=false",
		"harness upgrade -- --dry-run",
		"go run ./cmd/harness upgrade",
	} {
		d := Decide(s, Request{Kind: Command, Command: cmd})
		if d.Allow || d.Rule != "gate.protect" || !strings.Contains(d.Reason, "harness upgrade --dry-run") {
			t.Errorf("写升级命令 %q 应被 gate.protect 拒绝，实际：%+v", cmd, d)
		}
	}
	// 只读 harness upgrade --dry-run 放行
	for _, cmd := range []string{
		"harness upgrade --dry-run",
		"harness upgrade --dry-run --diff --json",
		"harness upgrade --dry-run=true",
		"go run ./cmd/harness upgrade --dry-run --json",
	} {
		d := Decide(s, Request{Kind: Command, Command: cmd})
		if !d.Allow {
			t.Errorf("只读预演命令 %q 应放行，实际拒绝：%+v", cmd, d)
		}
	}
}

func TestStrictWait_IF_017(t *testing.T) {
	for _, cmd := range []string{"harness wait-approve --json --timeout '2s'", "go run ./cmd/harness wait-approve --timeout=1m"} {
		if !IsReadOnlyWait(cmd) {
			t.Error(cmd)
		}
	}
	for _, cmd := range []string{"./other/harness wait-approve", "go run ./other/harness wait-approve", "harness wait-approve &", "harness wait-approve > log", "harness wait-approve | cat", "harness wait-approve; harness approve", "harness wait-approve $(echo --json)", "harness wait-approve --timeout=$duration", "harness wait-approve --timeout=0s", "harness wait-approve --timeout", "harness wait-approve --x"} {
		if IsReadOnlyWait(cmd) {
			t.Error(cmd)
		}
	}
}

func TestSedWriteTargetsAndPrivacy_IF_017(t *testing.T) {
	s := load(t, project(t, map[string]string{"harness.lock": `{"version": 2}`, "docs/tasks.md": unapprovedTask}))
	const sentinel = "sed-secret-sentinel-264"

	confirmedCases := []struct {
		cmd        string
		wantRule   string
		wantTarget string
	}{
		{`sed -i '' 's/a/` + sentinel + `/g' other/b.go`, "gate.write", "other/b.go"},
		{`sed -i "" 's/a.*/` + sentinel + `/g' other/b.go`, "gate.write", "other/b.go"},
		{`sed -i .bak 's/a/` + sentinel + `/g' other/b.go`, "gate.write", "other/b.go"},
		{`sed -i bak 's/a/` + sentinel + `/g' other/b.go`, "gate.write", "other/b.go"},
		{`sed -i'' 's/a/` + sentinel + `/g' other/b.go`, "gate.write", "other/b.go"},
		{`sed -Ei '' 's/a/` + sentinel + `/g' other/b.go`, "gate.write", "other/b.go"},
		{`sed -i '' --file=x.sed other/b.go`, "gate.write", "other/b.go"},
		{`sed -i '' --file x.sed other/b.go`, "gate.write", "other/b.go"},
		{`sed -i '' -fx.sed other/b.go`, "gate.write", "other/b.go"},
		{`sed -i '' -es/a/` + sentinel + `/g other/b.go`, "gate.write", "other/b.go"},
		{`sed -i$EXT --quiet -l80 -- '/foo\/bar/s/a\/b/` + sentinel + `/g' other/b.go`, "gate.write", "other/b.go"},
		{`sed -i .bak -n --line-length 80 'y/ab/cd/' other/b.go`, "gate.write", "other/b.go"},
		{`sed -i .bak 's/a/` + sentinel + `/g' ./harness.lock`, "gate.protect", "harness.lock"},
		{`sed -i 's/a/b/' -- harness.lock`, "gate.protect", "harness.lock"},
		{`sed -i '1d' -- harness.lock`, "gate.protect", "harness.lock"},
		{`sed -i '1d' -- other/b.go`, "gate.write", "other/b.go"},
		{`sed -i '1d' -n harness.lock`, "gate.protect", "harness.lock"},
		{`sed -i bak -- 's/a/` + sentinel + `/g' other/b.go`, "gate.write", "other/b.go"},
		{`sed -i bak -e 's/a/` + sentinel + `/g' other/b.go`, "gate.write", "other/b.go"},
		{`sed -i bak --expression '1d' -l80 other/b.go`, "gate.write", "other/b.go"},
		{`sed -i bak --file=x.sed --line-length 80 other/b.go`, "gate.write", "other/b.go"},
		{`sed -i .bak -- '1c\` + sentinel + `' other/b.go`, "gate.write", "other/b.go"},
	}
	for _, tc := range confirmedCases {
		d := Decide(s, Request{Kind: Command, Command: tc.cmd})
		if d.Allow || d.Rule != tc.wantRule {
			t.Errorf("%s: rule=%q allow=%v，期望 %q", tc.cmd, d.Rule, d.Allow, tc.wantRule)
			continue
		}
		if d.Detail == nil || d.Detail.Target != tc.wantTarget {
			t.Errorf("%s: Detail.Target=%+v，期望 %q", tc.cmd, d.Detail, tc.wantTarget)
		}
	}

	// 无文件操作数的 BSD sed 不得把替换表达式当作写入目标误拦
	for _, cmd := range []string{
		`sed -i .bak 's/a/` + sentinel + `/g'`,
		`sed -i '' 's/a/` + sentinel + `/g'`,
	} {
		if d := Decide(s, Request{Kind: Command, Command: cmd}); !d.Allow {
			t.Errorf("%s 无目标文件时不应误拦：%+v", cmd, d)
		}
	}

	// 无法静态确认目标时保持拦截结论不变，但 Detail.Target 留空（未知）
	for _, cmd := range []string{
		`sed -i "$EXT" 's/a/` + sentinel + `/g' other/b.go`,
		`sed -i '' -e 's/a/b/' 's/old/` + sentinel + `/g'`,
		`sed -i --unknown-opt 's/a/` + sentinel + `/g' other/b.go`,
		`sed -i -X 's/a/` + sentinel + `/g' other/b.go`,
		`sed -i '' "$EXPR" other/b.go`,
		`sed -i '' -- "$EXPR" other/b.go`,
		`sed -i bak '1c` + sentinel + `' other/b.go`,
		`sed -i bak '1c` + sentinel + `'`,
		`sed -i bak '1c\` + sentinel + `'`,
		`sed -i bak '1,/` + sentinel + `/d'`,
		`sed -i bak '1c token.` + sentinel + `'`,
		`sed -i . '1c token.` + sentinel + `'`,
		`sed -i 1d '1c\` + sentinel + `'`,
		`sed -i bak -- '1c\` + sentinel + `' other/b.go`,
		`sed -e '1d' -i bak other/b.go`,
	} {
		d := Decide(s, Request{Kind: Command, Command: cmd})
		if d.Allow || d.Rule != "gate.write" || d.Detail == nil || d.Detail.Target != "" {
			t.Errorf("%s: 应被 gate.write 拦截且 Target 为空，实际 %+v", cmd, d)
		}
	}
	if d := Decide(s, Request{Kind: Command, Command: `sed -i '' --expression=s/a/b/ -l 80 other/b.go`}); d.Allow || d.Detail == nil || d.Detail.Target != "other/b.go" {
		t.Errorf("expected other/b.go: %+v", d)
	}
	if d := Decide(s, Request{Kind: Command, Command: `sed -i '1d' other/b.go`}); d.Allow || d.Detail == nil || d.Detail.Target != "other/b.go" {
		t.Errorf("expected confirmed other/b.go: %+v", d)
	}
	if d := Decide(s, Request{Kind: Command, Command: `sed -i '1d' other/b.go src/a.go`}); d.Allow || d.Rule != "gate.write" || d.Detail == nil || d.Detail.Target != "" {
		t.Errorf("multi-file ambiguous GNU sed must still block with unknown target: %+v", d)
	}
	if d := Decide(s, Request{Kind: Command, Command: `sed -i '' -- harness.lock`}); d.Allow || d.Rule != "gate.protect" || d.Detail == nil || d.Detail.Target != "" {
		t.Errorf("ambiguous empty-ext -- harness.lock must block with gate.protect and unknown target: %+v", d)
	}
	if d := Decide(s, Request{Kind: Command, Command: `sed -i --no-file-after`}); !d.Allow {
		t.Errorf("no operand after -i: %+v", d)
	}
	if hasAmbiguousBSDExt([]sedArg{{val: "a/b", static: true}, {val: "c", static: true}}, 0, false) ||
		hasAmbiguousBSDExt([]sedArg{{val: "bak", static: true}, {val: "--quiet", static: true}}, 0, false) {
		t.Error("hasAmbiguousBSDExt boundary")
	}
	if isSimpleSedCommand("") || !isSimpleSedCommand("1,2d") || !isSimpleSedCommand("$d") || isSimpleSedCommand("1z") ||
		isPlainTargetPath(sedArg{val: "/abs/p", static: true}) || isPlainTargetPath(sedArg{val: "bare", static: true}) || isPlainTargetPath(sedArg{val: "a\\b.go", static: true}) {
		t.Error("sed command/path helper boundary")
	}
	if parseSedWord(nil).static || isASCIIUint("") || isASCIIUint("1a") || isBSDInPlaceExt([]sedArg{{val: ".bak", static: true}}, 0, false) {
		t.Error("sed helper boundary")
	}
	if !looksLikeSedScript("1,2s/a/b/w out") || looksLikeSedScript("sa/b/c") || looksLikeSedScript("s/a/b") || looksLikeSedScript("s/a/b/main.go") || looksLikeSedScript("y/a/b/x") {
		t.Error("looksLikeSedScript boundary")
	}
	if d := Decide(s, Request{Kind: Command, Command: `cd sub && touch b.go`}); d.Allow || d.Detail == nil || d.Detail.Target != "sub/b.go" {
		t.Errorf("cd sub: %+v", d)
	}
	if d := Decide(s, Request{Kind: Command, Command: `cd - && touch b.go`}); !d.Allow {
		t.Errorf("cd -: %+v", d)
	}
}
