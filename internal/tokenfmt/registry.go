package tokenfmt

import (
	"github.com/donkeydluffy/harness/internal/tokenfmt/compose"
	"github.com/donkeydluffy/harness/internal/tokenfmt/css"
	"github.com/donkeydluffy/harness/internal/tokenfmt/swift"
	"github.com/donkeydluffy/harness/internal/tokenfmt/tailwind"
	"github.com/donkeydluffy/harness/internal/tokenfmt/xaml"
)

// 内置输出格式，每种格式一行。
func init() {
	Register(compose.Format{})
	Register(css.Format{})
	Register(swift.Format{})
	Register(tailwind.Format{})
	Register(xaml.Format{})
}
