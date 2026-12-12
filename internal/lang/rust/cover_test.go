package rust

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// 一个函数 f（第 1 ~ 6 行）执行 3 次：第 3 行中间开始的分支区域未执行（该行仍按延续下来的计数算已执行，与 llvm-cov 一致），
// 第 4 行只有非入口区段、延续计数为 0；第 5 行开头是 gap 区域；main.rs 在项目根外。
const llvmJSON = `{"data":[{"files":[
 {"filename":"ROOT/src/lib.rs","segments":[
  [1,20,3,true,true,false],
  [3,9,0,true,true,false],
  [4,10,3,true,false,false],
  [5,1,0,true,true,true],
  [5,2,3,true,false,false],
  [6,2,0,false,false,false]]},
 {"filename":"/elsewhere/main.rs","segments":[[1,1,1,true,true,false]]}
]}],"type":"llvm.coverage.json.export"}`

func TestLLVMLines_IF_040(t *testing.T) {
	root := t.TempDir()
	executed, statements := llvmLines(root, []byte(strings.ReplaceAll(llvmJSON, "ROOT", root)))
	if got := statements["src/lib.rs"]; !reflect.DeepEqual(got, []int{1, 2, 3, 4, 5, 6}) {
		t.Errorf("含计数的行 = %v", statements)
	}
	if got := executed["src/lib.rs"]; !reflect.DeepEqual(got, []int{1, 2, 3, 5, 6}) {
		t.Errorf("已执行的行 = %v", executed)
	}
	if _, ok := statements["/elsewhere/main.rs"]; ok || len(statements) != 1 {
		t.Errorf("项目根外的文件应忽略：%v", statements)
	}
	if e, s := llvmLines(root, []byte("not json")); len(e) != 0 || len(s) != 0 {
		t.Error("无法解析的输出应返回空结果")
	}
}

const junitXML = `<?xml version="1.0" encoding="UTF-8"?>
<testsuites name="nextest-run" tests="4" failures="1">
  <testsuite name="api" tests="2">
    <testcase name="store::tests::save_IF_002" classname="api"/>
    <testcase name="store::tests::load_IF_003" classname="api"><failure message="panicked"/></testcase>
  </testsuite>
  <testsuite name="api::init" tests="2">
    <testcase name="init_AC_001_1_N1" classname="api::init"/>
    <testcase name="slow" classname="api::init"><skipped/></testcase>
  </testsuite>
</testsuites>`

func TestJUnitCases_IF_040(t *testing.T) {
	f := filepath.Join(t.TempDir(), "rust.xml")
	os.WriteFile(f, []byte(junitXML), 0o644)
	tests, failed := junitCases(f)
	if !failed || !reflect.DeepEqual(tests, []string{"init_AC_001_1_N1", "store::tests::load_IF_003", "store::tests::save_IF_002"}) {
		t.Errorf("junitCases = %v %v", tests, failed)
	}
	if tests, failed := junitCases(f + ".missing"); tests != nil || failed {
		t.Errorf("报告不存在时应为空：%v %v", tests, failed)
	}
}

