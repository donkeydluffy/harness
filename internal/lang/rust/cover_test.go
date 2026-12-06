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

// 用 PATH 上的替身 cargo 与 cargo-llvm-cov 验证命令参数、JUnit 路径与结果组装。
func TestCoverage_IF_040(t *testing.T) {
	root, bin, target := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "cov")
	os.MkdirAll(filepath.Join(root, ".config"), 0o755)
	os.WriteFile(filepath.Join(root, ".config", "nextest.toml"), []byte("[profile.ci.junit]\npath = \"../../../.harness/reports/rust.xml\"\n"), 0o644)
	junit := filepath.Join(filepath.Dir(target), ".harness", "reports", "rust.xml")
	os.MkdirAll(filepath.Dir(junit), 0o755)
	os.WriteFile(filepath.Join(root, "llvm.json"), []byte(strings.ReplaceAll(llvmJSON, "ROOT", root)), 0o644)
	os.WriteFile(filepath.Join(root, "junit.xml"), []byte(junitXML), 0o644)
	script := "#!/bin/sh\necho \"$@\" > args.txt\ncp junit.xml '" + junit + "'\ncat llvm.json\n"
	os.WriteFile(filepath.Join(bin, "cargo"), []byte(script), 0o755)
	os.WriteFile(filepath.Join(bin, "cargo-llvm-cov"), []byte("#!/bin/sh\n"), 0o755)
	t.Setenv("PATH", bin+":/bin:/usr/bin")
	t.Setenv("CARGO_LLVM_COV_TARGET_DIR", target)

	passed, tests, executed, statements, err := Lang{}.Coverage(root, "IF_002([^0-9]|$)")
	if err != nil || passed || len(tests) != 3 {
		t.Fatalf("有失败的测试时 passed 为 false：%v %v %v", passed, tests, err)
	}
	if !reflect.DeepEqual(executed["src/lib.rs"], []int{1, 2, 3, 5, 6}) || len(statements["src/lib.rs"]) != 6 {
		t.Errorf("覆盖率：%v %v", executed, statements)
	}
	args, _ := os.ReadFile(filepath.Join(root, "args.txt"))
	if want := "llvm-cov nextest --profile ci --json --ignore-run-fail -E test(/IF_002([^0-9]|$)/)\n"; string(args) != want {
		t.Errorf("参数 = %q, want %q", args, want)
	}

	os.WriteFile(filepath.Join(root, "junit.xml"), []byte(`<testsuites><testsuite name="a"><testcase name="save_IF_002"/></testsuite></testsuites>`), 0o644)
	if passed, tests, _, _, err := (Lang{}).Coverage(root, ""); err != nil || !passed || !reflect.DeepEqual(tests, []string{"save_IF_002"}) {
		t.Errorf("全部通过：%v %v %v", passed, tests, err)
	}
	if args, _ := os.ReadFile(filepath.Join(root, "args.txt")); strings.Contains(string(args), "-E") {
		t.Errorf("pattern 为空时不加过滤表达式：%s", args)
	}

	os.Remove(filepath.Join(bin, "cargo-llvm-cov"))
	if _, _, _, _, err := (Lang{}).Coverage(root, ""); err == nil || !strings.Contains(err.Error(), "cargo install --locked cargo-llvm-cov") {
		t.Errorf("未安装 cargo-llvm-cov 时应给出安装命令：%v", err)
	}
}
