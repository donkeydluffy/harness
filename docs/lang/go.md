# Go 约定

harness 按以下约定识别测试与注释。

## 测试

- 测试文件：`*_test.go`
- 集成测试：文件名以 `_integration_test.go` 结尾，或带 `//go:build integration` 约束
- 测试名引用验收用例：把用例编号中的 `-` 与 `/` 换成 `_`，例如 `TestInit_AC_001_1_N1` 引用 `AC-001-1/N1`。

## 测试报告

在项目根运行 `harness check integration`，单独重跑本语言用 `harness check integration --lang go`。命令与目录取自 `tools.go.test` 和 `tools.go.cwd`，没有默认命令时请先配置测试命令及 `testReports`。保留原始报告和 `.harness/reports/integration-go.json`，缺少记录或输入变化时重新运行。

## 注释

TODO、FIXME、HACK、XXX 注释必须在同一行引用 Open 的 DEBT-n 或未完成的 T-n，例如 `// TODO(DEBT-n): 重试`。
