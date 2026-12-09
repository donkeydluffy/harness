package csharp

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCoverage_IF_040(t *testing.T) {
	if got := filterToken("IF_002([^0-9]|$)"); got != "IF_002" {
		t.Fatalf("filterToken = %q, want IF_002", got)
	}

	root := t.TempDir()
	bin := t.TempDir()
	fakeDotnet := `#!/bin/sh
resdir=""
junit=""
while [ $# -gt 0 ]; do
  case "$1" in
    --results-directory) resdir="$2"; shift 2 ;;
    --logger)
      junit="${2#junit;LogFilePath=}"
      shift 2 ;;
    *) shift ;;
  esac
done
mkdir -p "$resdir/guid-1"
cat > "$resdir/guid-1/coverage.cobertura.xml" <<EOF
<?xml version="1.0" encoding="utf-8"?>
<coverage>
  <sources>
    <source>` + root + `</source>
  </sources>
  <packages>
    <package name="Core">
      <classes>
        <class name="Core.Store" filename="src/Core/Store.cs">
          <lines>
            <line number="6" hits="1" />
            <line number="7" hits="1" />
            <line number="10" hits="0" />
          </lines>
        </class>
      </classes>
    </package>
  </packages>
</coverage>
EOF
cat > "$junit" <<'EOF'
<testsuites>
  <testsuite name="Core.Tests">
    <testcase classname="Core.Tests.StoreTests" name="Core.Tests.StoreTests.Save_IF_002" />
    <testcase classname="Core.Tests.StoreTests" name="Core.Tests.StoreTests.Save_IF_0021" />
  </testsuite>
</testsuites>
EOF
`
	if err := os.WriteFile(filepath.Join(bin, "dotnet"), []byte(fakeDotnet), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	passed, tests, execLines, stmtLines, err := (Lang{}).Coverage(root, "IF_002([^0-9]|$)")
	if err != nil {
		t.Fatalf("Coverage err: %v", err)
	}
	// IF_0021 应被正则过滤掉，只留 IF_002
	if !passed || !reflect.DeepEqual(tests, []string{"Core.Tests.StoreTests.Save_IF_002"}) {
		t.Fatalf("passed=%v tests=%v", passed, tests)
	}
	if !reflect.DeepEqual(execLines["src/Core/Store.cs"], []int{6, 7}) ||
		!reflect.DeepEqual(stmtLines["src/Core/Store.cs"], []int{6, 7, 10}) {
		t.Fatalf("exec=%v stmt=%v", execLines, stmtLines)
	}

	// 未安装 dotnet 返回带安装提示的错误
	t.Setenv("PATH", t.TempDir())
	if _, _, _, _, err := (Lang{}).Coverage(root, ""); err == nil || !strings.Contains(err.Error(), "未安装 dotnet") {
		t.Fatalf("missing dotnet should fail with hint: %v", err)
	}
}
