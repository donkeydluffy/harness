// Package app 是用例编排层：check、trace、lock、approve、门禁、init（MOD-02）。
package app

import (
	"sync"

	"github.com/donkeydluffy/harness/internal/rules/builtin"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/scaffold"
)

var registerOnce sync.Once

// registerRules 把内置规则注册到引擎，进程内只执行一次。
// RegisterRules 把内置规则注册到 engine（只注册一次），供不经 Check 运行规则的调用方使用，如 cli 在统计前注册（ADR-024）。
func RegisterRules() { registerRules() }

func registerRules() {
	registerOnce.Do(func() {
		for _, r := range builtin.Rules() {
			engine.Register(r)
		}
		engine.Register(scaffold.Rule())
	})
}
