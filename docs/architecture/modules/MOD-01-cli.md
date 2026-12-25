# MOD-01 cli 详细设计

- Status: Approved

## 职责与边界

CLI 解析参数、转换退出码、展示摘要并投递会话事件和钩子。批准资格、运行记录和队列计数由下游提供，入口不自行推算。

FLOW-49 中帮助和升级输出共用 IF-038 的参数边界。按 IF-092 返回的差异提示查阅受管技能，保留用户语言文档。FLOW-50 将 IF-025 的判定及 IF-022 的每条违规分别投递给 IF-044。入口不从中文文案恢复原因，不把请求中的全部路径配给每条违规，不记录原始命令和批准正文。记录失败只告警，保持原退出码和代理协议。

## 命令

| 命令 | 调用 |
|---|---|
| `harness init [--mode product] [--lang go,...] [--ci github|gitlab] [--ci-version <版本>]` | IF-037 取版本 → IF-026（`--mode product` 仅生成产品模式骨架，非法 mode 退出码 2，ADR-049） |
| `harness check [规则或前缀...] [--commits <范围>] [--msg-file <文件>] [--json]`；`check commits <范围>` 与 `--commits` 等价 | IF-022 |
| `harness trace [--quality] [--format md|json]` | 无 `--quality` 调用 IF-022 Trace；带 `--quality` 调用 IF-069 QualityTree（ADR-043） |
| `harness lock` | IF-023 |
| `harness check collect [--json]` | IF-038 整体还原分片，拒绝 `--lang`。帮助须给出 FLOW-44 的目录、流水线标识、干净检出、失败恢复及后续 `harness check` 示例 |
| `harness check integration [--lang <语言>]` | IF-038 调用 IF-097，按 FLOW-40 生成报告与关联记录 |
| `harness check lint` / `check unit` / `check smoke` / `check mutation` / `check perf`；lint、unit 可带 `--lang <语言>` | IF-038：先运行外部工具写报告，再运行同名区域的规则；`--lang` 只运行该语言、写分语言报告（AC-061-3） |
| `harness audit deps` | IF-049：联网审计依赖白名单，结果写入锁文件 |
| `harness stats [--days N] [--modules] [--evolution [--commits N] [--by task|commit] [--xray <MOD-n>]] [--format md|json]` | `--evolution --xray` 调用 IF-078 XRay；`--evolution` 调用 IF-071 Evolution（含 `blocksByRule`）；`--modules` 调用 IF-045 Modules；否则调用 IF-045 Summarize；Markdown 为默认输出（ADR-024、ADR-045、ADR-048） |
| `harness check pre-commit` | IF-022，规则固定为 prd、qual、term、arch.01 ~ arch.04、evt.01 ~ evt.03、trace、adr、debt、task、approve；git 的 pre-commit 钩子调用，规则列表随 harness 版本更新（AC-013-3） |
| `harness snapshot` | IF-039（同时按需生成领域事件快照 docs/architecture/events.txt，ADR-044） |
| `harness preflight [--by-unit] [--cascade] [--json] [<target>]` | 无目标时调用 IF-086 `PreflightAll`（全局拓扑分批与去假阳性试算，ADR-050）；有目标时调用 IF-073（`harness approve --dry-run` 同步路由至此，与 `--view` 互斥返回退出码 2，ADR-046） |
| `harness preview [<target>] [--open] [--no-open] [--cascade]` | 交互终端且非 `CI=true` 默认将 `Open` 置真（`--no-open` 关闭，`--open` 强制开启），调用 IF-068（ADR-042、ADR-046、ADR-050） |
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
| `harness approve [--by-unit] [--no-view] [--view] [--cascade] [--dry-run] [--json] [<产物路径、prd 或单位编号>]` | 无目标时经 IF-086 全局预检后默认经 IF-087 启动本机回环 4 位 PIN 审批页（`--no-view` 或浏览器失败回退 IF-086 终端按序 `y`/`s`/`q`）；有目标时由 IF-024 ApproveTarget 返回实际会话摘要，可选 IF-068 预览；写锁完成后经 IF-044 记 `approve_complete` 事件，本会话使队列清零且配置了 `onApproveComplete` 时经 IF-061 执行完成钩子（ADR-050） |
| harness wait-approve [--timeout <时长>] [--json] | IF-086 `WaitApprove`：严格只读等待全部待批清零并输出可开工任务与下一步建议 skill（默认超时 `30m`，ADR-050） |
| harness upgrade [--dry-run] [--diff] [--json] [--force-managed] [--allow-dirty] [--hooks-only] [--rollback [时间戳]] [--ci-version <版本>] [--yes] | IF-037 取版本 → IF-092（`--dry-run` 严格只读输出分类计划与差异；`--rollback` 从备份快照恢复；冲突或旧二进制版本漂移退出码 1，参数非法退出码 2，ADR-054） |
| `harness version`、`harness --version` | IF-037，输出 `harness <版本>`（AC-049-1） |
| `harness phase ...` | 已删除：输出"阶段已取消，改由批准状态判定（FR-048）"，退出码 1 |
| `harness gate <代理> <事件>` | IF-019 解码 → IF-025 → IF-019 编码 |

退出码：0 通过，1 有违规，2 内部错误（AC-N004-2）；只有告警时为 0。`check` 把全部子命令名传入 IF-022 的 `CheckOptions.Commands`，供文档引用检查（AC-030-2）。用法提示与 `harness help` 列出 version（AC-049-2）。本模块不对外提供接口。

事件日志：`check`（含 pre-commit）、`gate` 与 `approve` 每次执行后，cli 以命令名或门禁事件（含 `approve_complete`）为 Trigger 调用 IF-044 Append；写入失败只在标准错误输出一行警告，不改变输出与退出码（AC-028-2、AC-083-3，ADR-024、ADR-050）。完成钩子：仅当 IF-024 或 IF-086 返回本次提交获得的 HookCmd 时，cli 经 IF-061 执行该命令（默认超时 30s，标准输入传入摘要 JSON），失败或超时仅向标准错误告警并记入事件日志，绝不回滚 `harness.lock`。
