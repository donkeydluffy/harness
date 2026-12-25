# MOD-04 engine 详细设计

- Status: Approved

## 职责与边界

负责规则注册、执行与汇总，保留每条违规上的诊断。不推断具体规则失败原因，不记录事件，分别由 MOD-05 和 MOD-01 处理。

## 接口

### IF-011 Rule
- Module: MOD-04
- Covers: FR-028, FR-046, FR-113

按 FLOW-50 在 Violation 上携带可选的稳定类别和关联任务编号，供事件记录使用，保持既有检查 JSON 与默认值语义。

```go
// IF-011
type Rule interface {
	ID() string                 // 如 "trace.01"
	Covers() []string           // 对应的验收标准，如 "AC-007-1"
	Fix() string                // 默认修复建议
	Check(s *workspace.Snapshot) []Violation
}
type Violation struct {
	Rule, File string
	Line       int
	Msg, Fix   string
	Cause, Task string `json:"-"` // 仅用于内部诊断，空值表示未知
	Warn       bool // 告警：输出但不影响退出码（AC-030-4、AC-047-1/E1）
}

// Needer 是可选接口：规则声明在产物文档之外需要的输入。未实现表示只读产物文档。
type Input uint8 // InputSources | InputTests | InputGit
type Needer interface{ Needs() Input }
func Needs(r Rule) Input

func Register(r Rule) // 编号重复时 panic（构建期即暴露）
func Lookup(id string) (Rule, bool)
```

### IF-012 Run
- Module: MOD-04
- Covers: FR-030, NFR-004, FR-113

执行、去重与汇总时保留原违规与诊断的对应关系，不将一次检查的多条失败拼接为单一原因。

```go
// IF-012
type Selector struct{ IDs []string; Prefixes []string } // 空选择器表示全部
type Report struct{ Violations, Warnings []Violation; Ran []string; Errors []error } // Warnings：Warn 为 true 的违规，不影响退出码

func Run(s *workspace.Snapshot, sel Selector) Report // 输出按 文件、行号、规则编号 排序
```

### IF-013 Verify
- Module: MOD-04
- Covers: FR-028, FR-046

```go
// IF-013
// Verify 用违规样本和合规样本验证规则：违规样本必须报告，合规样本必须不报告。
type Sample struct{ Name string; Snapshot *workspace.Snapshot; WantViolation bool }
func Verify(r Rule, samples []Sample) error
```

## 内部设计

- 项目自定义规则实现同一个 Rule 接口：Release 2 的声明式规则由 MOD-17 按配置构造；外部命令规则在 Release 3（FR-046）。
- Report 的退出码只看 `Warn` 为 false 的违规。
- 违规缺少修复建议时，Run 用规则的 `Fix()` 补齐；两者都空视为规则缺陷（自身测试失败，AC-N004-1/E1）。
