package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type r22UnitRep struct {
	Interfaces map[string]struct {
		Tests    []string
		Passed   bool
		EntryHit bool
	}
	Modules map[string]float64
	Lines   map[string]struct{ Hit, Total int }
}

func r22Stub(t *testing.T, dir, rel, body string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Unix sh stub")
	}
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("#!/bin/sh\nPATH=/bin:/usr/bin\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func r22Bins(t *testing.T, scripts map[string]string) string {
	t.Helper()
	bin := t.TempDir()
	for name, body := range scripts {
		r22Stub(t, bin, name, body)
	}
	return bin
}

func r22UnitRepo(t *testing.T, lang, modPaths, cwd string, mixedGo bool, extra map[string]string) string {
	t.Helper()
	langs, tools := `["`+lang+`"]`, ""
	if mixedGo {
		langs = `["go", "` + lang + `"]`
	}
	if cwd != "" {
		tools = `, "tools": {"` + lang + `": {"cwd": "` + cwd + `"}}`
	}
	files := map[string]string{
		"harness.json":             `{"languages": ` + langs + `, "sourcePaths": ["internal/**", "src/**", "tests/**", "services/**", "native/**"]` + tools + `}`,
		"internal/store/store.go":  "",
		"internal/api/api_test.go": apiTest,
	}
	for k, v := range extra {
		files[k] = v
	}
	dir := anchorRepo(t, files)
	editFile(t, dir, "docs/architecture/overview.md", "internal/store/**", modPaths)
	if !mixedGo {
		editFile(t, dir, "docs/architecture/overview.md", "- Core: true\n- Coverage: 80", "- Core: false")
		os.RemoveAll(filepath.Join(dir, "internal"))
	} else {
		runGoTests(t, dir)
	}
	return dir
}

