# Rust 约定

harness 按以下约定识别测试、依赖与注释。

## 测试

- 集成测试：crate 的 `tests` 目录下的 `.rs` 文件。
- 单元测试文件：`src` 下名为 `tests.rs`、以 `_test.rs` 或 `_tests.rs` 结尾，或开头写 `#![cfg(test)]` 的文件。
- 源文件中内联的 `#[cfg(test)] mod tests { … }` 不改变文件的分类：文件仍按源文件参与依赖、锚点与变异测试检查，其中的测试照常从测试报告追溯。
- 测试名：带 `#[test]`，或 `#[tokio::test]` 这类以 `::test` 结尾的属性的函数名。
- 测试名引用验收用例：把用例编号中的 `-` 与 `/` 换成 `_`，例如 `fn init_AC_001_1_N1()` 引用 `AC-001-1/N1`。这类函数名不是 snake_case，加 `#[allow(non_snake_case)]`：

  ```rust
  #[test]
  #[allow(non_snake_case)]
  fn init_AC_001_1_N1() {
      assert_eq!(init(), 0);
  }
  ```
- 测试有效性检查（`test.04`、`test.05`、`test.06`）：同时扫描独立测试文件与 `src/**/*.rs` 内联 `#[cfg(test)]` 块中的测试函数；识别 `assert!`、`assert_eq!`、`assert_ne!`、`debug_assert*!`、`assert_matches!` 与 `#[should_panic]` 为断言，`#[ignore]` 为跳过标记，含 `mock`（不区分大小写）的仓库内 `use` 路径为 mock 目标。

## 测试报告

使用 cargo-nextest：`cargo nextest run --profile ci`。`.config/nextest.toml` 的 ci 配置把 JUnit 报告写到 .harness/reports/rust.xml，报告中 `mod::path::函数名` 形式的测试名按函数名中的编号追溯。本机用 `cargo install --locked cargo-nextest` 安装。

覆盖率用 cargo-llvm-cov（`cargo install --locked cargo-llvm-cov`），变异测试用 cargo-mutants（`cargo install --locked cargo-mutants`）。

## 依赖

- `use crate::…`、`self::…`、`super::…` 与 `mod x;` 解析为同一 crate 内的文件；Cargo.toml 中以 `path` 引入的 workspace 内其他 crate 解析为该 crate 的 `src` 目录。
- 标准库与 crates.io 上的 crate 不解析为仓库路径。
- 不解析 `#[path = "…"]` 属性、宏生成的模块与 `pub use` 的重新导出；依赖方向按 `use` 所写的路径判定。

## CI

CI 的测试步骤自行准备工具：环境中没有 cargo 时（如 GitLab CI 的镜像）用 rustup 安装 stable 最小工具链（含 clippy、rustfmt、llvm-tools-preview），已有 rustup 时（如 GitHub Actions）补装 llvm-tools-preview；再下载 cargo-nextest 与 cargo-llvm-cov 的 x86_64 Linux 预编译包，之后的 lint、unit 步骤使用这些工具。GitLab CI 每次运行都要安装工具链，耗时会增加几十秒。本机需自行安装上述工具；Homebrew 安装的 Rust 没有 llvm-tools-preview，可安装 Homebrew 的 llvm，并把 `LLVM_COV`、`LLVM_PROFDATA` 环境变量指向与 rustc 的 LLVM 主版本一致的 llvm-cov、llvm-profdata。

## 注释

TODO、FIXME、HACK、XXX 注释必须在同一行引用 Open 的 DEBT-n 或未完成的 T-n，例如 `// TODO(DEBT-n): 重试`。

## 验收证据

在项目根运行 `harness check integration`，单独重跑本语言用 `harness check integration --lang rust`。命令与目录取自 `tools.rust.test` 和 `tools.rust.cwd`，没有默认命令时请先配置测试命令及 `testReports`。保留原始报告和 `.harness/reports/integration-rust.json`，缺少记录或输入变化时重新运行。
