# ADR-031 Rust 语言支持

- Status: Proposed
- Relates: FR-059, FR-014, FR-021, NFR-006, EXT-01, MOD-14, MOD-16, IF-030, IF-040

## 背景

Release 7 经 EXT-01 新增 Rust（FR-059）。stable 版 cargo test 不能输出 JSON 测试报告；Rust 函数名带大写会触发 non_snake_case 警告，而 clippy 以 `-D warnings` 运行；GitHub 的 ubuntu runner 预装 Rust 工具链但没有 nextest 与 cargo-llvm-cov，GitLab 模板的镜像没有 cargo，且 .gitlab-ci.yml 受 cfg.02 校验不能改镜像；覆盖率采集此前只有 Go 实现（第 31、32 轮澄清）。

## 决策

- Rust 语言包实现 Language、Packer、Analyzer、Manifester、Coverer，提交只涉及 Rust 语言包目录、Rust 模板目录与语言注册表（EXT-01）。注释与字符串用 Rust 包自带的扫描器，不扩展 textscan：嵌套块注释、raw string 与生命周期是 Rust 独有的规则。
- 测试报告用 cargo-nextest 的 JUnit 输出，复用现有的 JUnit 解析；nextest 配置把报告写到 .harness/reports 下，本地与 CI 运行同一条命令。
- 测试名沿用大写的用例编号（AC_001_1_N1），引用用例的测试函数加 `#[allow(non_snake_case)]`，约定写进 Rust 约定文档。
- CI 的 Rust 工具由 Pack 的测试命令准备，不改 scaffold 的 CI 生成代码：没有 cargo 时用 rustup 安装 stable 最小工具链（含 clippy、rustfmt、llvm-tools-preview）并在同一 shell 中 source cargo 的环境文件，已有 rustup 时补装 llvm-tools-preview；再安装 cargo-nextest 与 cargo-llvm-cov 的预编译包。测试步骤排在 lint、unit 之前：GitLab 一个任务的各行脚本在同一 shell 中运行，后续步骤可用新装的工具链；GitHub 的 runner 已有 cargo，各步骤共用 cargo 的 bin 目录。
- 覆盖率用 cargo-llvm-cov 配合 nextest，读 llvm-cov 的 JSON 导出。
- cargo fmt 只输出绝对路径，IF-030 Lint 把项目根下的绝对路径转为仓库相对路径。这是对所有语言通用的修正，不属于 Rust 扩展，单独提交。
- 变异测试直接调用 cargo-mutants 可执行文件（`cargo-mutants mutants`），工具是否安装按命令的第一个词判断，用 cargo 子命令的写法会把未安装误判为已安装。
- Rust 不实现 Inspector：测试有效性检查（test.04、test.05）暂不覆盖 Rust 的断言。

## 后果

- 测试命令按 x86_64 Linux 下载预编译包，只用于 CI；本地按约定文档自行安装工具。GitLab 每次运行都要安装工具链，耗时增加。
- nextest 的 store 目录默认为工作区根下的 target/nextest，与 cargo 的 target 目录设置无关；项目在 nextest 配置中改了 `[store] dir` 时，报告的相对路径要相应改写。
- use 解析只认 crate::、self::、super::、mod 与 Cargo.toml 中的 path 依赖；宏生成的模块、`#[path]` 属性、`pub use` 的重新导出按第三方处理，不报告依赖违规。
- 被否决：用例编号识别改为不区分大小写。要修改规则模块（EXT-01 的封闭模块），影响所有语言。被否决：CI 模板为 Rust 增加单独的工具链安装步骤或按语言选择镜像。要修改 scaffold 的 CI 生成代码，超出扩展点范围；测试命令自行准备工具即可覆盖 GitHub 与 GitLab。被否决：用 `cargo test -- -Z unstable-options --format json`。只能在 nightly 上使用。
