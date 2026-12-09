package swift

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCoverage_IF_040(t *testing.T) {
	root := t.TempDir()
	bin := t.TempDir()
	covFile := filepath.Join(root, ".build", "debug", "codecov", "Demo.json")
	if err := os.MkdirAll(filepath.Dir(covFile), 0o755); err != nil {
		t.Fatal(err)
	}
	covJSON := `{"data":[{"files":[{"filename":"` + filepath.Join(root, "Sources", "Core", "Store.swift") + `","segments":[[5,1,1,true,true,false],[7,2,0,false,false,false],[8,1,0,true,true,false],[9,2,0,false,false,false]]}]}]}`
	if err := os.WriteFile(covFile, []byte(covJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	fakeSwift := `#!/bin/sh
if [ "$2" = "--show-codecov-path" ]; then
  echo "` + covFile + `"
  exit 0
fi
junit=""
while [ $# -gt 0 ]; do
  if [ "$1" = "--xunit-output" ]; then
    junit="$2"
    shift 2
    continue
  fi
  shift
done
cat > "$junit" <<'EOF'
<testsuites>
  <testsuite name="CoreTests">
    <testcase classname="CoreTests.StoreTests" name="CoreTests.StoreTests.save_IF_002" />
  </testsuite>
</testsuites>
EOF
`
	if err := os.WriteFile(filepath.Join(bin, "swift"), []byte(fakeSwift), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	passed, tests, execLines, stmtLines, err := (Lang{}).Coverage(root, "IF_002([^0-9]|$)")
	if err != nil {
		t.Fatalf("Coverage err: %v", err)
	}
	if !passed || !reflect.DeepEqual(tests, []string{"CoreTests.StoreTests.save_IF_002"}) {
		t.Fatalf("passed=%v tests=%v", passed, tests)
	}
	if !reflect.DeepEqual(execLines["Sources/Core/Store.swift"], []int{5, 6, 7}) ||
		!reflect.DeepEqual(stmtLines["Sources/Core/Store.swift"], []int{5, 6, 7, 8, 9}) {
		t.Fatalf("exec=%v stmt=%v", execLines, stmtLines)
	}

	// 缺少 swift 时返回带安装提示的错误
	t.Setenv("PATH", t.TempDir())
	if _, _, _, _, err := (Lang{}).Coverage(root, ""); err == nil || !strings.Contains(err.Error(), "未安装 swift") {
		t.Fatalf("missing swift should fail with hint, got: %v", err)
	}
}
