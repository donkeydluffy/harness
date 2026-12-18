package python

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

func stubPytestScript(covXMLBody, junitXMLBody, extraCheck string, exitCode int) string {
	return `cov=""
hasCovFlag=""
junit=""
kval=""
prev=""
for a in "$@"; do
  case "$a" in
    --cov=.) hasCovFlag=1 ;;
    --cov-report=xml:*) cov="${a#--cov-report=xml:}" ;;
    --junitxml=*) junit="${a#--junitxml=}" ;;
  esac
  if [ "$prev" = "-k" ]; then kval="$a"; fi
  prev="$a"
done
if [ -z "$hasCovFlag" ]; then echo "missing --cov=." >&2; exit 2; fi
` + extraCheck + `
if [ -n "$junit" ]; then
  printf '%s\n' '` + junitXMLBody + `' > "$junit"
fi
if [ -n "$cov" ]; then
  printf '%s\n' '` + covXMLBody + `' > "$cov"
fi
exit ` + strconv.Itoa(exitCode) + "\n"
}

func TestDetectRunner_Priority(t *testing.T) {
	t.Run("strict_priority_order", func(t *testing.T) {
		root := t.TempDir()
		bin := t.TempDir()
		t.Setenv("PATH", bin)

		// 7. python fallback
		pyBin := filepath.Join(bin, "python")
		writeStub(t, pyBin, "exit 0\n")
		gotBin, gotArgs, err := detectRunner(root)
		if err != nil || gotBin != pyBin || !reflect.DeepEqual(gotArgs, []string{"-m", "pytest"}) {
			t.Fatalf("python fallback: bin=%q args=%v err=%v", gotBin, gotArgs, err)
		}

		// 6. python3 beats python
		py3Bin := filepath.Join(bin, "python3")
		writeStub(t, py3Bin, "exit 0\n")
		if gotBin, gotArgs, err = detectRunner(root); err != nil || gotBin != py3Bin || !reflect.DeepEqual(gotArgs, []string{"-m", "pytest"}) {
			t.Fatalf("python3 priority: bin=%q args=%v err=%v", gotBin, gotArgs, err)
		}

		// 5. PATH pytest beats python3
		pathPytest := filepath.Join(bin, "pytest")
		writeStub(t, pathPytest, "exit 0\n")
		if gotBin, gotArgs, err = detectRunner(root); err != nil || gotBin != pathPytest || len(gotArgs) != 0 {
			t.Fatalf("PATH pytest priority: bin=%q args=%v err=%v", gotBin, gotArgs, err)
		}

		// 4. poetry.lock + poetry beats PATH pytest; missing uv skips uv.lock
		os.WriteFile(filepath.Join(root, "uv.lock"), []byte(""), 0o644)
		os.WriteFile(filepath.Join(root, "poetry.lock"), []byte(""), 0o644)
		poetryBin := filepath.Join(bin, "poetry")
		writeStub(t, poetryBin, "exit 0\n")
		if gotBin, gotArgs, err = detectRunner(root); err != nil || gotBin != poetryBin || !reflect.DeepEqual(gotArgs, []string{"run", "pytest"}) {
			t.Fatalf("poetry priority: bin=%q args=%v err=%v", gotBin, gotArgs, err)
		}

		// 3. uv.lock + uv beats poetry
		uvBin := filepath.Join(bin, "uv")
		writeStub(t, uvBin, "exit 0\n")
		if gotBin, gotArgs, err = detectRunner(root); err != nil || gotBin != uvBin || !reflect.DeepEqual(gotArgs, []string{"run", "pytest"}) {
			t.Fatalf("uv priority: bin=%q args=%v err=%v", gotBin, gotArgs, err)
		}

		// 2. venv/bin/python beats uv
		venvPy := filepath.Join(root, "venv", "bin", "python")
		writeStub(t, venvPy, "exit 0\n")
		if gotBin, gotArgs, err = detectRunner(root); err != nil || gotBin != venvPy || !reflect.DeepEqual(gotArgs, []string{"-m", "pytest"}) {
			t.Fatalf("venv python priority: bin=%q args=%v err=%v", gotBin, gotArgs, err)
		}

		// 1b. .venv/bin/python beats venv/bin/pytest
		venvPytest := filepath.Join(root, "venv", "bin", "pytest")
		writeStub(t, venvPytest, "exit 0\n")
		dotVenvPy := filepath.Join(root, ".venv", "bin", "python")
		writeStub(t, dotVenvPy, "exit 0\n")
		if gotBin, gotArgs, err = detectRunner(root); err != nil || gotBin != dotVenvPy || !reflect.DeepEqual(gotArgs, []string{"-m", "pytest"}) {
			t.Fatalf(".venv python priority: bin=%q args=%v err=%v", gotBin, gotArgs, err)
		}

		// 1a. .venv/bin/pytest beats .venv/bin/python
		dotVenvPytest := filepath.Join(root, ".venv", "bin", "pytest")
		writeStub(t, dotVenvPytest, "exit 0\n")
		if gotBin, gotArgs, err = detectRunner(root); err != nil || gotBin != dotVenvPytest || len(gotArgs) != 0 {
			t.Fatalf(".venv pytest priority: bin=%q args=%v err=%v", gotBin, gotArgs, err)
		}
	})
}

