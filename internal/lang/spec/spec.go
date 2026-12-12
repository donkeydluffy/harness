// Package spec 定义语言包的类型。语言实现只依赖本包，internal/lang 通过类型别名对外提供（IF-003）。
package spec

// TestKind 是测试文件的分类。
type TestKind int

const (
	NotTest TestKind = iota
	Unit
	Integration
)

// Comment 是源码中的一条注释。
type Comment struct {
	Text string
	Line int
}

// Language 描述一种编程语言（IF-003）。
//
// harness:IF-003
type Language interface {
	Name() string
	Extensions() []string
	// Comments 返回源码中的注释及行号，字符串字面量中的内容不计入。
	Comments(src []byte) []Comment
	// TestKind 判定测试文件是单元测试还是集成测试；非测试文件返回 NotTest。
	TestKind(path string, src []byte) TestKind
	// TestNames 返回测试文件中声明的测试名，用于"静态声明但报告中缺失"的检查。
	TestNames(src []byte) []string
}

// Tool 是语言配置包中的一个外部工具（IF-034）。
type Tool struct {
	Cmd     string // 在项目根以 sh -c 运行
	Output  string // files：每行一个文件名；lines：文件:行[:列]: 消息
	Install string // 安装命令提示
}

// Pack 是语言配置包：源码路径、CI 测试命令、格式化检查与静态检查（IF-034）。
type Pack struct {
	SourcePaths  []string
	Test         string // CI 中生成测试报告的命令；为空表示没有通用命令
	Format, Lint Tool
	Mutation     Tool   // 变异测试；Cmd 中的 {files} 替换为改动的源文件，Cmd 为空表示没有可用工具（AC-023-2）
	Runner       string // CI 运行该语言任务的机器（如 macos-latest、windows-latest）；为空时缺省 ubuntu-latest（ADR-033）
}

// Packer 是语言的可选接口；声明了语言配置包的语言才能在 init 与 lint 中使用。
type Packer interface{ Pack() Pack }

// Patterner 是语言的可选接口：按文件名模式（path.Match）归属文件，先于扩展名匹配（如 OpenAPI 契约，FR-018）。
type Patterner interface{ Patterns() []string }

// Import 是源码中的一条 import（IF-035）。
type Import struct {
	Path string
	Line int
}

// Decl 是锚点紧随的声明（IF-035）。
type Decl struct {
	ID        string // 锚点上的接口编号
	File      string
	Line      int    // 锚点行
	EntryLine int    // 函数或方法体的第一行；类型声明为 0
	Signature string // 去掉注释与函数体、空白规范化后的声明
}

// Analyzer 是语言的可选接口，Release 2 只有 Go 实现（ADR-012）。
//
// harness:IF-035
type Analyzer interface {
	Imports(src []byte) []Import
	// ModuleDecl 返回模块声明文件（如 go.mod）中的模块路径及其行号；不是该文件时 ok 为 false。
	ModuleDecl(path string, src []byte) (mod string, line int, ok bool)
	// Anchors 返回 `// harness:IF-n` 锚点紧随的声明；锚点后不是声明时 Signature 为空。
	Anchors(path string, src []byte) []Decl
	// Resolve 把文件 from 中的 import 路径解析为仓库相对路径（目录或文件）；标准库与第三方包 ok 为 false。
	// 相对 import（如 ./a、../b）按 from 所在目录解析。
	Resolve(root, from, importPath string) (target string, ok bool)
}

// Coverer 是语言的可选接口：运行单元测试并采集行覆盖率（ADR-013、ADR-014）。Release 3 只有 Go 实现。
//
// harness:IF-040
type Coverer interface {
	// Coverage 运行名称匹配 pattern 的单元测试，返回结果、已执行的行与全部含语句的行（文件 -> 行号）；
	// pattern 为空时运行全部测试（含集成测试），并合并测试经 HARNESS_COVERDIR 收集的子进程覆盖率。
	Coverage(root, pattern string) (passed bool, tests []string, executed, statements map[string][]int, err error)
}

// Assertion 是测试函数中的一个断言（IF-041）。
type Assertion struct {
	Line    int
	Trivial bool // 恒真：参数全是字面量，或比较两侧是同一表达式
}

// TestFunc 是测试文件中的一个测试函数（IF-041）。
type TestFunc struct {
	Name       string
	Line       int
	Assertions []Assertion
	Skipped    bool     // 带跳过标记
	Mocks      []string // 被 mock 的目标，写法与 import 路径相同，可用 Resolve 解析
	Helper     bool     // 测试辅助函数（参数含测试上下文，名称不是测试函数）
	Calls      []string // 把测试上下文传入的同包函数名，供规则跨文件追踪辅助函数
}

// Inspector 是语言的可选接口：从测试文件提取测试函数、断言、跳过标记与 mock（ADR-020）。
//
// harness:IF-041
type Inspector interface {
	Tests(path string, src []byte) []TestFunc
}

// Export 是源文件中对外公开的导出声明（IF-064）。
type Export struct {
	Name   string // 导出符号名
	Kind   string // 声明类别：fn / type / const / var 等
	Line   int    // 声明所在行号
	Anchor string // 紧邻上方注释中的 harness:IF-n 编号，无则为空
}

// Exporter 是语言的可选接口：提取源文件对外公开的导出声明及其接口锚点（ADR-040）。
//
// harness:IF-064
type Exporter interface {
	Exports(path string, src []byte) []Export
}

// Artifacts 是语言的可选接口：声明该语言生态的构建/依赖缓存目录与依赖锁文件名（IF-065，ADR-041）。
type Artifacts interface {
	BuildDirs() []string
	Lockfiles() []string
}

// ReportMatcher 是语言的可选接口：封装各语言测试框架的报告名归一化与集成测试/套件匹配规则（IF-066，ADR-041）。
type ReportMatcher interface {
	NormalizeReportName(name string) []string
	MatchReportSuite(suite, file string) bool
}
