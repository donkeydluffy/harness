package typescript

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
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

	if runtime.GOOS == "windows" {
		t.Skip("Unix sh stub")
	}
	writePathBin := func(t *testing.T, binDir, name, script string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(binDir, name), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	const formalXML = `<testsuites><testsuite name="formal"/></testsuites>`
	setupRepo := func(t *testing.T, pkgJSON, extraFile string) (string, string, string) {
		t.Helper()
		dir, binDir := t.TempDir(), t.TempDir()
		if pkgJSON != "" {
			os.WriteFile(filepath.Join(dir, "package.json"), []byte(pkgJSON), 0o644)
		}
		if extraFile != "" {
			os.WriteFile(filepath.Join(dir, extraFile), []byte(""), 0o644)
		}
		repDir := filepath.Join(dir, ".harness", "reports")
		os.MkdirAll(repDir, 0o755)
		formalPath := filepath.Join(repDir, "ts.xml")
		os.WriteFile(formalPath, []byte(formalXML), 0o644)
		t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
		return dir, formalPath, binDir
	}
	assertCov := func(t *testing.T, dir, pat, formalPath string, wantTests []string) {
		t.Helper()
		passed, tests, executed, statements, err := l.Coverage(dir, pat)
		if err != nil || !passed || !reflect.DeepEqual(tests, wantTests) {
			t.Fatalf("passed=%v tests=%v err=%v", passed, tests, err)
		}
		if !reflect.DeepEqual(executed, map[string][]int{"src/store.ts": {4}}) ||
			!reflect.DeepEqual(statements, map[string][]int{"src/store.ts": {4, 5}}) {
			t.Fatalf("executed=%v statements=%v", executed, statements)
		}
		if got, _ := os.ReadFile(formalPath); string(got) != formalXML {
			t.Fatalf("正式报告被改动：%q", string(got))
		}
	}

	t.Run("bun_scripts_and_lockfile_lcov_isolation", func(t *testing.T) {
		for _, tc := range []struct{ name, pkgJSON, extraFile, pat string }{
			{"scripts_test_with_pattern", `{"scripts":{"test":"bun test"}}`, "", "IF_002([^0-9]|$)"},
			{"bunfig_without_scripts", `{"name":"demo"}`, "bunfig.toml", ""},
			{"bun_lock_without_pkg", "", "bun.lock", ""},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dir, formalPath, binDir := setupRepo(t, tc.pkgJSON, tc.extraFile)
				writePathBin(t, binDir, "bun", `[ "$1" = "test" ] || exit 2
cov="" junit="" pat="" prev="" flags=""
for a in "$@"; do
  case "$a" in --coverage|--coverage-reporter=lcov|--reporter=junit) flags="$flags $a" ;; --coverage-dir=*) cov="${a#*=}" ;; --reporter-outfile=*) junit="${a#*=}" ;; esac
  [ "$prev" = "-t" ] && pat="$a"; prev="$a"
done
[ "$flags" = " --coverage --coverage-reporter=lcov --reporter=junit" ] && [ -d "$cov" ] || exit 2
if [ -n "`+tc.pat+`" ] && [ "$pat" != "`+tc.pat+`" ]; then exit 2; fi
printf '<testsuites><testsuite name="bun"><testcase name="save IF_002"/><testcase name="skip"><skipped/></testcase></testsuite></testsuites>' > "$junit"
printf 'SF:src/store.ts\nDA:4,1\nDA:5,0\nend_of_record\nSF:%s/node_modules/pkg/a.js\nDA:1,1\nend_of_record\nSF:/tmp/outside/a.ts\nDA:1,1\nend_of_record\n' "$PWD" > "$cov/lcov.info"
`)
				assertCov(t, dir, tc.pat, formalPath, []string{"save IF_002"})
			})
		}
	})

	t.Run("node_test_nested_junit_and_lcov_isolation", func(t *testing.T) {
		dir, formalPath, binDir := setupRepo(t, `{"scripts":{"test":"node --import tsx --test"}}`, "")
		writePathBin(t, binDir, "node", `lcov="" junit="" pat="" next=""
for a in "$@"; do
  if [ "$next" = "lcov" ]; then lcov="${a#*=}"; next=""; continue; fi
  if [ "$next" = "junit" ]; then junit="${a#*=}"; next=""; continue; fi
  case "$a" in --test-reporter=lcov) next="lcov" ;; --test-reporter=junit) next="junit" ;; --test-name-pattern=*) pat="${a#*=}" ;; esac
done
case "$*" in *"--test"*"--experimental-test-coverage"*) ;; *) exit 2 ;; esac
[ "$pat" = "IF_002([^0-9]|$)" ] && [ -d "$(dirname "$lcov")" ] || exit 2
printf '<testsuites><testsuite name="outer"><testsuite name="inner"><testcase name="nested IF_002" file="%s/math.test.mjs"/><testcase name="skip"><skipped/></testcase></testsuite></testsuite><testcase name="top IF_002" file="%s/math.test.mjs"/><testcase name="other.test.mjs" classname="test" file="%s/other.test.mjs"/><testcase name="test/sub/other.test.mjs" classname="test" file="%s/test/sub/other.test.mjs"/></testsuites>' "$PWD" "$PWD" "$PWD" "$PWD" > "$junit"
printf 'SF:src/store.ts\nDA:4,2,chk\nDA:5,0\nend_of_record\nSF:%s/node_modules/pkg/index.js\nDA:1,1\nend_of_record\nSF:/tmp/outside/a.ts\nDA:1,1\nend_of_record\n' "$PWD" > "$lcov"
`)
		assertCov(t, dir, "IF_002([^0-9]|$)", formalPath, []string{"nested IF_002", "top IF_002"})
	})

	t.Run("runner_priority_AC_088_1_B1", func(t *testing.T) {
		mkReports := `cov="" junit=""
for a in "$@"; do case "$a" in --coverage.reportsDirectory=*|--coverageDirectory=*|--coverage-dir=*) cov="${a#*=}" ;; --outputFile=*|--reporter-outfile=*) junit="${a#*=}" ;; esac; done
mkdir -p "$cov"; printf '<testsuites><testsuite name="s"><testcase name="%s"/></testsuite></testsuites>' "$RUNNER_TAG" > "${junit:-$JEST_JUNIT_OUTPUT_FILE}"
printf 'SF:src/a.ts\nDA:1,1\nend_of_record\n' > "$cov/lcov.info"
`
		for _, tc := range []struct{ name, pkgJSON, lockFile, wantTag string }{
			{"bun_lock_and_vitest_selects_vitest", `{"devDependencies":{"vitest":"^2.0.0"},"scripts":{"test":"node --test"}}`, "bun.lock", "vitest"},
			{"bun_lock_and_jest_selects_jest", `{"devDependencies":{"jest":"^29.0.0"},"scripts":{"test":"node --test"}}`, "bun.lock", "jest"},
			{"bun_lockb_and_node_test_selects_bun", `{"scripts":{"test":"node --test"}}`, "bun.lockb", "bun"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dir, _, binDir := setupRepo(t, tc.pkgJSON, tc.lockFile)
				if tc.wantTag != "bun" {
					writeStubBin(t, dir, tc.wantTag, "RUNNER_TAG="+tc.wantTag+"\n"+mkReports)
					writePathBin(t, binDir, "bun", "exit 99\n")
				} else {
					writePathBin(t, binDir, "bun", "RUNNER_TAG=bun\n"+mkReports)
				}
				writePathBin(t, binDir, "node", "exit 99\n")
				if passed, tests, _, _, err := l.Coverage(dir, ""); err != nil || !passed || !reflect.DeepEqual(tests, []string{tc.wantTag}) {
					t.Fatalf("want %q, got passed=%v tests=%v err=%v", tc.wantTag, passed, tests, err)
				}
			})
		}
		for _, script := range []string{"node --test-reporter=spec a.js", "node build.js && custom-runner --test"} {
			nonMatch := t.TempDir()
			os.MkdirAll(filepath.Join(nonMatch, "bun.lock"), 0o755)
			os.WriteFile(filepath.Join(nonMatch, "package.json"), []byte(`{"scripts":{"test":"`+script+`"}}`), 0o644)
			if _, _, _, _, err := l.Coverage(nonMatch, ""); err == nil || !strings.Contains(err.Error(), "Bun") || !strings.Contains(err.Error(), "node --test") {
				t.Fatalf("script %q: expected all 4 runners in error, got %v", script, err)
			}
		}
	})

	t.Run("bun_and_node_test_errors_AC_088_1_E1", func(t *testing.T) {
		for _, tc := range []struct {
			name, pkgJSON, lockFile, binName, script, wantSub, forbidSub string
			emptyPath                                                    bool
		}{
			{"missing_bun_bin", `{"scripts":{"test":"bun test"}}`, "", "", "", bunInstall, "", true},
			{"missing_node_bin", `{"scripts":{"test":"node --test"}}`, "", "", "", nodeTestInstall, "", true},
			{"old_node_bad_option", `{"scripts":{"test":"node --test"}}`, "", "node", "printf 'l1\\nl2\\nl3\\nl4\\nl5\\nnode: bad option: --test-reporter\\n' >&2\nexit 9\n", nodeTestUpgrade, "l1", false},
			{"old_node_no_junit_pkg", `{"scripts":{"test":"node --test"}}`, "", "node", "echo \"Error [ERR_MODULE_NOT_FOUND]: Cannot find package 'junit'\" >&2\nexit 1\n", nodeTestUpgrade, "", false},
			{"old_bun_unknown_opt", "", "bun.lock", "bun", "echo \"error: unknown option '--coverage-reporter'\" >&2\nexit 1\n", bunUpgrade, "", false},
			{"node_missing_lcov", `{"scripts":{"test":"node --test"}}`, "", "node", "for a in \"$@\"; do case \"$a\" in --test-reporter-destination=*) d=\"${a#*=}\";; esac; done\necho '<testsuites><testsuite><testcase name=\"a\"/></testsuite></testsuites>' > \"$d\"; echo 'no lcov tail' >&2\n", nodeTestInstall, "", false},
			{"node_empty_lcov_0byte", `{"scripts":{"test":"node --test"}}`, "", "node", "lcov=\"\" junit=\"\" next=\"\"\nfor a in \"$@\"; do if [ \"$next\" = \"lcov\" ]; then lcov=\"${a#*=}\"; next=\"\"; continue; fi; if [ \"$next\" = \"junit\" ]; then junit=\"${a#*=}\"; next=\"\"; continue; fi; case \"$a\" in --test-reporter=lcov) next=\"lcov\" ;; --test-reporter=junit) next=\"junit\" ;; esac; done\necho '<testsuites><testsuite><testcase name=\"a\"/></testsuite></testsuites>' > \"$junit\"; : > \"$lcov\"\n", nodeTestInstall, "", false},
			{"bun_crash_no_reports", `{"scripts":{"test":"bun test"}}`, "", "bun", "echo 'syntax boom' >&2\nexit 1\n", bunInstall, "", false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dir, _, binDir := setupRepo(t, tc.pkgJSON, tc.lockFile)
				if tc.emptyPath {
					t.Setenv("PATH", binDir)
				} else {
					writePathBin(t, binDir, tc.binName, tc.script)
				}
				if _, _, _, _, err := l.Coverage(dir, ""); err == nil || !strings.Contains(err.Error(), tc.wantSub) || (tc.forbidSub != "" && strings.Contains(err.Error(), tc.forbidSub)) {
					t.Fatalf("expected %q (not %q), got %v", tc.wantSub, tc.forbidSub, err)
				}
			})
		}
	})
}
