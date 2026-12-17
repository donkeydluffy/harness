package typescript

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func writeStubBin(t *testing.T, dir, name, script string) {
	t.Helper()
	binDir := filepath.Join(dir, "node_modules", ".bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(binDir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestCoverage_IF_040(t *testing.T) {
	var l Lang
	var _ spec.Coverer = l

	t.Run("vitest_priority_istanbul_pattern_and_isolation", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"devDependencies":{"vitest":"^2.0.0","jest":"^29.0.0"}}`), 0o644)
		repDir := filepath.Join(dir, ".harness", "reports")
		os.MkdirAll(repDir, 0o755)
		formal := "<testsuites><testsuite name=\"formal\"/></testsuites>"
		os.WriteFile(filepath.Join(repDir, "ts.xml"), []byte(formal), 0o644)

		writeStubBin(t, dir, "vitest", `
cov=""
junit=""
pat=""
prev=""
for a in "$@"; do
  if [ "$a" = "--coverage" ]; then echo "bare --coverage forbidden" >&2; exit 2; fi
  case "$a" in
    --coverage.reportsDirectory=*) cov="${a#*=}" ;;
    --outputFile=*) junit="${a#*=}" ;;
  esac
  if [ "$prev" = "-t" ]; then pat="$a"; fi
  prev="$a"
done
if [ "$pat" != "IF_002([^0-9]|$)" ]; then echo "bad pattern: $pat" >&2; exit 2; fi
echo "log mentioning missing dependency should not fail when reports exist"
mkdir -p "$cov"
cat > "$junit" <<EOF
<testsuites><testsuite name="store.test.ts"><testcase name="save IF_002" classname="store.test.ts"/></testsuite></testsuites>
EOF
cat > "$cov/coverage-final.json" <<EOF
{
  "$PWD/src/store.ts": {
    "path": "$PWD/src/store.ts",
    "statementMap": {"0":{"start":{"line":4}},"1":{"start":{"line":5}}},
    "s": {"0": 1, "1": 0}
  },
  "$PWD/node_modules/pkg/index.js": {
    "path": "$PWD/node_modules/pkg/index.js",
    "statementMap": {"0":{"start":{"line":1}}},
    "s": {"0": 1}
  },
  "/tmp/outside/a.ts": {
    "path": "/tmp/outside/a.ts",
    "statementMap": {"0":{"start":{"line":1}}},
    "s": {"0": 1}
  }
}
EOF
`)
		passed, tests, executed, statements, err := l.Coverage(dir, "IF_002([^0-9]|$)")
		if err != nil {
			t.Fatalf("Coverage error: %v", err)
		}
		if !passed || !reflect.DeepEqual(tests, []string{"save IF_002"}) {
			t.Fatalf("passed=%v tests=%v", passed, tests)
		}
		if !reflect.DeepEqual(executed, map[string][]int{"src/store.ts": {4}}) ||
			!reflect.DeepEqual(statements, map[string][]int{"src/store.ts": {4, 5}}) {
			t.Fatalf("executed=%v statements=%v", executed, statements)
		}
		gotFormal, _ := os.ReadFile(filepath.Join(repDir, "ts.xml"))
		if string(gotFormal) != formal {
			t.Fatalf("正式报告被改动：%q", string(gotFormal))
		}
	})

	t.Run("jest_fallback_lcov_and_env_isolation", func(t *testing.T) {
		parent := t.TempDir()
		sub := filepath.Join(parent, "apps", "web")
		os.MkdirAll(sub, 0o755)
		os.WriteFile(filepath.Join(sub, "package.json"), []byte(`{"scripts":{"test":"jest --ci"}}`), 0o644)
		// 模拟 monorepo hoisted node_modules/.bin 与宿主机遗留 JEST_JUNIT_OUTPUT_FILE
		t.Setenv("JEST_JUNIT_OUTPUT_FILE", filepath.Join(sub, ".harness", "reports", "ts.xml"))
		writeStubBin(t, parent, "jest", `
cov=""
for a in "$@"; do
  case "$a" in
    --coverageDirectory=*) cov="${a#*=}" ;;
  esac
