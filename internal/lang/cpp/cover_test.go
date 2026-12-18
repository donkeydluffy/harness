package cpp

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func writeStub(t *testing.T, p, body string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Unix sh stub")
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func cmakeStubBody(cfgBody, buildBody string) string {
	if cfgBody == "" {
		cfgBody = `src=""; bld=""; prev=""
for a in "$@"; do
  case "$prev" in -S) src="$a" ;; -B) bld="$a" ;; esac
  prev="$a"
done
for need in -DCMAKE_C_FLAGS=--coverage -DCMAKE_CXX_FLAGS=--coverage -DCMAKE_EXE_LINKER_FLAGS=--coverage -DCMAKE_SHARED_LINKER_FLAGS=--coverage; do
  found=""
  for a in "$@"; do [ "$a" = "$need" ] && found=1; done
  [ -n "$found" ] || { echo "missing flag: $need" >&2; exit 2; }
done
[ -n "$src" ] && [ -n "$bld" ] || { echo "missing -S/-B" >&2; exit 2; }
if [ -n "$HARNESS_TEST_BUILD_LOG" ]; then printf '%s' "$bld" > "$HARNESS_TEST_BUILD_LOG"; fi`
	}
	if buildBody == "" {
		buildBody = `[ -n "$2" ] || { echo "missing build dir" >&2; exit 2; }
if [ -n "$HARNESS_TEST_BUILD_LOG" ]; then
  IFS= read -r logged < "$HARNESS_TEST_BUILD_LOG"
  [ "$2" = "$logged" ] || { echo "build dir mismatch: $2 != $logged" >&2; exit 2; }
fi`
	}
	return "if [ \"$1\" = \"--build\" ]; then\n" + buildBody + "\n  exit 0\nfi\n" + cfgBody + "\n"
}

func ctestStubBody(junitBody, extraCheck string, exitCode int) string {
	writeXML := ""
	if junitBody != "" {
		writeXML = "if [ -n \"$junit\" ]; then printf '%s\\n' '" + junitBody + "' > \"$junit\"; fi"
	}
	return `dir=""; junit=""; pat=""; onfail=""; prev=""
for a in "$@"; do
  [ "$a" = "--output-on-failure" ] && onfail=1
  case "$prev" in --test-dir) dir="$a" ;; --output-junit) junit="$a" ;; -R) pat="$a" ;; esac
  prev="$a"
done
[ -n "$dir" ] && [ -n "$onfail" ] || { echo "missing ctest args" >&2; exit 2; }
` + extraCheck + "\n" + writeXML + "\nexit " + strconv.Itoa(exitCode) + "\n"
}

func gcovrStubBody(covBody, extraCheck string, exitCode int) string {
	writeCov := ""
	if covBody != "" {
		expanded := strings.ReplaceAll(covBody, "__BUILD_DIR__", `'"$bld"'`)
		writeCov = "if [ -n \"$cov\" ]; then printf '%s\\n' '" + expanded + "' > \"$cov\"; fi"
	}
	return `root=""; cov=""; bld=""; prev=""
for a in "$@"; do
  case "$prev" in --root) root="$a" ;; --xml) cov="$a" ;; esac
  prev="$a"; bld="$a"
done
[ -n "$root" ] && [ -n "$cov" ] && [ -n "$bld" ] || { echo "missing gcovr args" >&2; exit 2; }
` + extraCheck + "\n" + writeCov + "\nexit " + strconv.Itoa(exitCode) + "\n"
}

func lcovStubBody(lcovBody string, exitCode int) string {
	writeLcov := ""
	if lcovBody != "" {
		expanded := strings.ReplaceAll(lcovBody, "__BUILD_DIR__", `'"$dir"'`)
		writeLcov = "printf '%s\\n' '" + expanded + "' > \"$out\""
	}
	return `cap=""; dir=""; out=""; prev=""
for a in "$@"; do
  [ "$a" = "--capture" ] && cap=1
  case "$prev" in --directory) dir="$a" ;; --output-file) out="$a" ;; esac
  prev="$a"
done
[ -n "$cap" ] && [ -n "$dir" ] && [ -n "$out" ] || { echo "missing lcov args" >&2; exit 2; }
` + writeLcov + "\nexit " + strconv.Itoa(exitCode) + "\n"
}

func setupProject(t *testing.T) (root, bin string) {
	t.Helper()
	root, bin = t.TempDir(), t.TempDir()
	t.Setenv("PATH", bin)
	if err := os.WriteFile(filepath.Join(root, "CMakeLists.txt"), []byte("cmake_minimum_required(VERSION 3.21)\nproject(demo CXX)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, bin
}

func TestCoverage_IF_040(t *testing.T) {
	var l Lang
	var _ spec.Coverer = l

	t.Run("gcovr_happy_path_symlinks_isolation_and_cleanup", func(t *testing.T) {
		base, bin := t.TempDir(), t.TempDir()
		realDir, linkDir := filepath.Join(base, "real"), filepath.Join(base, "link")
		t.Setenv("PATH", bin)
		for _, sub := range []string{"src/core", "include", "build", ".harness/reports"} {
			if err := os.MkdirAll(filepath.Join(realDir, sub), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Symlink(realDir, linkDir); err != nil {
			t.Skipf("symlink unsupported: %v", err)
		}
		evalReal, err := filepath.EvalSymlinks(realDir)
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(realDir, "CMakeLists.txt"), []byte("project(demo CXX)\n"), 0o644)
		os.WriteFile(filepath.Join(realDir, "build", "keep.txt"), []byte("keep"), 0o644)
		formal := `<testsuite name="formal"/>`
		os.WriteFile(filepath.Join(realDir, ".harness", "reports", "cpp.xml"), []byte(formal), 0o644)

		buildLog := filepath.Join(base, "build_dir.txt")
		t.Setenv("HARNESS_TEST_BUILD_LOG", buildLog)
		writeStub(t, filepath.Join(bin, "cmake"), cmakeStubBody("", ""))
		junit := `<testsuite name="(empty)" tests="4"><testcase name="test_IF_002" status="run"/><testcase name="test_IF_0020" status="run"/><testcase name="test_IF_002_skip"><skipped/></testcase><testcase name="test_IF_002_dis" status="disabled"/></testsuite>`
		writeStub(t, filepath.Join(bin, "ctest"), ctestStubBody(junit, `if [ "$pat" != "IF_002([^0-9]|$)" ]; then echo "bad -R: $pat" >&2; exit 2; fi`, 0))
		covXML := `<coverage><sources><source>` + evalReal + `/src</source><source>/tmp/outside_src</source></sources><packages><package name="core"><classes>` +
			`<class filename="core/calc.cpp"><lines><line number="3" hits="1"/><line number="5" hits="0"/><line number="0" hits="1"/></lines></class>` +
			`<class filename="core/calc.cpp"><lines><line number="5" hits="2"/><line number="8" hits="0"/></lines></class>` +
			`<class filename="` + evalReal + `/include/api.hpp"><lines><line number="12" hits="1"/></lines></class>` +
			`<class filename="` + evalReal + `/CMakeFiles/app.dir/gen.cpp"><lines><line number="1" hits="1"/></lines></class>` +
			`<class filename="__BUILD_DIR__/gen.cpp"><lines><line number="1" hits="1"/></lines></class>` +
			`<class filename="/tmp/outside/evil.cpp"><lines><line number="1" hits="1"/></lines></class>` +
			`<class filename="../../outside.cpp"><lines><line number="1" hits="1"/></lines></class>` +
			`</classes></package></packages></coverage>`
		writeStub(t, filepath.Join(bin, "gcovr"), gcovrStubBody(covXML, "", 0))
		writeStub(t, filepath.Join(bin, "lcov"), "echo 'gcovr must beat lcov' >&2; exit 99\n")

		passed, tests, executed, statements, err := l.Coverage(linkDir, "IF_002([^0-9]|$)")
		if err != nil {
			t.Fatalf("Coverage err: %v", err)
		}
		if !passed || !reflect.DeepEqual(tests, []string{"test_IF_002"}) {
			t.Fatalf("passed=%v tests=%v", passed, tests)
		}
		wantExec := map[string][]int{"include/api.hpp": {12}, "src/core/calc.cpp": {3, 5}}
		wantStmt := map[string][]int{"include/api.hpp": {12}, "src/core/calc.cpp": {3, 5, 8}}
		if !reflect.DeepEqual(executed, wantExec) || !reflect.DeepEqual(statements, wantStmt) {
			t.Fatalf("exec=%v want=%v; stmt=%v want=%v", executed, wantExec, statements, wantStmt)
		}
		if b, _ := os.ReadFile(filepath.Join(realDir, "build", "keep.txt")); string(b) != "keep" {
			t.Fatalf("project build/ modified: %q", string(b))
		}
		if b, _ := os.ReadFile(filepath.Join(realDir, ".harness", "reports", "cpp.xml")); string(b) != formal {
			t.Fatalf("formal report modified: %q", string(b))
		}
		bldBytes, err := os.ReadFile(buildLog)
		if err != nil || len(bldBytes) == 0 {
			t.Fatalf("buildLog missing: %v", err)
		}
		if _, err := os.Stat(filepath.Dir(string(bldBytes))); !os.IsNotExist(err) {
			t.Fatalf("temp dir not cleaned up: %s", string(bldBytes))
		}
		scope := pathScope{roots: []string{evalReal}, absRoot: evalReal}
		if _, ok := scope.resolve([]string{"/tmp/outside_src"}, "evil.cpp"); ok {
			t.Fatal("outside source should be ignored")
		}
		if rel, ok := scope.resolve(nil, `src\win.cpp`); !ok || rel != "src/win.cpp" {
			t.Fatalf("empty sources fallback failed: rel=%q ok=%v", rel, ok)
		}
	})

	t.Run("lcov_fallback_merge_and_paths", func(t *testing.T) {
		root, bin := setupProject(t)
		evalRoot, err := filepath.EvalSymlinks(root)
		if err != nil {
			t.Fatal(err)
		}
		// 即使 TMPDIR 位于项目根下，tmpRoots 防护也必须屏蔽临时构建目录内的文件。
		inRootTmp := filepath.Join(root, ".tmp_cov")
		os.MkdirAll(inRootTmp, 0o755)
		t.Setenv("TMPDIR", inRootTmp)

		writeStub(t, filepath.Join(bin, "cmake"), cmakeStubBody("", ""))
		writeStub(t, filepath.Join(bin, "ctest"), ctestStubBody(`<testsuite><testcase name="test_a"/></testsuite>`, "", 0))
		lcovBody := strings.Join([]string{
			"TN:",
			"SF:" + evalRoot + "/src/main.cpp", "DA:10,1", "DA:11,0", "end_of_record",
			"SF:include/math.hpp", "DA:4,0", "DA:5,1", "end_of_record",
			"SF:include/math.hpp", "DA:4,3", "DA:6,0", "end_of_record",
			`SF:src\win.cpp`, "DA:2,2", "end_of_record",
			`SF:C:\outside\bad.cpp`, "DA:1,1", "end_of_record",
			"SF:/usr/include/stdio.h", "DA:1,1", "end_of_record",
			"SF:CMakeFiles/app.dir/tmp.cpp", "DA:1,1", "end_of_record",
			"SF:__BUILD_DIR__/gen.cpp", "DA:1,1", "end_of_record",
		}, "\n")
		writeStub(t, filepath.Join(bin, "lcov"), lcovStubBody(lcovBody, 0))

		passed, tests, executed, statements, err := l.Coverage(root, "")
		if err != nil {
			t.Fatalf("lcov Coverage err: %v", err)
		}
		if !passed || !reflect.DeepEqual(tests, []string{"test_a"}) {
			t.Fatalf("passed=%v tests=%v", passed, tests)
		}
		wantExec := map[string][]int{"include/math.hpp": {4, 5}, "src/main.cpp": {10}, "src/win.cpp": {2}}
		wantStmt := map[string][]int{"include/math.hpp": {4, 5, 6}, "src/main.cpp": {10, 11}, "src/win.cpp": {2}}
		if !reflect.DeepEqual(executed, wantExec) || !reflect.DeepEqual(statements, wantStmt) {
			t.Fatalf("exec=%v want=%v; stmt=%v want=%v", executed, wantExec, statements, wantStmt)
		}
	})

	t.Run("failed_test_and_zero_match_pattern", func(t *testing.T) {
		root, bin := setupProject(t)
		writeStub(t, filepath.Join(bin, "cmake"), cmakeStubBody("", ""))
		writeStub(t, filepath.Join(bin, "ctest"), ctestStubBody(`<testsuite><testcase name="test_IF_002" status="fail"><failure message="boom"/></testcase></testsuite>`, "", 8))
		writeStub(t, filepath.Join(bin, "gcovr"), gcovrStubBody(`<coverage><packages><package><classes><class filename="src/a.cpp"><lines><line number="4" hits="1"/></lines></class></classes></package></packages></coverage>`, "", 0))

		passed, tests, executed, statements, err := l.Coverage(root, "IF_002")
		if err != nil || passed || !reflect.DeepEqual(tests, []string{"test_IF_002"}) ||
			!reflect.DeepEqual(executed, map[string][]int{"src/a.cpp": {4}}) ||
			!reflect.DeepEqual(statements, map[string][]int{"src/a.cpp": {4}}) {
			t.Fatalf("failed test: passed=%v tests=%v exec=%v stmt=%v err=%v", passed, tests, executed, statements, err)
		}

		writeStub(t, filepath.Join(bin, "ctest"), ctestStubBody(`<testsuite name="(empty)" tests="0"/>`, "", 0))
		writeStub(t, filepath.Join(bin, "gcovr"), "echo 'should not run' >&2; exit 99\n")
		passed, tests, executed, statements, err = l.Coverage(root, "IF_999")
		if err != nil || passed || len(tests) != 0 || len(executed) != 0 || len(statements) != 0 {
			t.Fatalf("zero match empty junit: passed=%v tests=%v exec=%v stmt=%v err=%v", passed, tests, executed, statements, err)
		}

		writeStub(t, filepath.Join(bin, "ctest"), ctestStubBody("", `echo "No tests were found!!!"`, 0))
		passed, tests, executed, statements, err = l.Coverage(root, "IF_999")
		if err != nil || passed || len(tests) != 0 || len(executed) != 0 || len(statements) != 0 {
			t.Fatalf("zero match message: passed=%v tests=%v exec=%v stmt=%v err=%v", passed, tests, executed, statements, err)
		}
	})

	t.Run("error_paths", func(t *testing.T) {
		empty := t.TempDir()
		if _, _, _, _, err := l.Coverage(empty, "[invalid"); err == nil {
			t.Fatal("invalid pattern should error")
		}
		if _, _, _, _, err := l.Coverage(empty, ""); err == nil || !strings.Contains(err.Error(), "CMakeLists.txt") {
			t.Fatalf("missing CMakeLists.txt err=%v", err)
		}
		os.MkdirAll(filepath.Join(empty, "CMakeLists.txt"), 0o755)
		if _, _, _, _, err := l.Coverage(empty, ""); err == nil || !strings.Contains(err.Error(), "CMakeLists.txt") {
			t.Fatalf("dir CMakeLists.txt err=%v", err)
		}

		root, bin := setupProject(t)
		if _, _, _, _, err := l.Coverage(root, ""); err == nil || !strings.Contains(err.Error(), "brew install cmake") || !strings.Contains(err.Error(), "apt install cmake") {
			t.Fatalf("missing cmake err=%v", err)
		}
		writeStub(t, filepath.Join(bin, "cmake"), cmakeStubBody("", ""))
		if _, _, _, _, err := l.Coverage(root, ""); err == nil || !strings.Contains(err.Error(), "brew install cmake") || !strings.Contains(err.Error(), "apt install cmake") {
			t.Fatalf("missing ctest err=%v", err)
		}
		writeStub(t, filepath.Join(bin, "ctest"), ctestStubBody(`<testsuite><testcase name="t"/></testsuite>`, "", 0))
		if _, _, _, _, err := l.Coverage(root, ""); err == nil || !strings.Contains(err.Error(), gcovrInstall) || !strings.Contains(err.Error(), "apt install lcov") {
			t.Fatalf("missing collector err=%v", err)
		}

		sixLines := "echo l1\necho l2\necho l3\necho l4\necho l5\necho l6\n"
		writeStub(t, filepath.Join(bin, "gcovr"), gcovrStubBody(`<coverage/>`, "", 0))

		writeStub(t, filepath.Join(bin, "cmake"), cmakeStubBody(sixLines+"exit 1", ""))
		if _, _, _, _, err := l.Coverage(root, ""); err == nil || strings.Contains(err.Error(), "l1") || !strings.Contains(err.Error(), "l6") {
			t.Fatalf("cmake configure fail err=%v", err)
		}
		writeStub(t, filepath.Join(bin, "cmake"), cmakeStubBody("", sixLines+"exit 1"))
		if _, _, _, _, err := l.Coverage(root, ""); err == nil || strings.Contains(err.Error(), "l1") || !strings.Contains(err.Error(), "l6") {
			t.Fatalf("cmake build fail err=%v", err)
		}

		writeStub(t, filepath.Join(bin, "cmake"), cmakeStubBody("", ""))
		writeStub(t, filepath.Join(bin, "ctest"), ctestStubBody("", sixLines, 1))
		if _, _, _, _, err := l.Coverage(root, ""); err == nil || !strings.Contains(err.Error(), "3.21") || strings.Contains(err.Error(), "l1") || !strings.Contains(err.Error(), "l6") {
			t.Fatalf("ctest without junit err=%v", err)
		}
		writeStub(t, filepath.Join(bin, "ctest"), ctestStubBody(`<testsuite><testcase name="t" status="run"/></testsuite>`, sixLines, 2))
		if _, _, _, _, err := l.Coverage(root, ""); err == nil || strings.Contains(err.Error(), "l1") || !strings.Contains(err.Error(), "l6") {
			t.Fatalf("ctest non-zero with !failed err=%v", err)
		}

		writeStub(t, filepath.Join(bin, "ctest"), ctestStubBody(`<testsuite><testcase name="t"/></testsuite>`, "", 0))
		writeStub(t, filepath.Join(bin, "gcovr"), gcovrStubBody("", sixLines, 1))
		if _, _, _, _, err := l.Coverage(root, ""); err == nil || !strings.Contains(err.Error(), gcovrInstall) || !strings.Contains(err.Error(), "l6") {
			t.Fatalf("gcovr fail err=%v", err)
		}
		writeStub(t, filepath.Join(bin, "gcovr"), gcovrStubBody("not-xml", "", 0))
		if _, _, _, _, err := l.Coverage(root, ""); err == nil || !strings.Contains(err.Error(), gcovrInstall) {
			t.Fatalf("gcovr invalid xml err=%v", err)
		}

		os.Remove(filepath.Join(bin, "gcovr"))
		writeStub(t, filepath.Join(bin, "lcov"), sixLines+"exit 1\n")
		if _, _, _, _, err := l.Coverage(root, ""); err == nil || !strings.Contains(err.Error(), "lcov") || !strings.Contains(err.Error(), "l6") {
			t.Fatalf("lcov fail err=%v", err)
		}
		writeStub(t, filepath.Join(bin, "lcov"), lcovStubBody("invalid", 0))
		if _, _, _, _, err := l.Coverage(root, ""); err == nil || !strings.Contains(err.Error(), "lcov") {
			t.Fatalf("lcov invalid output err=%v", err)
		}
	})
}