// 用 PATH 上的替身 cargo 与 cargo-llvm-cov 验证命令参数、临时 JUnit 隔离与结果组装：
// Coverage 通过 --config-file 将 JUnit 写入临时目录，不覆盖或清空正式 .harness/reports/rust.xml（AC-069-2）。
func TestCoverage_IF_040(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(root, ".config"), 0o755)
	os.WriteFile(filepath.Join(root, ".config", "nextest.toml"), []byte("[profile.ci.junit]\npath = \"../../../.harness/reports/rust.xml\"\n"), 0o644)
	formalJUnit := filepath.Join(root, ".harness", "reports", "rust.xml")
	os.MkdirAll(filepath.Dir(formalJUnit), 0o755)
	const formalContent = `<testsuites><testsuite name="full"><testcase name="test_AC_001_1_N1"/><testcase name="test_EXT_01"/></testsuite></testsuites>`
	os.WriteFile(formalJUnit, []byte(formalContent), 0o644)
	os.WriteFile(filepath.Join(root, "llvm.json"), []byte(strings.ReplaceAll(llvmJSON, "ROOT", root)), 0o644)
	os.WriteFile(filepath.Join(root, "junit.xml"), []byte(junitXML), 0o644)
	script := `#!/bin/sh
echo "$@" > args.txt
cfg=""
prev=""
for a in "$@"; do
  if [ "$prev" = "--config-file" ]; then cfg="$a"; fi
  prev="$a"
done
store=$(sed -n 's/^dir = "\(.*\)"$/\1/p' "$cfg")
mkdir -p "$store/ci"
cp junit.xml "$store/ci/junit.xml"
cat llvm.json
`
	os.WriteFile(filepath.Join(bin, "cargo"), []byte(script), 0o755)
	os.WriteFile(filepath.Join(bin, "cargo-llvm-cov"), []byte("#!/bin/sh\n"), 0o755)
	t.Setenv("PATH", bin+":/bin:/usr/bin")
	t.Setenv("CARGO_TARGET_DIR", filepath.Join(t.TempDir(), "t"))
	t.Setenv("CARGO_LLVM_COV_TARGET_DIR", filepath.Join(t.TempDir(), "cov"))

	passed, tests, executed, statements, err := Lang{}.Coverage(root, "IF_002([^0-9]|$)")
	if err != nil || passed || len(tests) != 3 {
		t.Fatalf("有失败的测试时 passed 为 false：%v %v %v", passed, tests, err)
	}
	if !reflect.DeepEqual(executed["src/lib.rs"], []int{1, 2, 3, 5, 6}) || len(statements["src/lib.rs"]) != 6 {
		t.Errorf("覆盖率：%v %v", executed, statements)
	}
	args, _ := os.ReadFile(filepath.Join(root, "args.txt"))
	if !strings.Contains(string(args), "llvm-cov nextest --config-file ") ||
		!strings.Contains(string(args), "--profile ci --json --ignore-run-fail -E test(/IF_002([^0-9]|$)/)") {
		t.Errorf("参数 = %q", args)
	}
	// 正式报告文件必须保持完整，不得被覆盖或删除（AC-069-2）
	gotFormal, err := os.ReadFile(formalJUnit)
	if err != nil || string(gotFormal) != formalContent {
		t.Fatalf("正式测试报告被破坏：err=%v got=%q", err, gotFormal)
	}

	os.WriteFile(filepath.Join(root, "junit.xml"), []byte(`<testsuites><testsuite name="a"><testcase name="save_IF_002"/></testsuite></testsuites>`), 0o644)
	if passed, tests, _, _, err := (Lang{}).Coverage(root, ""); err != nil || !passed || !reflect.DeepEqual(tests, []string{"save_IF_002"}) {
		t.Errorf("全部通过：%v %v %v", passed, tests, err)
	}
	if args, _ := os.ReadFile(filepath.Join(root, "args.txt")); strings.Contains(string(args), "-E") {
		t.Errorf("pattern 为空时不加过滤表达式：%s", args)
	}

	// cargo-llvm-cov 本身失败（退出码非 0）时返回错误并附上输出的最后几行。
	os.WriteFile(filepath.Join(bin, "cargo"), []byte("#!/bin/sh\necho 'error: failed to find llvm-tools-preview' >&2\nexit 1\n"), 0o755)
	if _, _, _, _, err := (Lang{}).Coverage(root, ""); err == nil || !strings.Contains(err.Error(), "failed to find llvm-tools-preview") {
		t.Errorf("cargo llvm-cov 失败时应返回错误：%v", err)
	}

	os.Remove(filepath.Join(bin, "cargo-llvm-cov"))
	if _, _, _, _, err := (Lang{}).Coverage(root, ""); err == nil || !strings.Contains(err.Error(), "cargo install --locked cargo-llvm-cov") {
		t.Errorf("未安装 cargo-llvm-cov 时应给出安装命令：%v", err)
	}
}

// JUnit 报告位置：默认在工作区根下的 target/nextest/ci；[store] dir 改写 store 目录；path 为绝对路径时直接使用。
func TestJUnitPath_IF_040(t *testing.T) {
	root := t.TempDir()
	conf := filepath.Join(root, ".config", "nextest.toml")
	if got := junitPath(root); got != filepath.Join(root, "target", "nextest", "ci", "junit.xml") {
		t.Errorf("没有 nextest 配置：%s", got)
	}
	os.MkdirAll(filepath.Dir(conf), 0o755)
	os.WriteFile(conf, []byte("[store]\ndir = \"build/nt\"\n\n[profile.ci.junit]\npath = \"r.xml\"\n"), 0o644)
	if got := junitPath(root); got != filepath.Join(root, "build", "nt", "ci", "r.xml") {
		t.Errorf("[store] dir：%s", got)
	}
	os.WriteFile(conf, []byte("[profile.ci.junit]\npath = \"/abs/r.xml\"\n"), 0o644)
	if got := junitPath(root); got != "/abs/r.xml" {
		t.Errorf("绝对路径：%s", got)
	}
}