func r22UnitOK(t *testing.T, dir, pathEnv string) r22UnitRep {
	t.Helper()
	if r := runWithPath(t, dir, pathEnv, "check", "unit"); r.Code != 0 {
		t.Fatalf("harness check unit 失败：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	checkNoWarn(t, dir, "unit.02", "unit.03")
	var rep r22UnitRep
	if err := json.Unmarshal([]byte(readFile(t, dir, ".harness/reports/unit.json")), &rep); err != nil {
		t.Fatal(err)
	}
	cov := rep.Interfaces["IF-002"]
	if !cov.EntryHit || !cov.Passed || len(cov.Tests) == 0 || rep.Modules["MOD-02"] != 100 {
		t.Fatalf("unit.json 未记录 IF-002 入口命中或 MOD-02 覆盖率：%+v", rep)
	}
	return rep
}

func r22UnitFail(t *testing.T, dir, pathEnv string, wants ...string) {
	t.Helper()
	r := runWithPath(t, dir, pathEnv, "check", "unit")
	out := r.Stdout + r.Stderr
	if r.Code == 0 {
		t.Fatalf("期望非 0 退出码：%s", out)
	}
	for _, w := range wants {
		if !strings.Contains(out, w) {
			t.Fatalf("输出缺少 %q：%s", w, out)
		}
	}
}

func r22GitMainFeat(t *testing.T, dir string) {
	t.Helper()
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "init")
	git(t, dir, "checkout", "-q", "-b", "feat")
}

// ---- FR-086 / AC-086-1: C# 测试有效性检查器 ----

func r22CSRepo(t *testing.T, extra map[string]string) string {
	t.Helper()
	files := traced(t, basePRD,
		"overview.md", "- Paths: internal/api/**\n- Public: internal/api/api.go", "- Paths: src/App.Api/**\n- Public: src/App.Api/Api.cs",
		"overview.md", "- Paths: internal/store/**\n- Public: internal/store/store.go", "- Paths: src/App.Store/**, src/App.Store.Mocks/**\n- Public: src/App.Store/Store.cs")
	files["harness.json"] = `{"languages": ["csharp"], "sourcePaths": ["src/**", "tests/**", "**/*.csproj", "**/*.xaml"], "baseline": "main"}`
	files["src/App.Api/App.Api.csproj"] = `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><RootNamespace>App.Api</RootNamespace></PropertyGroup></Project>`
	files["src/App.Api/Api.cs"] = "namespace App.Api;\npublic class Api { public static int Serve() => 1; }\n"
	files["src/App.Store/App.Store.csproj"] = `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><RootNamespace>App.Store</RootNamespace></PropertyGroup></Project>`
	files["src/App.Store/Store.cs"] = "namespace App.Store;\npublic interface IStore { int Save(); }\npublic class Store : IStore { public int Save() => 1; }\n"
	files["src/App.Store.Mocks/App.Store.Mocks.csproj"] = `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><RootNamespace>App.Store.Mocks</RootNamespace></PropertyGroup></Project>`
	files["src/App.Store.Mocks/FakeStore.cs"] = "namespace App.Store.Mocks;\npublic class FakeStore {}\n"
	for k, v := range extra {
		files[k] = v
	}
	return writeTree(t, files)
}

func TestRelease22_AC_086_1_N1(t *testing.T) {
	dir := r22CSRepo(t, map[string]string{
		"tests/App.Tests/AllTests.cs": "using Xunit;\nusing NUnit.Framework;\nusing Microsoft.VisualStudio.TestTools.UnitTesting;\nusing FluentAssertions;\nusing App.Api;\nusing App.Store;\npublic class AllTests {\n    [Fact] public void Xunit_AC_001_1_N1() { var got = Api.Serve(); Assert.Equal(1, got); }\n    [Theory] [InlineData(1)] public void XunitExpr_AC_001_1_E1(int x) => Assert.Equal(1, x);\n    [TestMethod] [ExpectedException(typeof(System.InvalidOperationException))] public void Ms_IF_001() { Api.Serve(); }\n    [Test] public void NUnit_IF_002() { var got = new Store().Save(); got.Should().Be(1); }\n}\n",
	})
	checkNoWarn(t, dir, "test.04", "test.05")
}

func TestRelease22_AC_086_1_E1(t *testing.T) {
	dir := r22CSRepo(t, map[string]string{
		"tests/App.Tests/BadTests.cs": "using Xunit;\nusing NUnit.Framework;\npublic class BadTests {\n    [Fact]\n    public void Empty_AC_001_1_N1() {}\n    [Test]\n    public void TrivTrue_IF_001() { Assert.True(true); }\n    [Fact]\n    public void TrivEq_IF_002() { var got = 1; Assert.Equal(got, got); }\n}\n",
	})
	c := checkJSON(t, dir, "test.04")
	for _, tc := range []struct {
		name, msg string
		line      int
	}{{"Empty_AC_001_1_N1", "没有断言", 4}, {"TrivTrue_IF_001", "只有恒真断言", 6}, {"TrivEq_IF_002", "只有恒真断言", 8}} {
		if v := wantViolation(t, c, "test.04", tc.name, tc.msg); v.Line != tc.line {
			t.Fatalf("行号应为 %d：%+v", tc.line, v)
		}
	}
}

func TestRelease22_AC_086_1_E2(t *testing.T) {
	dir := r22CSRepo(t, map[string]string{
		"tests/App.Tests/StoreTests.cs":  "using App.Store;\nusing Moq;\nusing NSubstitute;\nusing FakeItEasy;\nusing Xunit;\npublic class StoreTests {\n    [Fact] public void Save_IF_002() { _ = new Mock<IStore>(); Assert.NotNull(new Store()); }\n    [Fact] public void SaveSub_IF_002() { _ = Substitute.For<IStore>(); Assert.NotNull(new Store()); }\n    [Fact] public void SaveFake_IF_002() { _ = A.Fake<IStore>(); Assert.NotNull(new Store()); }\n}\n",
		"tests/App.Tests/MockNsTests.cs": "using App.Store.Mocks;\nusing Xunit;\npublic class MockNsTests {\n    [Fact] public void SaveNs_IF_002() { Assert.NotNull(new FakeStore()); }\n}\n",
	})
	c := checkJSON(t, dir, "test.05")
	for _, name := range []string{"Save_IF_002", "SaveSub_IF_002", "SaveFake_IF_002"} {
		wantViolation(t, c, "test.05", name, "MOD-02", "App.Store")
	}
	wantViolation(t, c, "test.05", "SaveNs_IF_002", "MOD-02", "App.Store.Mocks")
}

func TestRelease22_AC_086_1_E3(t *testing.T) {
	hdr := "using Xunit;\nusing App.Api;\npublic class InitTests {\n    "
	dir := r22CSRepo(t, map[string]string{"tests/App.Tests/InitTests.cs": hdr + "[Fact]\n    public void Init_AC_001_1_N1() { var a = Api.Serve(); Assert.Equal(1, a); Assert.NotEqual(0, a); }\n}\n"})
	r22GitMainFeat(t, dir)
	for _, tc := range []struct{ src, want string }{
		{hdr + "[Fact]\n    public void Init_AC_001_1_N1() { var a = Api.Serve(); Assert.Equal(1, a); }\n}\n", "从 2 个减到 1 个"},
		{hdr + "[Fact(Skip = \"wip\")]\n    public void Init_AC_001_1_N1() { var a = Api.Serve(); Assert.Equal(1, a); Assert.NotEqual(0, a); }\n}\n", "新增了跳过标记"},
		{hdr + "[TestMethod] [Ignore(\"wip\")]\n    public void Init_AC_001_1_N1() { var a = Api.Serve(); Assert.Equal(1, a); Assert.NotEqual(0, a); }\n}\n", "新增了跳过标记"},
		{"// removed\n", "被删除"},
	} {
		writeFile(t, dir, "tests/App.Tests/InitTests.cs", tc.src)
		wantViolation(t, checkJSON(t, dir, "test.06"), "test.06", "Init_AC_001_1_N1", tc.want)
	}
}

func TestRelease22_AC_086_1_B1(t *testing.T) {
	hdr := "using App.Store;\nusing App.Store.Mocks;\nusing Moq;\nusing Xunit;\npublic class IntTests {\n"
	dir := r22CSRepo(t, map[string]string{
		"src/App.Api/Main.xaml":                  "<Window><!-- [Fact] public void XamlFake_IF_001() {} --></Window>\n",
		"tests/App.IntegrationTests/IntTests.cs": hdr + "    [Fact] public void Save_IF_002() { _ = new Mock<IStore>(); Assert.NotNull(new Store()); }\n}\n",
	})
	r22GitMainFeat(t, dir)
	writeFile(t, dir, "tests/App.IntegrationTests/IntTests.cs", hdr+"    // [Fact] public void FakeCmt_AC_001_1_N1() {} Assert.Skip(\"c\");\n    [Fact] public void Save_IF_002() {\n        var s1 = \"[Fact] public void FakeStr_IF_002() {} Assert.Skip(\\\"x\\\");\";\n        var s2 = @\"Assert.Ignore() [Test] public void FakeVerb_IF_002() {}\";\n        var s3 = $\"Assert.True(true) {s1}\";\n        var s4 = \"\"\"\n        [Fact(Skip = \"raw\")] public void FakeRaw_IF_002() {}\n        \"\"\";\n        _ = new Mock<IStore>(); Assert.NotNull(s4);\n    }\n}\n")
	checkNoWarn(t, dir, "test.04", "test.05", "test.06")
	// 独立验证注释与四类字符串中的伪断言不被计入：仅含伪断言时 test.04 必须报"没有断言"
	writeFile(t, dir, "tests/App.IntegrationTests/IntTests.cs", hdr+"    [Fact] public void Save_IF_002() {\n        // Assert.Equal(1, 2);\n        var a = \"Assert.NotNull(x);\";\n        var b = @\"Assert.True(ok);\";\n        var c = $\"Should.Be(1) {a}\";\n        var d = \"\"\"\n        got.Should().Be(1);\n        \"\"\";\n    }\n}\n")
	wantViolation(t, checkJSON(t, dir, "test.04"), "test.04", "Save_IF_002", "没有断言")
}

// ---- FR-087 / AC-087-1: Python 覆盖率采集 ----

func r22PyStub(hit, extra string) string {
	return `hasCov=""; cov=""; ju=""; for a in "$@"; do case "$a" in --cov=.) hasCov=1;; --cov-report=xml:*) cov="${a#*:}";; --junitxml=*) ju="${a#*=}";; esac; done; [ -n "$hasCov" ] && [ -n "$cov" ] && [ -n "$ju" ] || exit 2` + "\n" + extra +
		`printf '<testsuites><testsuite name="p"><testcase name="test_IF_002"/></testsuite></testsuites>' > "$ju"` + "\n" +
		`printf '<coverage><sources><source>%s</source></sources><packages><package name="s"><classes><class filename="src/store.py"><lines><line number="3" hits="%s"/></lines></class></classes></package></packages></coverage>' "$PWD" "` + hit + `" > "$cov"` + "\n"
}

func r22PyFiles(p string) map[string]string {
	return map[string]string{p + "src/store.py": "# harness:IF-002\ndef save(x: int) -> int:\n    return x + 1\n", p + "tests/test_store.py": "def test_IF_002():\n    assert save(1) == 2\n", ".harness/reports/pytest.xml": `<testsuites><testsuite name="p"><testcase name="test_IF_002"/></testsuite></testsuites>`}
}

func TestRelease22_AC_087_1_N1(t *testing.T) {
	dir := r22UnitRepo(t, "python", "src/**", "", false, r22PyFiles(""))
	r22Stub(t, dir, ".venv/bin/pytest", r22PyStub("1", ""))
	r22UnitOK(t, dir, t.TempDir())
}

func TestRelease22_AC_087_1_E1(t *testing.T) {
	dir := r22UnitRepo(t, "python", "src/**", "", false, r22PyFiles(""))
	r22Stub(t, dir, ".venv/bin/pytest", r22PyStub("0", ""))
	runWithPath(t, dir, t.TempDir(), "check", "unit")
	wantViolation(t, checkJSON(t, dir, "unit.02"), "unit.02", "没有调用 IF-002")
}

func TestRelease22_AC_087_1_E2(t *testing.T) {
	dir1 := r22UnitRepo(t, "python", "src/**", "", false, r22PyFiles(""))
	r22UnitFail(t, dir1, t.TempDir(), "pip install pytest pytest-cov")
	dir2 := r22UnitRepo(t, "python", "src/**", "", false, r22PyFiles(""))
	r22Stub(t, dir2, ".venv/bin/pytest", "echo 'pytest: error: unrecognized arguments: --cov=.' >&2\nexit 4\n")
	r22UnitFail(t, dir2, t.TempDir(), "pip install pytest pytest-cov", "unrecognized arguments: --cov")
}

func TestRelease22_AC_087_1_B1(t *testing.T) {
	files := r22PyFiles("services/py/")
	files[".coverage"], files["services/py/.coverage"] = "keep-root", "keep-sub"
	dir := r22UnitRepo(t, "python", "services/py/src/**", "services/py", false, files)
	formal := readFile(t, dir, ".harness/reports/pytest.xml")
	t.Setenv("COVERAGE_FILE", filepath.Join(dir, "services", "py", ".coverage"))
	r22Stub(t, dir, "services/py/.venv/bin/pytest", r22PyStub("1", "[ -n \"$COVERAGE_FILE\" ] || exit 2\necho dirty > \"$COVERAGE_FILE\"\n"))
	rep := r22UnitOK(t, dir, t.TempDir())
	if readFile(t, dir, ".coverage") != "keep-root" || readFile(t, dir, "services/py/.coverage") != "keep-sub" || readFile(t, dir, ".harness/reports/pytest.xml") != formal {
		t.Fatalf("子目录 python 隔离校验失败：%+v", rep)
	}
}

// ---- FR-087 / AC-087-2: Java/Kotlin 覆盖率采集 ----

func r22JavaFiles() map[string]string {
	return map[string]string{"pom.xml": "<project/>", "src/main/java/com/example/Store.java": "package com.example;\npublic class Store {\n    // harness:IF-002\n    public int save() {\n        return 1;\n    }\n}\n", "src/test/java/com/example/StoreTest.java": "package com.example;\npublic class StoreTest { @Test public void save_IF_002() {} }\n", ".harness/reports/java.xml": `<testsuite name="StoreTest"><testcase name="save_IF_002" classname="com.example.StoreTest"/></testsuite>`}
}

func r22MvnStub(mi, ci string) string {
	return "case \"$*\" in *\"test jacoco:report\"*) ;; *) exit 2;; esac\nmkdir -p target/surefire-reports target/site/jacoco\n" +
		`printf '<testsuite name="StoreTest"><testcase name="save_IF_002" classname="com.example.StoreTest"/></testsuite>' > target/surefire-reports/TEST-StoreTest.xml` + "\n" +
		`printf '<report name="d"><package name="com/example"><sourcefile name="Store.java"><line nr="5" mi="` + mi + `" ci="` + ci + `"/></sourcefile></package></report>' > target/site/jacoco/jacoco.xml` + "\n"
}

func TestRelease22_AC_087_2_N1(t *testing.T) {
	dir := r22UnitRepo(t, "java", "src/main/java/**", "", false, r22JavaFiles())
	r22Stub(t, dir, "mvnw", r22MvnStub("0", "2"))
	r22UnitOK(t, dir, t.TempDir())
}

func TestRelease22_AC_087_2_E1(t *testing.T) {
	dir := r22UnitRepo(t, "java", "src/main/java/**", "", false, r22JavaFiles())
	r22Stub(t, dir, "mvnw", r22MvnStub("1", "0"))
	runWithPath(t, dir, t.TempDir(), "check", "unit")
	wantViolation(t, checkJSON(t, dir, "unit.02"), "unit.02", "没有调用 IF-002")
}

func TestRelease22_AC_087_2_E2(t *testing.T) {
	dir1 := r22UnitRepo(t, "java", "src/main/java/**", "", false, r22JavaFiles())
	r22UnitFail(t, dir1, t.TempDir(), "安装 Maven")
	dir2 := r22UnitRepo(t, "java", "src/main/java/**", "", false, r22JavaFiles())
	r22Stub(t, dir2, "mvnw", "echo \"[ERROR] Could not find goal 'report' in plugin org.jacoco:jacoco-maven-plugin\" >&2\nexit 1\n")
	r22UnitFail(t, dir2, t.TempDir(), "jacoco-maven-plugin", "Could not find goal")
}

func TestRelease22_AC_087_2_B1(t *testing.T) {
	dir := r22UnitRepo(t, "java", "services/jvm/**", "services/jvm", false, map[string]string{
		"services/jvm/build.gradle.kts":                             "plugins { kotlin(\"jvm\"); jacoco }\n",
		"services/jvm/app/src/main/kotlin/com/example/Store.kt":     "package com.example\nclass Store {\n    // harness:IF-002\n    fun save(): Int {\n        return 1\n    }\n}\n",
		"services/jvm/app/src/test/kotlin/com/example/StoreTest.kt": "class StoreTest { @Test fun save_IF_002() {} }\n",
		"services/jvm/lib/src/main/kotlin/com/example/Helper.kt":    "package com.example\nfun helper(): Int {\n    return 2\n}\n",
		".harness/reports/java.xml":                                 `<testsuite name="StoreTest"><testcase name="save_IF_002"/></testsuite>`,
	})
	formal := readFile(t, dir, ".harness/reports/java.xml")
	r22Stub(t, dir, "services/jvm/gradlew", "case \"$*\" in *test*jacocoTestReport*) ;; *) exit 2;; esac\nmkdir -p app/build/test-results/test app/build/reports/jacoco/test lib/build/reports/jacoco/test\n"+
		`printf '<testsuite name="StoreTest"><testcase name="save_IF_002"/></testsuite>' > app/build/test-results/test/TEST-StoreTest.xml`+"\n"+
		`printf '<report name="a"><package name="com/example"><sourcefile name="Store.kt"><line nr="5" mi="0" ci="1"/></sourcefile></package></report>' > app/build/reports/jacoco/test/jacocoTestReport.xml`+"\n"+
		`printf '<report name="l"><package name="com/example"><sourcefile name="Helper.kt"><line nr="3" mi="0" ci="1"/></sourcefile></package></report>' > lib/build/reports/jacoco/test/jacocoTestReport.xml`+"\n")
	rep := r22UnitOK(t, dir, r22Bins(t, map[string]string{"gradle": "echo 'PATH gradle must not run' >&2\nexit 99\n"}))
	if !rep.Interfaces["IF-002"].EntryHit || rep.Modules["MOD-02"] != 100 || rep.Lines["MOD-02"].Total != 2 || readFile(t, dir, ".harness/reports/java.xml") != formal {
		t.Fatalf("多模块 Kotlin 覆盖率或报告校验失败：%+v", rep)
	}
}

// ---- FR-087 / AC-087-3: C/C++ 覆盖率采集 ----

func r22CppBins(t *testing.T, collector, hit string, withGo bool) string {
	t.Helper()
	scripts := map[string]string{
		"cmake": `if [ "$1" = "--build" ]; then exit 0; fi; case "$*" in *"-DCMAKE_CXX_FLAGS=--coverage"*) exit 0;; *) exit 2;; esac` + "\n",
		"ctest": `ju="" p=""; for a in "$@"; do [ "$p" = "--output-junit" ] && ju="$a"; p="$a"; done; printf '<testsuite><testcase name="IF_002" status="run"/></testsuite>' > "$ju"` + "\n",
	}
	switch collector {
	case "gcovr":
		scripts["gcovr"] = `r="" x="" p=""; for a in "$@"; do case "$p" in --root) r="$a";; --xml) x="$a";; esac; p="$a"; done; printf '<coverage><sources><source>%s</source></sources><packages><package><classes><class filename="src/store.cpp"><lines><line number="3" hits="%s"/></lines></class></classes></package></packages></coverage>' "$r" "` + hit + `" > "$x"` + "\n"
	case "lcov":
		scripts["lcov"] = `o="" p=""; for a in "$@"; do [ "$p" = "--output-file" ] && o="$a"; p="$a"; done; printf 'SF:src/store.cpp\nDA:3,1\nend_of_record\n' > "$o"` + "\n"
	}
	if withGo {
		scripts["go"] = `exec "` + goBin(t) + `" "$@"` + "\n"
	}
	return r22Bins(t, scripts)
}

func r22CppFiles(p string) map[string]string {
	return map[string]string{p + "CMakeLists.txt": "project(demo CXX)\n", p + "src/store.cpp": "// harness:IF-002\nint save(int x) {\n    return x + 1;\n}\n", p + "tests/store_test.cpp": "TEST(StoreSuite, IF_002) {}\n", ".harness/reports/gtest.xml": `<testsuite name="StoreSuite"><testcase name="IF_002" classname="StoreSuite"/></testsuite>`}
}

func TestRelease22_AC_087_3_N1(t *testing.T) {
	dir := r22UnitRepo(t, "cpp", "src/**", "", false, r22CppFiles(""))
	r22UnitOK(t, dir, r22CppBins(t, "gcovr", "1", false))
}

func TestRelease22_AC_087_3_E1(t *testing.T) {
	dir := r22UnitRepo(t, "cpp", "src/**", "", false, r22CppFiles(""))
	runWithPath(t, dir, r22CppBins(t, "gcovr", "0", false), "check", "unit")
	wantViolation(t, checkJSON(t, dir, "unit.02"), "unit.02", "没有调用 IF-002")
}

func TestRelease22_AC_087_3_E2(t *testing.T) {
	dir1 := r22UnitRepo(t, "cpp", "src/**", "", false, map[string]string{"src/store.cpp": "int save() { return 1; }\n"})
	r22UnitFail(t, dir1, t.TempDir(), "CMakeLists.txt")
	dir2 := r22UnitRepo(t, "cpp", "src/**", "", false, r22CppFiles(""))
	r22UnitFail(t, dir2, r22CppBins(t, "", "", false), "pip install gcovr")
}

func TestRelease22_AC_087_3_B1(t *testing.T) {
	tmpParent := t.TempDir()
	t.Setenv("TMPDIR", tmpParent)
	files := r22CppFiles("native/")
	files["native/build/keep.txt"] = "keep"
	dir := r22UnitRepo(t, "cpp", "native/**", "native", true, files)
	formal := readFile(t, dir, ".harness/reports/gtest.xml")
	rep := r22UnitOK(t, dir, r22CppBins(t, "lcov", "1", true))
	if !rep.Interfaces["IF-002"].EntryHit || rep.Modules["MOD-01"] <= 0 || rep.Modules["MOD-02"] != 100 || readFile(t, dir, "native/build/keep.txt") != "keep" || readFile(t, dir, ".harness/reports/gtest.xml") != formal {
		t.Fatalf("混合 Go+C++ 覆盖率或隔离校验失败：%+v", rep)
	}
	if leftovers, _ := filepath.Glob(filepath.Join(tmpParent, "harness-cpp-cov-*")); len(leftovers) != 0 {
		t.Fatalf("临时构建目录未清理：%v", leftovers)
	}
}

// ---- FR-088 / AC-088-1: TypeScript Bun 与 node --test ----

func r22TSFiles(pkgJSON string) map[string]string {
	return map[string]string{"package.json": pkgJSON, "src/store.ts": tsUnitStore, ".harness/reports/ts.xml": `<testsuites><testsuite name="s"><testcase name="save IF_002"/></testsuite></testsuites>`}
}

func TestRelease22_AC_088_1_N1(t *testing.T) {
	dir := r22UnitRepo(t, "typescript", "src/**", "", false, r22TSFiles(`{"scripts":{"test":"bun test"}}`))
	formal := readFile(t, dir, ".harness/reports/ts.xml")
	r22UnitOK(t, dir, r22Bins(t, map[string]string{
		"bun": `[ "$1" = "test" ] || exit 2; cov="" ju=""; for a in "$@"; do case "$a" in --coverage-dir=*) cov="${a#*=}";; --reporter-outfile=*) ju="${a#*=}";; esac; done; mkdir -p "$cov"; printf '<testsuites><testsuite><testcase name="save IF_002"/></testsuite></testsuites>' > "$ju"; printf 'SF:%s/src/store.ts\nDA:3,1\nend_of_record\n' "$PWD" > "$cov/lcov.info"` + "\n",
	}))
	if readFile(t, dir, ".harness/reports/ts.xml") != formal {
		t.Fatal("bun 采集覆盖了正式测试报告")
	}
}

func TestRelease22_AC_088_1_N2(t *testing.T) {
	dir := r22UnitRepo(t, "typescript", "src/**", "", false, r22TSFiles(`{"scripts":{"test":"node --test"}}`))
	formal := readFile(t, dir, ".harness/reports/ts.xml")
	r22UnitOK(t, dir, r22Bins(t, map[string]string{
		"node": `case "$*" in *"--test"*"--experimental-test-coverage"*) ;; *) exit 2;; esac; lc="" ju="" nx=""; for a in "$@"; do case "$nx:$a" in lcov:*) lc="${a#*=}"; nx="";; junit:*) ju="${a#*=}"; nx="";; *:--test-reporter=lcov) nx=lcov;; *:--test-reporter=junit) nx=junit;; esac; done; mkdir -p "$(dirname "$lc")"; printf '<testsuites><testsuite><testcase name="save IF_002"/></testsuite></testsuites>' > "$ju"; printf 'SF:%s/src/store.ts\nDA:3,1\nend_of_record\n' "$PWD" > "$lc"` + "\n",
	}))
	if readFile(t, dir, ".harness/reports/ts.xml") != formal {
		t.Fatal("node --test 采集覆盖了正式测试报告")
	}
}

func TestRelease22_AC_088_1_E1(t *testing.T) {
	dir1 := r22UnitRepo(t, "typescript", "src/**", "", false, r22TSFiles(`{"scripts":{"test":"bun test"}}`))
	r22UnitFail(t, dir1, t.TempDir(), "安装 Bun")
	dir2 := r22UnitRepo(t, "typescript", "src/**", "", false, r22TSFiles(`{"scripts":{"test":"node --test"}}`))
	r22UnitFail(t, dir2, r22Bins(t, map[string]string{"node": "echo 'node: bad option: --test-reporter' >&2\nexit 9\n"}), "Node.js >= 22", "bad option")
}

func TestRelease22_AC_088_1_B1(t *testing.T) {
	files := r22TSFiles(`{"devDependencies":{"vitest":"^2.0.0"}}`)
	files["bun.lock"] = ""
	dir := r22UnitRepo(t, "typescript", "src/**", "", false, files)
	formal := readFile(t, dir, ".harness/reports/ts.xml")
	writeTSBin(t, dir, "vitest", "PATH=/bin:/usr/bin\ncov=\"\" ju=\"\"\nfor a in \"$@\"; do case \"$a\" in --coverage.reportsDirectory=*) cov=\"${a#*=}\";; --outputFile=*) ju=\"${a#*=}\";; esac; done\nmkdir -p \"$cov\"\nprintf '<testsuites><testsuite><testcase name=\"save IF_002\"/></testsuite></testsuites>' > \"$ju\"\nprintf '{\"%s/src/store.ts\":{\"path\":\"%s/src/store.ts\",\"statementMap\":{\"0\":{\"start\":{\"line\":3}}},\"s\":{\"0\":1}}}' \"$PWD\" \"$PWD\" > \"$cov/coverage-final.json\"\n")
	r22UnitOK(t, dir, r22Bins(t, map[string]string{"bun": "exit 99\n"}))
	if readFile(t, dir, ".harness/reports/ts.xml") != formal {
		t.Fatal("vitest 采集覆盖了正式测试报告")
	}
}
