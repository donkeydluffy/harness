package tokenfmt

import (
	"github.com/donkeydluffy/harness/internal/tokenfmt/compose"
	"github.com/donkeydluffy/harness/internal/tokenfmt/css"
	"github.com/donkeydluffy/harness/internal/tokenfmt/swift"
	"github.com/donkeydluffy/harness/internal/tokenfmt/tailwind"
	"github.com/donkeydluffy/harness/internal/tokenfmt/xaml"
)

func init() {
	for _, impl := range []TokenFormat{compose.Format{}, css.Format{}, swift.Format{}, tailwind.Format{}, xaml.Format{}} {
		Register(impl)
	}
}
