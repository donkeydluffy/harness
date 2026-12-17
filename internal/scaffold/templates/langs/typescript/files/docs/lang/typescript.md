# TypeScript/JavaScript 约定

harness 按以下约定识别测试与注释。

## 测试

- 测试文件：`*.test.ts`、`*.spec.js` 等
- 集成测试：文件名含 `integration`（如 `<名称>.integration.test.ts`），或位于 `integration`、`e2e` 目录
- 测试名引用验收用例：把用例编号中的 `-` 与 `/` 换成 `_`，例如 `test('Init AC_001_1_N1', …)` 引用 `AC-001-1/N1`。

## 测试报告与覆盖率

- 正式测试报告：用 JUnit 报告器（如 jest-junit、vitest `--reporter=junit`）输出到 `.harness/reports/*.xml`。
- 单元测试覆盖率采集（`harness check unit`）：在语言工作目录（`tools.typescript.cwd`，默认项目根）自动探测 package.json 与 node_modules 目录下的可执行文件（优先 Vitest，其次 Jest），在临时目录生成 Istanbul JSON / LCOV 与 JUnit 报告，不覆盖 `.harness/reports/` 正式报告。
- 前置插件：Vitest 需安装 `@vitest/coverage-v8`（或 `@vitest/coverage-istanbul`），Jest 需安装 `jest-junit`。

## 注释

TODO、FIXME、HACK、XXX 注释必须在同一行引用 Open 的 DEBT-n 或未完成的 T-n，例如 `// TODO(DEBT-n): 重试`。
