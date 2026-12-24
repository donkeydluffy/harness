# Python 约定

harness 按以下约定识别测试与注释。

## 测试

- 测试文件：`test_*.py`、`*_test.py`
- 集成测试：位于 `integration` 目录（如 `tests/integration/`）或文件名含 `integration`
- 测试名引用验收用例：把用例编号中的 `-` 与 `/` 换成 `_`，例如 `def test_init_AC_001_1_N1()` 引用 `AC-001-1/N1`。

## 测试报告与覆盖率

- 正式测试报告：`pytest --junitxml=.harness/reports/pytest.xml`。
- 单元测试覆盖率采集（`harness check unit`）：在语言工作目录（`tools.python.cwd`，默认项目根）按优先级自动探测 pytest：本地虚拟环境（.venv、venv）→ 锁文件管理器（uv、poetry）→ 系统 PATH（`pytest` 或 `python -m pytest`）；在隔离的临时目录输出 Cobertura XML、JUnit XML 与覆盖率数据（`COVERAGE_FILE`），不修改 `.harness/reports/` 或工作区文件。
- 前置插件：需安装 `pytest` 与 `pytest-cov`（如 `pip install pytest pytest-cov`）。

## 注释

TODO、FIXME、HACK、XXX 注释必须在同一行引用 Open 的 DEBT-n 或未完成的 T-n，例如 `# TODO(DEBT-n): 重试`。

## 验收证据

在项目根运行 `harness check integration`，单独重跑本语言用 `harness check integration --lang python`。命令与目录取自 `tools.python.test` 和 `tools.python.cwd`，没有默认命令时请先配置测试命令及 `testReports`。保留原始报告和 `.harness/reports/integration-python.json`，缺少记录或输入变化时重新运行。

旧记录、裸报告和缺少运行编号的结果不能用于验收。先安装项目测试工具，确认工作目录，在 `integrationInputs` 的 `python` 键下声明脚本额外读取的项目相对路径或匹配模式，再重跑上述命令。移除语言后运行全量集成测试，检查隔离文件的找回位置。

生成或升级 CI 前，用 `harness upgrade --dry-run --ci-version <已验证版本>` 检查目标能力。0.25.2 缺少集成入口，尚无兼容版本时请等待发布。

### 多语言 CI 汇总

本地检查无须分片变量。单语言 CI 在同一作业完成检查，产品模式不运行测试或汇总。

1. 所有作业共用流水线标识 `HARNESS_SHARD_ID`。可选的 `HARNESS_SHARD_ROOT` 仅限定暂存分片的检出根目录。
2. 各语言依次运行 `harness check integration --lang <语言>`、`harness check lint --lang <语言>`、`harness check unit --lang <语言>`。上传整个 `.harness/session/shards/harness-reports-<语言>/`，保留报告、运行记录及 `integration.manifest`、`lint.manifest`、`unit.manifest`。
3. 全部作业成功后，在同一提交的干净检出按原目录还原分片。执行 `harness check collect` 或 `harness check collect --json`，整体汇总不支持 `--lang`，不重跑测试。成功后依次运行 `harness check smoke` 和 `harness check`。
4. 缺片、标识不符或目标冲突时保留已有文件，核对流水线标识，重跑分片并在新检出重试。