done
mkdir -p "$cov"
cat > "$JEST_JUNIT_OUTPUT_FILE" <<EOF
<testsuites><testsuite name="jest"><testcase name="save IF_002"/><testcase name="skipped" classname="x"><skipped/></testcase></testsuite></testsuites>
EOF
cat > "$cov/lcov.info" <<EOF
SF:src\store.ts
DA:4,2
DA:5,0
end_of_record
SF:$PWD/node_modules/x/a.js
DA:1,1
end_of_record
EOF
`)
		passed, tests, executed, statements, err := l.Coverage(sub, "")
		if err != nil {
			t.Fatalf("Jest Coverage error: %v", err)
		}
		if !passed || !reflect.DeepEqual(tests, []string{"save IF_002"}) {
			t.Fatalf("passed=%v tests=%v", passed, tests)
		}
		if !reflect.DeepEqual(executed, map[string][]int{"src/store.ts": {4}}) ||
			!reflect.DeepEqual(statements, map[string][]int{"src/store.ts": {4, 5}}) {
			t.Fatalf("executed=%v statements=%v", executed, statements)
		}
	})

	t.Run("failed_test_with_valid_reports_and_zero_match_pattern", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"devDependencies":{"vitest":"^2.0.0"}}`), 0o644)
		writeStubBin(t, dir, "vitest", `
cov=""
junit=""
for a in "$@"; do
  case "$a" in
    --coverage.reportsDirectory=*) cov="${a#*=}" ;;
    --outputFile=*) junit="${a#*=}" ;;
  esac
done
mkdir -p "$cov"
cat > "$junit" <<EOF
<testsuites><testsuite name="s"><testcase name="save IF_002"><failure message="boom"/></testcase></testsuite></testsuites>
EOF
cat > "$cov/lcov.info" <<EOF
SF:src/store.ts
DA:4,1
end_of_record
EOF
exit 1
`)
		passed, tests, executed, _, err := l.Coverage(dir, "IF_002([^0-9]|$)")
		if err != nil || passed || !reflect.DeepEqual(tests, []string{"save IF_002"}) || !reflect.DeepEqual(executed, map[string][]int{"src/store.ts": {4}}) {
			t.Fatalf("failed test with valid reports: passed=%v tests=%v exec=%v err=%v", passed, tests, executed, err)
		}

		// pattern 过滤零匹配（全 skipped）且无覆盖率文件：返回 passed=false, err=nil
		writeStubBin(t, dir, "vitest", `
junit=""
for a in "$@"; do
  case "$a" in
    --outputFile=*) junit="${a#*=}" ;;
  esac
done
cat > "$junit" <<EOF
<testsuites><testsuite name="s"><testcase name="other"><skipped/></testcase></testsuite></testsuites>
EOF
`)
		passed, tests, _, _, err = l.Coverage(dir, "IF_999([^0-9]|$)")
		if err != nil || passed || len(tests) != 0 {
			t.Fatalf("zero match pattern: passed=%v tests=%v err=%v", passed, tests, err)
		}
	})

	t.Run("missing_runner_and_missing_plugin_errors", func(t *testing.T) {
		empty := t.TempDir()
		os.WriteFile(filepath.Join(empty, "package.json"), []byte(`{"name":"demo"}`), 0o644)
		_, _, _, _, err := l.Coverage(empty, "")
		if err == nil || !strings.Contains(err.Error(), vitestInstall) || !strings.Contains(err.Error(), jestInstall) {
			t.Fatalf("expected runner install hint, got %v", err)
		}

		noPlug := t.TempDir()
		os.WriteFile(filepath.Join(noPlug, "package.json"), []byte(`{"devDependencies":{"vitest":"^2.0.0"}}`), 0o644)
		writeStubBin(t, noPlug, "vitest", "echo 'MISSING DEPENDENCY Cannot find dependency @vitest/coverage-v8' >&2\nexit 1\n")
		_, _, _, _, err = l.Coverage(noPlug, "")
		if err == nil || !strings.Contains(err.Error(), "@vitest/coverage-v8") {
			t.Fatalf("expected coverage plugin install hint, got %v", err)
		}

		noJunit := t.TempDir()
		os.WriteFile(filepath.Join(noJunit, "package.json"), []byte(`{"devDependencies":{"jest":"^29.0.0"}}`), 0o644)
		writeStubBin(t, noJunit, "jest", "echo 'Could not resolve a module for a custom reporter: jest-junit' >&2\nexit 1\n")
		_, _, _, _, err = l.Coverage(noJunit, "")
		if err == nil || !strings.Contains(err.Error(), "jest-junit") {
			t.Fatalf("expected jest-junit install hint, got %v", err)
		}
	})
}
