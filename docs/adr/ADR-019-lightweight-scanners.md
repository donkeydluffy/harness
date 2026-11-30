# ADR-019 非 Go 语言用手写的轻量扫描器做静态分析

- Status: Accepted
- Relates: FR-008, FR-009, FR-018, FR-022, NFR-006, MOD-14, EXT-01

## 背景

依赖约束、接口快照、测试有效性要从 TypeScript/JavaScript、Python、Java/Kotlin、C/C++ 源码和 protobuf、OpenAPI 契约中提取 import、声明、测试函数与断言。Go 有标准库 `go/parser`，其他语言没有。harness 以单个二进制发布，goreleaser 用纯 Go 交叉编译到多个平台。

## 决策

- 每种语言在 `internal/lang/<语言>/` 中用 Go 手写扫描器：先用 textscan 剥离注释与字符串，再按语言规则识别 import、锚点后的声明、测试函数与断言。识别规则见 MOD-14。
- 被否决：tree-sitter。语法树准确，但需要 cgo，现有的交叉编译发布流程无法保留。
- 被否决：调用各语言工具链（tsc、python、javac）。要求用户机器与 CI 装好每种工具链，harness 不再是单个二进制，结果也随工具链版本变化。
- OpenAPI 不引入 YAML 库：按缩进截取 operation 块作为签名文本。被否决：引入 YAML 解析库，签名要按解析结果重新序列化，键顺序与写法的保留规则更复杂，还多一个第三方依赖。
- Analyzer 拆出 Coverer（IF-040）：覆盖率采集要运行测试工具，与静态提取不同；Release 3 只有 Go 实现 Coverer。

## 后果

- 条件 import、宏展开、动态路径、TypeScript `paths` 别名认不出来，按第三方处理，不报告依赖违规；漏报在语言说明中写明。
- 每种语言的扫描规则有边界用例测试，新增语言按 EXT-01 只改语言包目录与注册表。
- IF-035 的 Resolve 增加 from 参数（相对 import 需要所在文件），Go 实现随之修改；unit.* 规则改为判定 Coverer。
