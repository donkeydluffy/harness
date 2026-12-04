package cli

import (
	"fmt"
	"io"

	"github.com/donkeydluffy/harness/internal/app"
)

// uiCmd 运行 harness ui build：由 design/tokens.json 生成全部 token 输出格式的文件（IF-057，AC-015-1）。
// token 文件不存在或有错误时退出码为 1，不写文件。
func uiCmd(root string, args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || args[0] != "build" {
		fmt.Fprintln(stderr, "harness ui: 用法：harness ui build")
		return ExitInternal
	}
	return uiBuild(root, false, stdout, stderr)
}

func uiBuild(root string, skeleton bool, stdout, stderr io.Writer) int {
	written, err := app.UIBuild(root, skeleton)
	for _, p := range written {
		fmt.Fprintln(stdout, "写入", p)
	}
	if err != nil {
		fmt.Fprintln(stderr, "harness ui build:", err)
		return ExitViolated
	}
	return ExitOK
}
