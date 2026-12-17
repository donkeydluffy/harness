# MOD-01 cli 详细设计

- Status: Approved

## 命令

| 命令 | 调用 |
|---|---|
| `harness init [--mode product] [--lang go,...] [--ci github|gitlab] [--ci-version <版本>]` | IF-037 取版本 → IF-026（`--mode product` 仅生成产品模式骨架，非法 mode 退出码 2，ADR-049） |
| `harness check [规则或前缀...] [--commits <范围>] [--msg-file <文件>] [--json]`；`check commits <范围>` 与 `--commits` 等价 | IF-022 |
| `harness trace [--quality] [--format md|json]` | 无 `--quality` 调用 IF-022 Trace；带 `--quality` 调用 IF-069 QualityTree（ADR-043） |
| `harness lock` | IF-023 |
| `harness check lint` / `check unit` / `check smoke` / `check mutation` / `check perf`；lint、unit 可带 `--lang <语言>` | IF-038：先运行外部工具写报告，再运行同名区域的规则；`--lang` 只运行该语言、写分语言报告（AC-061-3） |
| `harness audit deps` | IF-049：联网审计依赖白名单，结果写入锁文件 |
| `harness stats [--days N] [--modules] [--evolution [--commits N] [--by task|commit] [--xray <MOD-n>]] [--format md|json]` | `--evolution --xray` 调用 IF-078 XRay；`--evolution` 调用 IF-071 Evolution（含 `blocksByRule`）；`--modules` 调用 IF-045 Modules；否则调用 IF-045 Summarize；Markdown 为默认输出（ADR-024、ADR-045、ADR-048） |
| `harness check pre-commit` | IF-022，规则固定为 prd、qual、term、arch.01 ~ arch.04、evt.01 ~ evt.03、trace、adr、debt、task、approve；git 的 pre-commit 钩子调用，规则列表随 harness 版本更新（AC-013-3） |
| `harness snapshot` | IF-039（同时按需生成领域事件快照 docs/architecture/events.txt，ADR-044） |
| `harness preflight [--cascade] [--json] <target>` | IF-073（`harness approve --dry-run` 同步路由至此，与 `--view` 互斥返回退出码 2，ADR-046） |
| `harness preview [<target>] [--open] [--cascade]` | IF-068（ADR-042、ADR-046） |
| `harness archive --release <R> [--only-done] [--dry-run]` | IF-075（ADR-047） |
| `harness shard prd [--by release|group] [--dry-run] [--force]` | IF-076（ADR-047） |
| `harness index [--format md|json]` / `harness context <ID> [--format md|json]` | IF-077（ADR-047） |
| harness doctor [--json] | IF-079（只读环境诊断，存在 fail 项退出码 1，否则 0，ADR-048） |
| harness prune [--format md|json] | IF-080（只读 7 类无用代码候选审计，退出码 0，非法格式退出码 2，ADR-048） |
| harness migrate scan [--format md|json] | IF-082（只读老工程存量盘点，退出码 0，非法格式退出码 2，ADR-049） |
| harness baseline freeze / baseline shrink | IF-082（白名单存量违规冻结与单向收缩，ADR-049） |
| harness export spec --out <目录> / export --contracts [--out <文件>] | IF-083 / IF-084（产品离线规格包导出与多仓契约包导出，ADR-049） |
| harness sync spec <目录> [--dry-run] / sync contracts | IF-083 / IF-084（上游规格包同步与上游契约离线锁入，ADR-049） |
| harness workspace trace [--format md|json] / workspace check [--json] | IF-084（基于 harness.work.json 的跨仓覆盖矩阵与跨仓契约兼容审计，ADR-049） |
| `harness approve [--view] [--cascade] <产物路径、prd 或单位编号>` | 带 `--view` 时先调用 IF-068 打开评审页，再调用 IF-024 由人在终端确认 |
| `harness version`、`harness --version` | IF-037，输出 `harness <版本>`（AC-049-1） |
| `harness phase ...` | 已删除：输出"阶段已取消，改由批准状态判定（FR-048）"，退出码 1 |
| `harness gate <代理> <事件>` | IF-019 解码 → IF-025 → IF-019 编码 |

退出码：0 通过，1 有违规，2 内部错误（AC-N004-2）；只有告警时为 0。`check` 把全部子命令名传入 IF-022 的 `CheckOptions.Commands`，供文档引用检查（AC-030-2）。用法提示与 `harness help` 列出 version（AC-049-2）。本模块不对外提供接口。

事件日志：`check`（含 pre-commit）与 `gate` 每次执行后，cli 以命令名或门禁事件为 Trigger、以结果中不是告警的违规为 Rules 与 Files、以执行耗时为 Millis 调用 IF-044 Append；写入失败只在标准错误输出一行警告，不改变输出与退出码（AC-028-2，ADR-024）。
