package adapter

import (
	"github.com/donkeydluffy/harness/internal/adapter/agy"
	"github.com/donkeydluffy/harness/internal/adapter/claudecode"
	"github.com/donkeydluffy/harness/internal/adapter/codex"
)

// 内置适配器，每个代理一行。
func init() {
	Register(agy.Adapter{})
	Register(claudecode.Adapter{})
	Register(codex.Adapter{})
}
