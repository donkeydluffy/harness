package tokenfmt

import "github.com/donkeydluffy/harness/internal/tokenfmt/css"

// 内置输出格式，每种格式一行。
func init() {
	Register(css.Format{})
}