func TestCoverage_IF_040(t *testing.T) {
	var l Lang
	var _ spec.Coverer = l

	if got := filterToken("IF_002([^0-9]|$)"); got != "IF_002" {
		t.Fatalf("filterToken = %q, want IF_002", got)
	}

	t.Run("venv_pattern_k_isolation_and_post_filter", func(t *testing.T) {
		root := t.TempDir()
		repDir := filepath.Join(root, ".harness", "reports")
		if err := os.MkdirAll(repDir, 0o755); err != nil {
			t.Fatal(err)
		}
		formal := `<testsuites><testsuite name="formal"/></testsuites>`
		if err := os.WriteFile(filepath.Join(repDir, "py.xml"), []byte(formal), 0o644); err != nil {
			t.Fatal(err)
		}
		legacyCov := filepath.Join(root, ".coverage")
		t.Setenv("COVERAGE_FILE", legacyCov)

		covXML := `<coverage><sources><source>` + root + `</source></sources><packages><package name="app"><classes><class filename="app/store.py"><lines><line number="4" hits="1"/><line number="5" hits="0"/></lines></class></classes></package></packages></coverage>`
		junitXML := `<testsuites><testsuite name="pytest"><testsuite name="nested"><testcase name="test_IF_002"/><testcase name="test_IF_002[a]"/><testcase name="test_IF_0020"/><testcase name="test_skip"><skipped/></testcase></testsuite></testsuite></testsuites>`
		check := `if [ "$kval" != "IF_002" ]; then echo "bad -k: $kval" >&2; exit 2; fi
case "$COVERAGE_FILE" in
  "` + root + `"*) echo "COVERAGE_FILE leaked into root: $COVERAGE_FILE" >&2; exit 2 ;;
esac`
		writeStub(t, filepath.Join(root, ".venv", "bin", "pytest"), stubPytestScript(covXML, junitXML, check, 0))

		passed, tests, executed, statements, err := l.Coverage(root, "IF_002([^0-9]|$)")
		if err != nil {
			t.Fatalf("Coverage err: %v", err)
		}
		wantTests := []string{"test_IF_002", "test_IF_002[a]"}
		if !passed || !reflect.DeepEqual(tests, wantTests) {
			t.Fatalf("passed=%v tests=%v want=%v", passed, tests, wantTests)
		}
		if !reflect.DeepEqual(executed, map[string][]int{"app/store.py": {4}}) ||
			!reflect.DeepEqual(statements, map[string][]int{"app/store.py": {4, 5}}) {
			t.Fatalf("exec=%v stmt=%v", executed, statements)
		}
		if _, err := os.Stat(legacyCov); !os.IsNotExist(err) {
			t.Fatalf("project .coverage should not be created")
		}
		if got, _ := os.ReadFile(filepath.Join(repDir, "py.xml")); string(got) != formal {
			t.Fatalf("formal report modified: %q", string(got))
		}
	})

	t.Run("cobertura_symlink_sources_merge_and_ignores", func(t *testing.T) {
		base := t.TempDir()
		realDir := filepath.Join(base, "real")
		linkDir := filepath.Join(base, "link")
		if err := os.MkdirAll(filepath.Join(realDir, "src"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(realDir, linkDir); err != nil {
			t.Skipf("symlink unsupported: %v", err)
		}
		evalReal, err := filepath.EvalSymlinks(realDir)
		if err != nil {
			t.Fatal(err)
		}
		covXML := `<coverage>
  <sources><source>` + evalReal + `/src</source><source>/tmp/outside_src</source></sources>
  <packages><package name="p">
    <classes>
      <class filename="pkg/a.py"><lines><line number="3" hits="1"/><line number="5" hits="0"/><line number="0" hits="1"/></lines></class>
      <class filename="pkg/a.py"><lines><line number="5" hits="2"/><line number="8" hits="0"/></lines></class>
      <class filename="` + evalReal + `/app/b.py"><lines><line number="10" hits="1"/></lines></class>
      <class filename="/tmp/outside/evil.py"><lines><line number="1" hits="1"/></lines></class>
      <class filename="../../outside.py"><lines><line number="1" hits="1"/></lines></class>
      <class filename="` + evalReal + `/.venv/lib/python3.11/site-packages/dep.py"><lines><line number="1" hits="1"/></lines></class>
      <class filename="` + evalReal + `/venv/helper.py"><lines><line number="1" hits="1"/></lines></class>
      <class filename="` + evalReal + `/lib/site-packages/x.py"><lines><line number="1" hits="1"/></lines></class>
    </classes>
  </package></packages>
</coverage>`
		junitXML := `<testsuite name="pytest"><testcase name="test_ok"/></testsuite>`
		// 通过 venv/bin/python -m pytest 验证 -m pytest 参数组装
		check := `if [ "$1" != "-m" ] || [ "$2" != "pytest" ]; then echo "expected -m pytest, got $*" >&2; exit 2; fi`
		writeStub(t, filepath.Join(realDir, "venv", "bin", "python"), stubPytestScript(covXML, junitXML, check, 0))

		passed, tests, executed, statements, err := l.Coverage(linkDir, "")
		if err != nil {
			t.Fatalf("Coverage err: %v", err)
		}
		if !passed || !reflect.DeepEqual(tests, []string{"test_ok"}) {
			t.Fatalf("passed=%v tests=%v", passed, tests)
		}
		wantExec := map[string][]int{"src/pkg/a.py": {3, 5}, "app/b.py": {10}}
		wantStmt := map[string][]int{"src/pkg/a.py": {3, 5, 8}, "app/b.py": {10}}
		if !reflect.DeepEqual(executed, wantExec) || !reflect.DeepEqual(statements, wantStmt) {
			t.Fatalf("exec=%v want=%v; stmt=%v want=%v", executed, wantExec, statements, wantStmt)
		}

		// 仅含 root 外 <source> 时，相对文件也必须被忽略；无 <sources> 时直接按 root 解析
		if rel, ok := resolveCoberturaPath([]string{realDir, evalReal}, realDir, []string{"/tmp/outside_src"}, "evil.py"); ok || rel != "" {
			t.Fatalf("outside source should be ignored: rel=%q ok=%v", rel, ok)
		}
		if rel, ok := resolveCoberturaPath([]string{realDir, evalReal}, realDir, nil, "app/c.py"); !ok || rel != "app/c.py" {
			t.Fatalf("empty sources fallback failed: rel=%q ok=%v", rel, ok)
		}
	})

	t.Run("uv_and_poetry_runners_and_failed_test", func(t *testing.T) {
		root := t.TempDir()
		bin := t.TempDir()
		t.Setenv("PATH", bin)
		os.WriteFile(filepath.Join(root, "uv.lock"), []byte(""), 0o644)

		covXML := `<coverage><sources><source>.</source></sources><packages><package name="root"><classes><class filename="app\main.py"><lines><line number="2" hits="1"/><line number="4" hits="0"/></lines></class></classes></package></packages></coverage>`
		junitXML := `<testsuites><testsuite name="s"><testcase name="test_fail"><failure message="boom"/></testcase></testsuite></testsuites>`
		check := `if [ "$1" != "run" ] || [ "$2" != "pytest" ]; then echo "expected run pytest" >&2; exit 2; fi`
		writeStub(t, filepath.Join(bin, "uv"), stubPytestScript(covXML, junitXML, check, 1))

		passed, tests, executed, statements, err := l.Coverage(root, "")
		if err != nil {
			t.Fatalf("failed test with valid reports should not err: %v", err)
		}
		if passed || !reflect.DeepEqual(tests, []string{"test_fail"}) {
			t.Fatalf("passed=%v tests=%v", passed, tests)
		}
		if !reflect.DeepEqual(executed, map[string][]int{"app/main.py": {2}}) ||
			!reflect.DeepEqual(statements, map[string][]int{"app/main.py": {2, 4}}) {
			t.Fatalf("exec=%v stmt=%v", executed, statements)
		}

		// poetry fallback (uv.lock absent) with empty <sources>
		os.Remove(filepath.Join(root, "uv.lock"))
		os.WriteFile(filepath.Join(root, "poetry.lock"), []byte(""), 0o644)
		covEmptySrc := `<coverage><packages><package name="root"><classes><class filename="app/main.py"><lines><line number="2" hits="1"/></lines></class></classes></package></packages></coverage>`
		writeStub(t, filepath.Join(bin, "poetry"), stubPytestScript(covEmptySrc, `<testsuites><testsuite name="s"><testcase name="test_poetry"/></testsuite></testsuites>`, check, 0))
		if passed, tests, _, _, err = l.Coverage(root, ""); err != nil || !passed || !reflect.DeepEqual(tests, []string{"test_poetry"}) {
			t.Fatalf("poetry run: passed=%v tests=%v err=%v", passed, tests, err)
		}
	})

	t.Run("errors_and_zero_match_pattern", func(t *testing.T) {
		empty := t.TempDir()
		if _, _, _, _, err := l.Coverage(empty, "[invalid"); err == nil {
			t.Fatalf("invalid pattern should error")
		}
		t.Setenv("PATH", t.TempDir())
		if _, _, _, _, err := l.Coverage(empty, ""); err == nil || !strings.Contains(err.Error(), pytestCovInstall) {
			t.Fatalf("missing runner error=%v", err)
		}

		noJUnit := t.TempDir()
		writeStub(t, filepath.Join(noJUnit, ".venv", "bin", "pytest"),
			"echo l1\necho l2\necho l3\necho l4\necho l5\necho l6\nexit 0\n")
		if _, _, _, _, err := l.Coverage(noJUnit, ""); err == nil || !strings.Contains(err.Error(), pytestCovInstall) || strings.Contains(err.Error(), "l1") || !strings.Contains(err.Error(), "l6") {
			t.Fatalf("missing junit error=%v", err)
		}

		noPytestMod := t.TempDir()
		writeStub(t, filepath.Join(noPytestMod, ".venv", "bin", "python"),
			"echo '/venv/bin/python: No module named pytest' >&2\nexit 1\n")
		if _, _, _, _, err := l.Coverage(noPytestMod, ""); err == nil || !strings.Contains(err.Error(), pytestCovInstall) || !strings.Contains(err.Error(), "No module named pytest") {
			t.Fatalf("missing pytest module error=%v", err)
		}

		noCovPlug := t.TempDir()
		writeStub(t, filepath.Join(noCovPlug, ".venv", "bin", "pytest"),
			"echo 'ERROR: unrecognized arguments: --cov=.' >&2\nexit 4\n")
		if _, _, _, _, err := l.Coverage(noCovPlug, ""); err == nil || !strings.Contains(err.Error(), pytestCovInstall) || !strings.Contains(err.Error(), "unrecognized arguments") {
			t.Fatalf("missing pytest-cov error=%v", err)
		}

		crash := t.TempDir()
		writeStub(t, filepath.Join(crash, ".venv", "bin", "pytest"),
			"echo 'line1'\necho 'SyntaxError: bad syntax' >&2\nexit 2\n")
		if _, _, _, _, err := l.Coverage(crash, ""); err == nil || !strings.Contains(err.Error(), pytestCovInstall) || !strings.Contains(err.Error(), "SyntaxError") {
			t.Fatalf("crash error=%v", err)
		}

		noCovXML := t.TempDir()
		writeStub(t, filepath.Join(noCovXML, ".venv", "bin", "pytest"),
			stubPytestScript("", `<testsuites><testsuite name="s"><testcase name="test_a"/></testsuite></testsuites>`, "", 0))
		if _, _, _, _, err := l.Coverage(noCovXML, ""); err == nil || !strings.Contains(err.Error(), pytestCovInstall) {
			t.Fatalf("missing coverage.xml error=%v", err)
		}

		zeroMatch := t.TempDir()
		junitEmpty := `<testsuites><testsuite name="pytest" tests="0"/></testsuites>`
		// pytest exit code 5: no tests collected for -k pattern, no coverage.xml produced
		writeStub(t, filepath.Join(zeroMatch, ".venv", "bin", "pytest"),
			stubPytestScript("", junitEmpty, "", 5))
		passed, tests, executed, statements, err := l.Coverage(zeroMatch, "IF_999([^0-9]|$)")
		if err != nil || passed || len(tests) != 0 || len(executed) != 0 || len(statements) != 0 {
			t.Fatalf("zero match: passed=%v tests=%v exec=%v stmt=%v err=%v", passed, tests, executed, statements, err)
		}

		// Regression: pytest exit code 2 (collection error) writes JUnit with non-matching <error> & no coverage.xml -> MUST NOT be swallowed as zero-match
		collectErr := t.TempDir()
		junitCollectErr := `<testsuites><testsuite name="pytest" errors="1"><testcase classname="" name="tests.test_broken"><error message="collection failure">SyntaxError</error></testcase></testsuite></testsuites>`
		writeStub(t, filepath.Join(collectErr, ".venv", "bin", "pytest"),
			stubPytestScript("", junitCollectErr, "echo 'SyntaxError: invalid syntax' >&2\n", 2))
		if _, _, _, _, err := l.Coverage(collectErr, "IF_002([^0-9]|$)"); err == nil || !strings.Contains(err.Error(), pytestCovInstall) || !strings.Contains(err.Error(), "SyntaxError") {
			t.Fatalf("collection error exit 2 must not be swallowed: err=%v", err)
		}

		// Regression: exit code 2 even with both XML files present must still return error
		collectBoth := t.TempDir()
		covMinimal := `<coverage><packages><package><classes><class filename="src/a.py"><lines><line number="1" hits="1"/></lines></class></classes></package></packages></coverage>`
		writeStub(t, filepath.Join(collectBoth, ".venv", "bin", "pytest"),
			stubPytestScript(covMinimal, `<testsuites><testsuite name="pytest"><testcase name="test_IF_002"/></testsuite></testsuites>`, "echo 'internal error' >&2\n", 2))
		if _, _, _, _, err := l.Coverage(collectBoth, "IF_002([^0-9]|$)"); err == nil || !strings.Contains(err.Error(), "internal error") {
			t.Fatalf("exit code 2 with reports must still error: err=%v", err)
		}
	})
}
