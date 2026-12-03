# ADR-025 依赖白名单是 Markdown 产物，联网审计结果写入锁文件

- Status: Proposed
- Relates: FR-026, MOD-01, MOD-03, MOD-05, MOD-06, MOD-14, MOD-16, MOD-20, IF-046, IF-047, IF-051, NFR-001, NFR-006

## 背景

FR-026 要求新增的第三方依赖登记在白名单、引用 ADR、license 合规，并校验包确实存在且发布已满冷却期，防范依赖混淆与刚发布的恶意包。全量检查须确定、可离线运行（NFR-001），而包仓库查询需要联网。

## 决策

- 白名单是 `docs/dependencies.md` 的表格（包、生态、License、ADR），作为产物解析，正文是一个批准单位，与需求、设计一样经人评审批准。允许的 license 列表放在 harness.json 的 `licenses`。`harness lock` 不运行 pkg 规则：锁定需求与设计不必等依赖审计，未审计的包照样被 `harness check` 拦下。
- 清单解析与包仓库查询是语言的可选接口 Manifester（IF-046），新增依赖生态按新增语言的扩展点（EXT-01，NFR-006）完成，不另设扩展点。只检查直接依赖。
- `harness audit deps` 联网查询，结果写入锁文件的 `deps`；`harness check` 的 pkg.03 只读锁文件。锁文件受门禁保护，代理执行审计时其写入被命令后比对恢复，审计因此由人执行，代理无法伪造审计通过。
- 网络访问只在新模块 MOD-20 audit（IF-051 Fetch）中实现，只由 cli 导入；语言、toolrun、app 只接收 Fetch 函数参数，不引入网络包。NFR-001 的 AC-N001-1/E1 要求除审计包外不引入网络包，单一二进制中 cli 必然间接依赖它，测试据此改为检查直接导入：只有 audit 直接引入网络包，只有 cli 导入 audit。
- vcpkg、conan 拿不到可靠的发布时间，只校验包存在，冷却期记为不适用。
- 被否决：白名单放 harness.json，改动要登记 CHG 或 ADR（cfg.01），但它不是批准单位，人不会逐条评审。被否决：`harness check` 直接联网，结果依赖网络与包仓库状态，违背确定性，CI 离线时也无法通过。被否决：Lookup 直接接收 *http.Client，语言包因此引入 net/http，全部模块都间接依赖网络，无法静态验证 NFR-001。被否决：审计时调用 curl，不引入网络包，但要求机器装有 curl，Windows 上不可靠，错误也只能从输出中解析。被否决：传递依赖也纳入白名单，数量大、每次升级都变，登记成本远超收益。

## 后果

- 代理新增依赖后需要人运行 `harness audit deps`，这是一个刻意的人工环节。
- 白名单是新的产物，doc 类规则（引用、路径）同样适用。
