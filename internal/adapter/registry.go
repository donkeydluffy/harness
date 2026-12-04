package adapter

import (
	"github.com/donkeydluffy/harness/internal/adapter/claudecode"
	"github.com/donkeydluffy/harness/internal/adapter/codex"
	"github.com/donkeydluffy/harness/internal/adapter/cursor"
)

// 内置适配器，每个代理一行。
func init() {
	Register(claudecode.Adapter{})
	Register(codex.Adapter{})
	Register(cursor.Adapter{})
}
