package java

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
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

func touchFiles(t *testing.T, root string, rels ...string) {
	t.Helper()
	for _, rel := range rels {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("// src\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func stubPATH(bin string) string {
	return bin + string(os.PathListSeparator) + "/bin" + string(os.PathListSeparator) + "/usr/bin"
}

func TestCoverage_IF_040(t *testing.T) {
	var l Lang
	var _ spec.Coverer = l

	t.Run("maven_wrapper_priority_multimodule_regex_and_stale_cleanup", func(t *testing.T) {
		root := t.TempDir()
		bin := t.TempDir()
		t.Setenv("PATH", stubPATH(bin))
		writeStub(t, filepath.Join(bin, "mvn"), "echo 'PATH mvn should not win over mvnw' >&2; exit 2\n")
		touchFiles(t, root, "pom.xml",
			"src/main/java/com/example/Store.java",
			"sub-a/src/main/java/com/example/ModA.java",
			"custom/src/jvmMain/kotlin/com/example/Custom.kt",
			"target/generated-sources/com/example/Gen.java",
		)
		outside := filepath.Join(t.TempDir(), "Secret.java")
		if err := os.WriteFile(outside, []byte("// outside\n"), 0o644); err == nil {
			_ = os.Symlink(outside, filepath.Join(root, "src", "main", "java", "Secret.java"))
		}
		repDir := filepath.Join(root, ".harness", "reports")
		if err := os.MkdirAll(repDir, 0o755); err != nil {
			t.Fatal(err)
		}
		formal := `<testsuite name="formal"/>`
		if err := os.WriteFile(filepath.Join(repDir, "java.xml"), []byte(formal), 0o644); err != nil {
			t.Fatal(err)
		}
		touchFiles(t, root, "target/jacoco.exec", "target/surefire-reports/TEST-Old.xml", "target/site/jacoco/jacoco.xml")

		script := `args="$*"
case "$args" in
  *"test jacoco:report -DfailIfNoTests=false -Dmaven.test.failure.ignore=true"*) ;;
  *) echo "unexpected mvn args: $args" >&2; exit 2 ;;
esac
if [ -f target/jacoco.exec ] || [ -f target/surefire-reports/TEST-Old.xml ]; then
  echo "stale artifacts not cleaned" >&2; exit 2
fi
mkdir -p target/surefire-reports target/site/jacoco sub-a/target/site/jacoco
touch target/jacoco.exec
case "$args" in
  *"-Dtest=*#*IF_002*"*)
    cat > target/surefire-reports/TEST-StoreTest.xml <<'EOF'
<testsuite name="com.example.StoreTest">
  <testcase name="save_IF_002()" classname="com.example.StoreTest"/>
  <testcase name="save_IF_002(int)[1]" classname="com.example.StoreTest"/>
  <testcase name="save_IF_0020()" classname="com.example.StoreTest"/>
  <testcase name="skip_IF_002()" classname="com.example.StoreTest"><skipped/></testcase>
</testsuite>
EOF
    cat > target/site/jacoco/jacoco.xml <<'EOF'
<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<!DOCTYPE report PUBLIC "-//JACOCO//DTD Report 1.1//EN" "report.dtd">
<report name="root">
  <package name="com/example">
    <sourcefile name="Store.java">
      <line nr="10" mi="0" ci="3"/>
      <line nr="11" mi="2" ci="0"/>
      <line nr="12" mi="0" ci="0"/>
    </sourcefile>
    <sourcefile name="Custom.kt"><line nr="3" mi="0" ci="1"/></sourcefile>
    <sourcefile name="Gen.java"><line nr="1" mi="0" ci="1"/></sourcefile>
    <sourcefile name="../../outside/Evil.java"><line nr="1" mi="0" ci="1"/></sourcefile>
  </package>
  <package name=""><sourcefile name="Secret.java"><line nr="1" mi="0" ci="1"/></sourcefile></package>
</report>
EOF
    cat > sub-a/target/site/jacoco/jacoco.xml <<'EOF'
<report name="sub-a"><package name="com/example"><sourcefile name="ModA.java"><line nr="5" mi="0" ci="2"/></sourcefile></package></report>
EOF
    ;;
  *"-Dtest=*#*IF_003*"*)
    cat > target/surefire-reports/TEST-ApiTest.xml <<'EOF'
<testsuites><testsuite name="com.example.ApiTest"><testcase name="call_IF_003" classname="com.example.ApiTest"/></testsuite></testsuites>
EOF
    cat > target/site/jacoco/jacoco.xml <<'EOF'
<report name="root"><package name="com/example"><sourcefile name="Store.java"><line nr="20" mi="0" ci="1"/></sourcefile></package></report>
EOF
    ;;
esac
`
		writeStub(t, filepath.Join(root, "mvnw"), script)

		passed, tests, execMap, stmtMap, err := l.Coverage(root, "IF_002([^0-9]|$)")
		if err != nil {
			t.Fatalf("Maven IF_002 err: %v", err)
		}
		wantTests := []string{"save_IF_002()", "save_IF_002(int)[1]"}
		if !passed || !reflect.DeepEqual(tests, wantTests) {
			t.Fatalf("passed=%v tests=%v want=%v", passed, tests, wantTests)
		}
		wantExec := map[string][]int{
			"custom/src/jvmMain/kotlin/com/example/Custom.kt": {3},
			"src/main/java/com/example/Store.java":            {10},
			"sub-a/src/main/java/com/example/ModA.java":       {5},
		}
		wantStmt := map[string][]int{
			"custom/src/jvmMain/kotlin/com/example/Custom.kt": {3},
			"src/main/java/com/example/Store.java":            {10, 11},
			"sub-a/src/main/java/com/example/ModA.java":       {5},
		}
		if !reflect.DeepEqual(execMap, wantExec) || !reflect.DeepEqual(stmtMap, wantStmt) {
			t.Fatalf("exec=%v stmt=%v", execMap, stmtMap)
		}
		// 紧接着同一秒内跑 IF_003：不能复用 IF_002 的 StoreTest 或 sub-a 覆盖率。
		passed, tests, execMap, stmtMap, err = l.Coverage(root, "IF_003([^0-9]|$)")
		if err != nil || !passed || !reflect.DeepEqual(tests, []string{"call_IF_003"}) {
			t.Fatalf("IF_003 passed=%v tests=%v err=%v", passed, tests, err)
		}
		if !reflect.DeepEqual(execMap, map[string][]int{"src/main/java/com/example/Store.java": {20}}) ||
			!reflect.DeepEqual(stmtMap, map[string][]int{"src/main/java/com/example/Store.java": {20}}) {
			t.Fatalf("IF_003 leaked stale coverage: exec=%v stmt=%v", execMap, stmtMap)
		}
		if got, _ := os.ReadFile(filepath.Join(repDir, "java.xml")); string(got) != formal {
			t.Fatalf(".harness/reports modified: %q", string(got))
		}
	})

	t.Run("gradle_kts_kotlin_and_symlink_root", func(t *testing.T) {
		base := t.TempDir()
		realDir := filepath.Join(base, "real")
		linkDir := filepath.Join(base, "link")
		touchFiles(t, realDir, "build.gradle.kts", "app/src/main/kotlin/com/example/App.kt")
		if err := os.Symlink(realDir, linkDir); err != nil {
			t.Skipf("symlink unsupported: %v", err)
		}
		script := `args="$*"
case "$args" in
  "test --tests *IF_002* jacocoTestReport --rerun-tasks --continue") ;;
  *) echo "unexpected gradle args: $args" >&2; exit 2 ;;
esac
mkdir -p build/test-results/test build/reports/jacoco/jacocoTestReport
cat > build/test-results/test/TEST-AppKtTest.xml <<'EOF'
<testsuite name="AppKtTest"><testcase name="handle_IF_002()" classname="com.example.AppKtTest"/></testsuite>
EOF
cat > build/reports/jacoco/jacocoTestReport/jacocoTestReport.xml <<'EOF'
<report name="root"><group name="app"><package name="com/example"><sourcefile name="App.kt"><line nr="7" mi="0" ci="2"/><line nr="8" mi="1" ci="0"/></sourcefile></package></group></report>
EOF
`
		writeStub(t, filepath.Join(realDir, "gradlew"), script)
		passed, tests, execMap, stmtMap, err := l.Coverage(linkDir, "IF_002([^0-9]|$)")
		if err != nil || !passed || !reflect.DeepEqual(tests, []string{"handle_IF_002()"}) {
			t.Fatalf("gradle passed=%v tests=%v err=%v", passed, tests, err)
		}
		if !reflect.DeepEqual(execMap, map[string][]int{"app/src/main/kotlin/com/example/App.kt": {7}}) ||
			!reflect.DeepEqual(stmtMap, map[string][]int{"app/src/main/kotlin/com/example/App.kt": {7, 8}}) {
			t.Fatalf("exec=%v stmt=%v", execMap, stmtMap)
		}
	})

	t.Run("failed_tests_and_path_fallback", func(t *testing.T) {
		root := t.TempDir()
		bin := t.TempDir()
		t.Setenv("PATH", stubPATH(bin))
		touchFiles(t, root, "build.gradle", "src/main/java/com/example/Svc.java", "build/jacoco/test.exec")
		if err := os.WriteFile(filepath.Join(root, "gradlew"), []byte("#!/bin/sh\nexit 2\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		script := `if [ -f build/jacoco/test.exec ]; then echo "stale exec" >&2; exit 2; fi
mkdir -p build/test-results/test build/reports/jacoco/test
cat > build/test-results/test/TEST-SvcTest.xml <<'EOF'
<testsuite name="SvcTest"><testcase name="run_IF_002"><failure message="boom"/></testcase></testsuite>
EOF
cat > build/reports/jacoco/test/jacocoTestReport.xml <<'EOF'
<report name="root"><package name="com/example"><sourcefile name="Svc.java"><line nr="3" mi="1" ci="0"/></sourcefile></package></report>
EOF
exit 1
`
		writeStub(t, filepath.Join(bin, "gradle"), script)
		passed, tests, execMap, stmtMap, err := l.Coverage(root, "")
		if err != nil {
			t.Fatalf("failed test with valid reports should not error: %v", err)
		}
		if passed || !reflect.DeepEqual(tests, []string{"run_IF_002"}) || len(execMap) != 0 ||
			!reflect.DeepEqual(stmtMap, map[string][]int{"src/main/java/com/example/Svc.java": {3}}) {
			t.Fatalf("passed=%v tests=%v exec=%v stmt=%v", passed, tests, execMap, stmtMap)
		}
	})

	t.Run("missing_binaries", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		mvnMissing := t.TempDir()
		touchFiles(t, mvnMissing, "pom.xml")
		if _, _, _, _, err := l.Coverage(mvnMissing, ""); err == nil || !strings.Contains(err.Error(), mvnHint) {
			t.Fatalf("missing mvn err=%v", err)
		}
		grdMissing := t.TempDir()
		touchFiles(t, grdMissing, "build.gradle")
		if _, _, _, _, err := l.Coverage(grdMissing, ""); err == nil || !strings.Contains(err.Error(), grdHint) {
			t.Fatalf("missing gradle err=%v", err)
		}
	})

	t.Run("errors_and_zero_match", func(t *testing.T) {
		empty := t.TempDir()
		if _, _, _, _, err := l.Coverage(empty, "[invalid"); err == nil {
			t.Fatal("invalid regex should error")
		}
		if _, _, _, _, err := l.Coverage(empty, ""); err == nil || !strings.Contains(err.Error(), "pom.xml") {
			t.Fatalf("missing build config err=%v", err)
		}

		noPlugMvn := t.TempDir()
		touchFiles(t, noPlugMvn, "pom.xml")
		writeStub(t, filepath.Join(noPlugMvn, "mvnw"), "echo \"[ERROR] Could not find goal 'report' in plugin org.jacoco:jacoco-maven-plugin\" >&2\nexit 1\n")
		if _, _, _, _, err := l.Coverage(noPlugMvn, ""); err == nil || !strings.Contains(err.Error(), "jacoco-maven-plugin") {
			t.Fatalf("missing jacoco maven plugin err=%v", err)
		}
		noPlugGrd := t.TempDir()
		touchFiles(t, noPlugGrd, "build.gradle")
		writeStub(t, filepath.Join(noPlugGrd, "gradlew"), "echo \"Task 'jacocoTestReport' not found in root project\" >&2\nexit 1\n")
		if _, _, _, _, err := l.Coverage(noPlugGrd, ""); err == nil || !strings.Contains(err.Error(), "id 'jacoco'") || !strings.Contains(err.Error(), "xml.required = true") {
			t.Fatalf("missing jacoco gradle plugin err=%v", err)
		}

		noCovXML := t.TempDir()
		touchFiles(t, noCovXML, "pom.xml")
		writeStub(t, filepath.Join(noCovXML, "mvnw"), "mkdir -p target/surefire-reports\necho '<testsuite><testcase name=\"t\"/></testsuite>' > target/surefire-reports/TEST-T.xml\nexit 0\n")
		if _, _, _, _, err := l.Coverage(noCovXML, ""); err == nil || !strings.Contains(err.Error(), "jacoco-maven-plugin") {
			t.Fatalf("missing jacoco xml err=%v", err)
		}

		compileFail := t.TempDir()
		touchFiles(t, compileFail, "pom.xml")
		writeStub(t, filepath.Join(compileFail, "mvnw"), "echo 'Compilation failure in Foo.java' >&2\nexit 1\n")
		if _, _, _, _, err := l.Coverage(compileFail, ""); err == nil || !strings.Contains(err.Error(), "Compilation failure") || !strings.Contains(err.Error(), mvnHint) {
			t.Fatalf("compile fail err=%v", err)
		}

		compileErr := t.TempDir()
		touchFiles(t, compileErr, "pom.xml", "src/main/java/A.java")
		writeStub(t, filepath.Join(compileErr, "mvnw"), `mkdir -p target/surefire-reports target/site/jacoco
echo '<testsuite><testcase name="ok_IF_002"/></testsuite>' > target/surefire-reports/TEST-A.xml
echo '<report><package name=""><sourcefile name="A.java"><line nr="1" mi="0" ci="1"/></sourcefile></package></report>' > target/site/jacoco/jacoco.xml
echo 'COMPILATION ERROR' >&2
exit 1
`)
		if _, _, _, _, err := l.Coverage(compileErr, "IF_002"); err == nil || !strings.Contains(err.Error(), "COMPILATION ERROR") {
			t.Fatalf("compile error must fail: err=%v", err)
		}

		noJUnit := t.TempDir()
		touchFiles(t, noJUnit, "pom.xml")
		writeStub(t, filepath.Join(noJUnit, "mvnw"), "echo l1\necho l2\necho l3\necho l4\necho l5\necho l6\nexit 0\n")
		if _, _, _, _, err := l.Coverage(noJUnit, ""); err == nil || strings.Contains(err.Error(), "l1") || !strings.Contains(err.Error(), "l6") {
			t.Fatalf("missing junit err=%v", err)
		}

		zeroMvnEmpty := t.TempDir()
		touchFiles(t, zeroMvnEmpty, "pom.xml")
		writeStub(t, filepath.Join(zeroMvnEmpty, "mvnw"), "mkdir -p target/surefire-reports\necho '<testsuite tests=\"0\"/>' > target/surefire-reports/TEST-Empty.xml\nexit 0\n")
		if passed, tests, execMap, stmtMap, err := l.Coverage(zeroMvnEmpty, "IF_999([^0-9]|$)"); err != nil || passed || len(tests) != 0 || len(execMap) != 0 || len(stmtMap) != 0 {
			t.Fatalf("maven zero match empty junit: passed=%v tests=%v exec=%v stmt=%v err=%v", passed, tests, execMap, stmtMap, err)
		}
		zeroMvn := t.TempDir()
		touchFiles(t, zeroMvn, "pom.xml")
		writeStub(t, filepath.Join(zeroMvn, "mvnw"), "echo '[INFO] No tests to run.'\nexit 0\n")
		if passed, tests, execMap, stmtMap, err := l.Coverage(zeroMvn, "IF_999([^0-9]|$)"); err != nil || passed || len(tests) != 0 || len(execMap) != 0 || len(stmtMap) != 0 {
			t.Fatalf("maven zero match: passed=%v tests=%v exec=%v stmt=%v err=%v", passed, tests, execMap, stmtMap, err)
		}
		zeroGrd := t.TempDir()
		touchFiles(t, zeroGrd, "build.gradle")
		// Regression: Gradle output mentioning :jacocoTestReport alongside No tests found must still be zero-match, not missing-plugin error
		writeStub(t, filepath.Join(zeroGrd, "gradlew"), "echo '> Task :jacocoTestReport SKIPPED'\necho '> No tests found for given includes: [*IF_999*]' >&2\nexit 1\n")
		if passed, tests, execMap, stmtMap, err := l.Coverage(zeroGrd, "IF_999([^0-9]|$)"); err != nil || passed || len(tests) != 0 || len(execMap) != 0 || len(stmtMap) != 0 {
			t.Fatalf("gradle zero match: passed=%v tests=%v exec=%v stmt=%v err=%v", passed, tests, execMap, stmtMap, err)
		}

		// Regression: multi-module Gradle where sub-a matches and sub-b fails with no tests found, plus package named build/target & aggregate group in sub-dir
		multiGrd := t.TempDir()
		touchFiles(t, multiGrd, "build.gradle", "sub-a/src/main/java/com/example/build/Config.java", "agg/target/dummy")
		writeStub(t, filepath.Join(multiGrd, "gradlew"), `mkdir -p sub-a/build/test-results/test agg/build/reports/jacoco/test
cat > sub-a/build/test-results/test/TEST-ConfigTest.xml <<'EOF'
<testsuite name="ConfigTest"><testcase name="cfg_IF_002()"/></testsuite>
EOF
cat > agg/build/reports/jacoco/test/jacocoTestReport.xml <<'EOF'
<report name="agg"><group name="sub-a"><package name="com/example/build"><sourcefile name="Config.java"><line nr="4" mi="0" ci="1"/></sourcefile></package></group></report>
EOF
echo "> Task :sub-b:test FAILED" >&2
echo "> No tests found for given includes: [*IF_002*]" >&2
exit 1
`)
		if passed, tests, execMap, stmtMap, err := l.Coverage(multiGrd, "IF_002([^0-9]|$)"); err != nil || !passed ||
			!reflect.DeepEqual(tests, []string{"cfg_IF_002()"}) ||
			!reflect.DeepEqual(execMap, map[string][]int{"sub-a/src/main/java/com/example/build/Config.java": {4}}) ||
			!reflect.DeepEqual(stmtMap, map[string][]int{"sub-a/src/main/java/com/example/build/Config.java": {4}}) {
			t.Fatalf("multi-module gradle regression: passed=%v tests=%v exec=%v stmt=%v err=%v", passed, tests, execMap, stmtMap, err)
		}
	})
}
