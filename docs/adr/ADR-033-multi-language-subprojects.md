# ADR-033 多语言项目与子工程

- Status: Proposed
- Relates: FR-061, FR-014, FR-021, FR-023, FR-043, MOD-09, MOD-11, MOD-13, MOD-16, MOD-17, MOD-23, IF-009, IF-030, IF-031, IF-033, IF-038, IF-061, IF-062

## 背景

"Rust 核心 + 各平台原生 UI"的仓库中，每种语言在自己的子目录（crates/、apps/apple/、apps/windows/），而且只能在特定系统上构建：Swift 要 macOS，WinUI 3 要 Windows。现状是：工具命令都在项目根以 `sh -c` 运行；CI 只有一个 ubuntu 任务；lint 与 unit 各只有一份覆盖全部语言的报告；Windows 上没有 sh。

## 决策

1. **语言设置**：项目配置 `tools.<语言>` 的字段扩展为 format、lint、test、mutation、cwd、runner。workspace 的 `Config.Lang` 合并项目配置与语言配置包（IF-034 新增 Runner 默认值）的设置，init、toolrun、cfg.02 的期望内容都从这里取，不各自合并。cwd 的合法性（存在、不越出项目根）由 cfg.03 检查。
2. **工作目录**：harness 通过进程的工作目录在 cwd 下运行命令，不在命令前拼 `cd`，Windows 上也不需要 shell 语法。语言的 Coverer 收到的 root 为该语言的 cwd，返回相对 cwd 的路径，由 toolrun 加上 cwd 前缀换算为相对项目根的路径；lint 工具输出的路径同样按 cwd 换算。
3. **shell**：新增 MOD-23 shell，唯一的职责是把一条命令字符串变成进程：非 Windows 用 `sh -c`；Windows 上 PATH 中有 sh 用 `sh -c`，否则 `cmd /C`。toolrun、gate（冒烟）、custom（命令规则）都改用它，此后不再出现直接调用 sh 的地方。
4. **分语言报告**：`harness check lint|unit --lang <语言>` 只运行该语言，报告写到 lint-<语言>.json、unit-<语言>.json。语言报告的源码哈希只覆盖该语言的源文件（workspace 的 LangSourceHash）。全量检查经 workspace 的 LintView、UnitView 对每种需要的语言选一份未过期的报告（全量报告优先），合并后交给规则；都没有时报告缺口并提示对应的命令。unit 报告新增模块的行数（命中与总行），合并时按行数加权，不对百分比求平均。
5. **CI**：只声明一种语言时保持现在的单任务。多种语言时，每种语言一个任务，runs-on 为该语言的 runner，在其中安装 harness（按 runner 的系统下载对应平台的发布归档，Windows 为 zip）、运行测试与 `harness check lint --lang`、`harness check unit --lang`，上传 `.harness/reports/`；汇总任务在 ubuntu-latest 上下载各语言的报告，运行 smoke、`harness check` 与 `harness check commits`。GitHub Actions 的任务统一 `defaults.run.shell: bash`（windows runner 自带 Git Bash），步骤脚本不用分平台写两份。GitLab CI 按语言生成任务，用 artifacts 与 needs 传递报告，不使用 runner。

被否决的方案：

- `tools.<语言>.coverage` 覆盖覆盖率命令：按接口运行需要按测试名过滤，覆盖率输出需要固定格式，任意命令无法通用解析；覆盖率仍由语言的 Coverer 决定。
- 继续只有一份 lint、unit 报告，由汇总任务合并 JSON：要么汇总任务在 ubuntu 上重新运行全部工具（Swift、WinUI 无法运行），要么各任务写同名文件互相覆盖。
- 在 Windows 上一律用 `cmd /C` 或 `pwsh`：同一条命令在两个平台写法不同，项目配置要分平台维护；Claude Code 与 GitHub 的 windows runner 都带 Git Bash，优先 sh 让绝大多数情况写法一致。
- 改 IF-030、IF-031 之外再新增按语言的接口：两套入口做同一件事；改为在原接口上加语言参数，空串表示全部语言。

## 后果

- IF-030、IF-031、IF-038 的签名增加语言参数（Breaking）。
- 已有项目的 CI 配置在 cfg.02 下与新的期望内容不一致，需要删除后重新运行 `harness init` 生成；单语言项目的单任务配置只随模板的正常变化而变。
- 多语言 CI 要在多个 runner 上各下载一次 harness，任务数随语言数增加。
