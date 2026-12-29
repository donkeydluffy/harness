# 产物格式规范

- Status: Approved
- Updated: 2026-12-26
- Relates: ADR-002, MOD-03

所有产物都是 Markdown，由 MOD-03 的同一个解析器读取。机器只读取本文件定义的结构，其余文字自由书写。

## 1. 实体

实体是带编号的标题，加上紧随其后的字段列表：

```markdown
### MOD-04 engine
- Status: Active
- Depends: MOD-09
- Covers: FR-028, FR-045

自由文字……
```

- 标题级别不限（`##` 到 `####`），标题文字以编号开头，编号后是名称。
- 字段：标题之后、第一个空行之前，形如 `- Key: value` 的行。键为英文，区分大小写。
- 列表值用英文逗号分隔；空值表示空列表。
- 实体范围：从标题到下一个同级或更高级标题。

## 2. 编号

| 前缀 | 含义 | 正则 | 所在文件 |
|---|---|---|---|
| FR / NFR | 需求 | `FR-\d{3,}` / `NFR-\d{3,}` | `docs/PRD.md`、`docs/prd/*.md` |
| AC | 验收标准 | `AC-N?\d{3,}-\d+` | 需求内的列表项 `- AC-...:` |
| 用例 | 验收用例 | `<AC编号>/[NBE]\d+` | 验收标准下缩进两格的列表项；文字以 `Removed` 开头表示已删除 |
| TERM | 术语 | `TERM-\d{3,}` | PRD 统一语言表格的第一列 |
| OQ | 待澄清项 | `OQ-\d{3,}` | PRD |
| CHG | 变更记录 | `CHG-\d{3,}` | PRD 变更日志表格的第一列；同一编号可占多行 |
| MOD / EXT | 模块 / 扩展点 | `MOD-\d{2,}` / `EXT-\d{2,}` | `docs/architecture/overview.md` |
| IF | 接口 | `IF-\d{3,}` | `docs/architecture/modules/*.md` |
| EVT | 领域事件 | `EVT-\d{2,}` | docs/architecture/events.md（可选产物） |
| FLOW | 调用流程 | `FLOW-\d{2,}` | `docs/architecture/flows.md` |
| ADR | 架构决策 | `ADR-\d{3,}` | `docs/adr/ADR-*.md`，一文件一条 |
| T | 任务 | `T-\d{3,}` | `docs/tasks.md` |
| DEBT | 技术债 | `DEBT-\d{3,}` | `docs/debt.md` |
| 规则 | 检查规则 | `[a-z]+\.\d{2,}`；项目规则同一形式，前缀不得是内置规则的区域（如 `acme.01`，Release 1 为 `x\.[a-z]+\.\d{2,}`） | 代码与 `harness.json` |

规则编号使用小写加点（如 `trace.01`），与产物编号（如 `ADR-001`）在形式上不重叠。

## 3. 各产物的必填字段

| 实体 | 必填字段 | 取值 |
|---|---|---|
| FR / NFR | Status, Release, Priority | Active / Removed；正整数；P0 / P1 / P2 |
| NFR | Type | Quantitative / Constraint / Scenario |
| FR / NFR（可选） | Replaces, Replaced-By | Replaces 列出被取代的需求或验收标准编号；被取代的需求用 Replaced-By 指回取代者，两边须互相对应（prd.12）。取代者的 Release 不大于 Current-Release 时，被取代的条目按 Removed 判定：覆盖类规则（trace.01、task.02、test.02）不再要求它，trace.03 报告对它的引用；在此之前被取代的条目照常有效 |
| NFR（Scenario） | Adds, Allowed-Paths, Closed-Modules | 文字 |
| NFR（质量场景，可选） | Attribute, Stimulus, Environment, Response, Fitness | Attribute 取内置 7 项枚举（`Performance`、`Reliability`、`Security`、`Modifiability`、`Maintainability`、`Usability`、`Portability`）或 `harness.json` `quality.attributes` 中的扩展值；Stimulus/Environment/Response 声明任一项时三者须齐全（prd.13）；Fitness 为逗号分隔的规则编号/前缀、自定义规则编号或 `manual (<原因>)`（qual.01）；含 Measure+Threshold 隐式绑定 perf.01，Type 为 Scenario 隐式绑定 arch.04、arch.05 |
| OQ | Status；Closed 时 Resolution；可选 Relates（关联的需求编号，task.07 据此判定） | Open / Closed |
| MOD | Status, Paths, Public, Depends, Interfaces, Covers, Core, Coverage | Paths/Public 为 glob 列表；Core 为 true/false；Coverage 为 0-100 |
| IF | Module, Covers，及一个首行为 `// IF-xxx` 的代码块（签名） | |
| EVT | Status, Publisher, Subscribers, Covers，及一个首行为 `// EVT-n` 的代码块（Payload 签名）；可选 Domain, Channel, Delivery, Exempt-Cycle | Status: Active / Removed；Publisher 为单个或逗号分隔 MOD-n；Subscribers 为逗号分隔 MOD-n 或 `External`（空列表触发孤儿事件告警）；Domain 须在统一语言代码名列中；Exempt-Cycle 指向有效已批准 ADR 编号（豁免 evt.03 异步环检测） |
| MOD（可选） | Owner, Exempt-Stability | Owner：逗号分隔的代码托管平台用户或团队（`@user`、`@org/team`），harness codeowners 命令 与 if.04 使用（AC-009-2、AC-009-6）；Exempt-Stability：逗号分隔的 `MOD-n (ADR-n)`，豁免 deps.05 对这些被依赖模块的检查（AC-036-2） |
| MOD / IF / EVT（可选） | Domain | 该模块、接口或领域事件使用的领域概念代码名，逗号分隔；每个名称必须出现在统一语言表格的"代码名"列（规则 term.02） |
| FLOW | Covers, Steps | Steps 为同步调用 `MOD-a -> IF-xxx`、异步发布 `MOD-a => EVT-n` 与异步订阅 `EVT-n => MOD-b` 的有序列表，见第 4 节 |
| EXT | Status, Interface, Paths, Closed, Relates | Relates 必须是 Scenario 类 NFR |
| ADR | Status, Relates；正文含 `## 背景`、`## 决策`、`## 后果` | Proposed / Accepted / Superseded；Superseded 时 Superseded-By |
| T | Status, Covers, Design, Scope, Depends；可选 Extends, Flow | Status: Todo / InProgress / Done / Blocked；Covers: FR、NFR 或 AC 编号；Scope: 仓库相对路径 glob |
| T（机械改动，可选） | Kind, Rewrite, Relates | Kind: mechanical；Rewrite: 逗号分隔的 `<旧前缀> -> <新前缀>`；Relates 须含一个 ADR；此时 Design 可为空（AC-050-1） |
| CHG（接口变更） | 说明列以 `Breaking:` 开头 | 删除接口或修改签名的变更必须标注（AC-009-3） |
| DEBT | Status, Module | Open / Resolved |
| 进度记录 | 标题 `### <日期> T-n`（日期在前，不构成任务实体；标题后可加说明），正文含 `- 结论：` 与 `- 遗留：` 两行 | 位于 `docs/progress.md`；同一任务可有多条，任意一条两行齐全即可 |
| 产物文件 | 文件头 Status | Draft / Approved（Approved 只能由 `harness approve` 写入） |

## 4. 调用流程步骤

```markdown
### FLOW-02 写操作门禁
- Covers: FR-012, FR-025
- Steps: MOD-12 -> IF-017, MOD-11 -> IF-016, MOD-11 -> IF-012
```

每一步支持三种形式：
- 同步调用：`MOD-a -> IF-xxx`（调用方模块 -> 被调用接口）。规则 `arch.03` 检查：接口存在，且接口所属模块是调用方自身或在调用方的 Depends 中。
- 异步发布：`MOD-a => EVT-n`（发布方模块 => 领域事件）。规则 `evt.02` 检查：事件存在，且 `MOD-a` 在该事件的 `Publisher` 中，不要求发布方静态 `Depends` 订阅方。
- 异步订阅：`EVT-n => MOD-b`（领域事件 => 订阅方模块）。规则 `evt.02` 检查：事件存在，且 `MOD-b` 在该事件的 `Subscribers` 中；同一事件可连续扇出至多个订阅方。

## 5. 测试引用编号

测试名中出现的用例、接口、扩展点编号视为引用。编号中的 `-` 和 `/` 在函数名中写作 `_`：

| 引用 | Go 测试名示例 |
|---|---|
| `AC-001-1/N1` | `TestInit_AC_001_1_N1` |
| `IF-012` | `TestRun_IF_012` |
| `EXT-01` | `TestExample_EXT_01` |

## 6. 项目配置 `harness.json`

```json
{
  "languages": ["go"],
  "sourcePaths": ["cmd/**", "internal/**"],
  "testReports": [".harness/reports/*.xml", ".harness/reports/*.jsonl"],
  "smoke": "go build ./... && go test ./internal/app/...",
  "sensitivePaths": [".env*", "*.pem", "*.key", "id_rsa*"],
  "sensitiveAllow": [".env.example"],
  "dangerousCommands": ["git push --force", "git push -f", "curl * | sh", "wget * | sh"],
  "vagueWords": ["快速", "友好", "适当", "尽量", "等等", "之类", "如有必要", "和/或", "大约", "灵活", "高效", "包括但不限于"],
  "commitMaxLines": 400,
  "stopMaxBlocks": 3,
  "staleCommits": 10,
  "start": "go run ./cmd/harness version",
  "tools": { "go": { "lint": "staticcheck ./..." } },
  "rules": []
}
```

整个文件的规范化哈希记入锁文件（规则 `cfg.01`）：按 JSON 解析，去掉键为 `"//"` 的注释项，键排序后紧凑序列化再求哈希，因此空白、键顺序和注释的变化不算配置变化。配置有实际变化时，须在 PRD 变更日志新增一行对象为 `harness.json` 的 CHG，或新增一条 Relates 含 `harness.json` 的 ADR，然后运行 `harness lock`。

`ci.01`、`cfg.02` 只检查存在 `harness.json` 的项目（执行过 `harness init`）。

Release 2 新增与删除的字段：

- `start`：启动命令；没有可启动应用的项目写 `none: <原因>`（AC-027-1）。`smoke` 为冒烟测试命令。
- `tools`：按语言覆盖 `format`、`lint` 命令，未覆盖的使用语言配置包的默认值；语言必须在 `languages` 中（AC-014-3，规则 cfg.03）。
- `rules`：声明式自定义规则，字段见 IF-036 的 `Def`（如 `{"id": "acme.01", "kind": "forbid", "paths": ["internal/**"], "pattern": "fmt\\.Println", "message": "用日志", "samples": ".harness/rules/acme.01", "approveFor": ["design"]}`）。
- `phases` 删除；存在时被忽略。

Release 3 新增的字段：

- `baseline`：基线分支，默认 `origin/main`；test.06 与 `harness check mutation` 取 HEAD 与它的合并基点（AC-022-3、AC-023-1）。
- `stability`：`{"tolerance": 0, "maxFanOut": 7}`，缺省取这两个默认值（规则 deps.05、deps.06）。
- `tools.<语言>.mutation`：覆盖语言配置包的变异测试命令，`{files}` 替换为改动的源文件。

Release 4 新增的字段：

- `licenses`：允许的 license 列表（SPDX 标识，如 `["MIT", "Apache-2.0"]`）；缺省时只要求依赖白名单填写 license（AC-026-2）。
- `cooldownDays`：依赖首次发布到允许引入的最少天数，默认 30（AC-026-3）。
- `rules` 新增 `kind: "command"`：`command` 为在项目根以 `sh -c` 运行的命令，`files` 为命令用到的脚本文件 glob，`timeout` 为秒数（默认 30），见第 11 节。

Release 10 新增的字段：

- `uiFormats`：要生成与检查的 UI design token 输出格式列表（如 `["swift"]`、`["xaml"]`、`["compose"]`、`["css", "tailwind"]`）；缺省或为空时默认 `["css", "tailwind"]`，未声明的格式不生成（AC-064-1，规则 cfg.03 校验名称已登记）。

Release 16 新增的字段：

- `quality`：质量场景与适应度函数配置（FR-071，ADR-043），可选：
  - `attributes`：字符串列表，在内置 7 项质量属性枚举之外追加的项目自定义质量属性（如 `["Compliance"]`）；
  - `requireFitness`：布尔值，默认 `false`；开启为 `true` 时规则 `qual.02` 要求当前 Release 范围内每条 Active NFR 具备显式或隐式适应度函数绑定（或 `manual (<原因>)`）。
- `evolution`：演进耦合与模块认知负载观测阈值（FR-073，ADR-045），可选，缺省值如下：
  - `windowCommits`：滑动窗口提交数，默认 `200`；
  - `minSamples`：最小有效逻辑变更样本数，默认 `10`；
  - `maxModulesPerCommit`：单次提交/任务触达活跃模块数上限，默认 `5`（超过视为大范围机械重构并自动排除）；
  - `minCoChanges`：变更共现对最小共现次数，默认 `5`；
  - `couplingThreshold`：变更共现耦合度下限 `C_AB / min(C_A, C_B)`，默认 `0.50`；
  - `minCommits`：`evo.02` 热点判定的窗口最小变更次数，默认 `8`；
  - `maxFiles`：`evo.02` 非测试源文件数阈值，默认 `15`；
  - `maxInterfaces`：`evo.02` 对外接口数阈值，默认 `8`；
  - `maxBlocks30d`：`evo.02` 近 30 天门禁/检查拦截次数阈值，默认 `5`。
- `mode`（Release 19 可选，FR-080、ADR-049）：`""` 为标准代码模式，`"product"` 为独立产品模式（无需配置 `languages`/`sourcePaths`/`start`/`smoke`，`harness check` 仅运行产品层适用规则）。
- `upstreamContracts`（Release 19 可选，FR-081、ADR-049）：数组，每项含 `alias`（上游别名）与 `path`（离线契约包文件路径），供同步命令锁入本地 `harness.lock` 的 `contracts` 段。
- `onApproveComplete`（Release 20 可选，FR-083、ADR-050）：命令字符串，当全部待批准单位清零后由 `harness approve` 经平台 shell 执行（默认超时 `30s`，标准输入传入批准完成摘要 JSON）；命令失败或超时仅打印告警并记入事件日志，不回滚已写入的 `harness.lock`。

- `integrationInputs`（Release 26.1，FR-097）按语言列出额外项目输入，例如 `{"go":["fixtures/**","scripts/check.sh","shared/schema.json"]}`。路径相对项目根，支持与 sourcePaths 相同的匹配语义。声明与实际匹配路径均参与摘要。每个模式须至少匹配一个可读的仓库内文件。未声明时沿用可完整推断的默认集合，不能推断的自定义输入须补充声明。

## 7. 锁文件 `harness.lock`

JSON，键按字典序排序，两次生成逐字节一致。

```json
{
  "version": 2,
  "items": { "FR-001": "sha256:…", "AC-001-1/N1": "sha256:…", "IF-001": "sha256:…", "snapshot:IF-001": "sha256:…", "rule:acme.01": "sha256:…", "config": "sha256:…" },
  "units": {
    "FR-001": { "hash": "sha256:…", "text": "### FR-001 …", "by": "name <email>", "at": "2026-11-25T10:00:00Z", "upstream": {} },
    "MOD-02": { "hash": "sha256:…", "text": "…", "by": "…", "at": "…", "upstream": { "FR-001": "sha256:…" } }
  },
  "audit": {},
  "deps": { "go:github.com/x/y": { "exists": true, "firstPublished": "2024-01-02T00:00:00Z", "ok": true, "at": "2026-12-02T10:00:00Z" } }
}
```

规范化：统一为 LF，去掉行尾空白，连续空行合并为一行，去掉首尾空行。实体的哈希覆盖其标题到实体范围结束的全部文本。

`items` 的键与值：

| 键 | 值 |
|---|---|
| FR / NFR 编号 | 需求实体的哈希；需求为 Removed 时值前加 `removed:` |
| 用例编号 | 用例所在行文字的哈希；用例已删除时值前加 `removed:` |
| IF 编号 | 接口实体的哈希 |
| EVT 编号 | 领域事件实体的哈希（存在 docs/architecture/events.md 时） |
| CHG 编号 | 该编号全部表格行的哈希，用于判断哪些变更记录是锁定之后新增的 |
| ADR 编号 | ADR 实体的哈希，用于判断哪些 ADR 是锁定之后新增的 |
| `config` | `harness.json` 的规范化哈希（文件存在时，见第 6 节） |
| `snapshot:IF-n` | 接口快照中该接口签名的哈希（AC-009-1） |
| `snapshot:EVT-n` | 领域事件快照中该事件 Payload 签名的哈希（AC-072-4） |
| `rule:<编号>` | 自定义规则的定义与样本目录（全部文件按路径排序）的哈希；command 规则另含 `files` 匹配的文件；定义、样本或脚本变化都要重新执行 `harness lock`（AC-046-3、AC-046-3） |

`units` 按批准单位编号记录批准（AC-047-1）：`hash` 与 `text` 为批准时的规范化内容（不含 Status 字段；PRD 正文不含变更日志），`upstream` 为批准时各上游单位的哈希。Release 1 的 `phase` 与 `approvals` 由 `harness lock` 迁移后删除（AC-047-6、AC-048-1）。Release 17 新增 `version: 3` 瘦身格式（FR-075、ADR-047）：主锁文件 `harness.lock` 的 `units` 仅保留 `hash`、`by`、`at`、`upstream`（省略 `text`），活跃单位已批正文确定性压缩存储于受保护文件 `.harness/approved-texts.json.gz`（已归档 `Done` 任务正文裁剪不写入），普通检查与门禁热路径不解压该文件，仅在 `approve`/`preflight`/`preview` 计算逐行差异时按需加载；读取器向后兼容 `version: 1/2/3`。

历史任务与进度归档目录（Release 17，ADR-047）：`docs/tasks/archive/release-<R>.md` 与 `docs/progress/archive/release-<R>.md` 存放已完成 Release 的只读归档记录；归档任务继续参与 `T-n` 编号唯一性校验，不进入活跃批准单位列表。

`deps` 由 `harness audit deps` 写入（AC-026-3）：键为 `<生态>:<包>`；`firstPublished` 缺省表示包仓库不提供发布时间，冷却期不适用；`ok` 为 false 时 `reason` 写明原因。`harness lock` 保留 `deps` 不变。

Release 19 可选扩展（FR-079、FR-080、FR-081，ADR-049）：

- `units.<ID>.source`：来自产品规格包同步的产品层批准出处标记（本地批准省略该字段）。
- `contracts`：上游契约别名到已锁定离线快照的映射（含 `repo`、`commit`、`interfaces`、`events`），由契约同步命令写入、`harness lock` 保留不变，供 `ctr.01` 100% 离线校验。
- 违规基线文件 .harness/baseline.json（受 `gate.protect` 保护）：含 `version`（当前为 1）与按规则、文件、指纹排序的 `entries` 数组，仅允许登记 10 条存量噪音规则，受 `base.01` 单向棘轮约束。
- 离线规格包清单 spec-manifest.json：含 `version`、`source`、`files`（导出文件相对路径到 SHA-256 映射）与 `units`（已批准产品层单位哈希、批准人与时间），确定性排序写出。
- 离线契约包 harness-contracts.json 与顶层跨仓工作区清单 harness.work.json：前者含 `version`、`repo`、`commit`、`interfaces` 与 `events`；后者含 `repos` 数组（`name`、`path` 与可选 `role`），供跨仓只读追溯与兼容检查读取。

锁文件不存在时视为空基线：依赖锁文件的规则不报告"消失"或"未登记"，`harness lock` 生成第一份锁文件。

## 8. 接口锚点与快照

接口实现处的声明紧前一行写锚点注释：

```go
// harness:IF-022
func Check(root string, opt CheckOptions) (engine.Report, error) {
```

`harness snapshot` 把每个锚点后的声明去掉注释与函数体、空白规范化后写入 `docs/architecture/interfaces.txt`，每个接口一段、按编号排序：

```
IF-022
func Check(root string, opt CheckOptions) (engine.Report, error)
```

详细设计中接口代码块里同名声明经相同规范化后与快照比对（规则 if.03）；代码块中的说明注释不参与比对。

Release 3 起锚点用各语言的行注释：Go、TypeScript/JavaScript、Java/Kotlin、C/C++、protobuf 为 `// harness:IF-n`，Python 为 `# harness:IF-n`；各语言的签名截取规则见 MOD-14。OpenAPI 契约在 operation 下写一行 `x-harness-interface: IF-n`，文件名须为 `openapi*.yaml|yml|json` 或 `*.openapi.yaml|yml|json`。详细设计的代码块按语言标记（如 ` ```ts `、` ```proto `、` ```yaml `）选择解析方式。

Release 16 领域事件锚点与快照（FR-072，ADR-044）：在 8 种已注册编程语言（Go、TypeScript/JavaScript、Python、Java/Kotlin、C/C++、Rust、Swift、C#）源码事件类型声明紧前一行写 `harness:EVT-n` 注释（按各语言行注释语法如 `// harness:EVT-01` 或 `# harness:EVT-01`）。`harness snapshot` 提取包含完整 Payload 字段定义的规范化签名，**仅当项目存在 docs/architecture/events.md 或源码中存在 `harness:EVT-n` 锚点时**，按事件编号排序写出独立快照文件 docs/architecture/events.txt（格式与 `docs/architecture/interfaces.txt` 对称，每段首行为 `EVT-n`、次行为规范化 Payload 签名）；未使用领域事件的项目不生成该文件。修改或删除已锁定事件的 Payload 签名须在 PRD 变更日志登记 `Breaking:` 变更或有效已批准 ADR（规则 evt.05）。

## 9. 外部工具报告

`harness check lint`、`harness check unit` 分别写入 `.harness/reports/lint.json`、`.harness/reports/unit.json`（字段见 IF-033），其中 `sourceHash` 为生成时 sourcePaths 内源文件的哈希，与当前不同即过期。报告不提交到仓库；CI 中先运行这两个命令再运行 `harness check`。`harness check mutation` 写入 `.harness/reports/mutation.json`，只产生告警，不必在 CI 中运行。`harness check perf` 写入 `.harness/reports/perf.json`（字段见 IF-033 的 PerfReport），同样按 `sourceHash` 判断过期。

集成记录位于 `.harness/reports/integration-<语言>.json`。Release 26.1 使用 version 2，记录非空 runId、language、cwd、commandHash、sourceHash、testHash、configHash、exitCode、complete 与按仓库相对路径排序的 reports（path、hash）。命令只存摘要。只有本次完整成功且每个路径唯一、实际字节与摘要相符才可验收。旧版、裸报告或未完成记录提示按语言重跑。

**脚本与摘要**（FLOW-45）沿用 version 2。对新增识别的包装或动态调用，在 configHash 的输入中增加带版本标识且有明确长度边界的脚本选择信息，按命令位置绑定规范化的所选相对路径，文件内容仍按唯一路径计入一次。变量改选即使两脚本内容相同也失效。只保存摘要，不落盘命令原文或变量值。旧记录缺少该绑定时运行 `harness check integration --lang <语言>` 重新生成，禁止补填。未使用包装或动态选择的普通命令保持原计算方式。

**跨版本取证**（FLOW-47，ADR-061）保留运行记录版本 2。对一切受标准输入脚本、解释器选项（含 Bash 无参数长选项 `--noprofile`/`--norc` 与 Python `-W...` 警告参数）、环境变量展开、只读变量重绑及文件描述符重定向影响的命令，统一使用独立的摘要域 scripts-v2（与旧版 scripts-v1 严格隔离），按命令出现顺序对规范化脚本列表编码并加长度边界。实际文件按唯一路径取内容。未受影响的普通命令保持原输入算法。旧记录（含旧版生成的 scripts-v1 重绑样本）即使有非空 configHash 和 runId，也必须按当前选择重新计算并比较，失配立即拒绝。历史样本保留旧版源码提交、构建方法、平台、去敏的固定命令、生成方法及原始报告与记录的字节摘要。不得修改原件来模拟缺项。

**路径核对**（FLOW-47，ADR-061）覆盖普通输出重定向与强制覆盖重定向 `>|`，从已验证的检出根和工作目录开始，按实际访问顺序核实原始路径的每一段，已存在目录先查链接与类型，遇到 .. 时只能回到已验证存在的仓内普通父目录；尚不存在的中间目录前缀不能借后续 .. 折叠消去。拒绝链接绕行和不确定的目标。非候选链接仅在可证明指向仓内普通文件且不可能引入候选时忽略。POSIX 普通名称中的冒号不作为统一拒绝依据，目标平台的盘符、特殊数据流和保留名称须在写入前识别。路径按目标平台与底层卷的实际大小写等价关系检查重复与父子冲突，禁止静默改名。候选与尚不存在的新建输出目标均须与每种已启用语言的实际输入、默认夹具（如 Go testdata）、嵌入资源（如 go:embed）及声明范围核对。

**活动标记**（FLOW-48）语言锁内用带版本的标记关联工作区身份、语言、runId、执行环境身份、启动状态和树标识。启动中尚无可验证的树标识时保留占用。环境身份必须能区分系统、主机及进程命名空间，使用本机可验证的不透明标识，不保存环境变量、命令和主机原始标识。旧格式、身份缺失、编号不符、无法验证来源均不得凭 PID 或本机找不到作业而清理。活动标记和备份永不作为分片输入。

**报告路径** 以仓库根为基准，保留子工程 cwd 下的 `.harness/reports/` 默认路径。独立路径段 `**` 可跨零至多层目录，`*` 仅在一段内匹配。规范化为以 / 分隔的仓库相对路径，去重排序。显式路径与模式重合只记一次。排除 Git 元数据、批准数据、锁文件、运行记录、工具自身的 lint 和 unit 报告及 `.harness/session/` 下的备份、锁和分片。受版本控制的旧文件不能单凭匹配进入本轮。拒绝越界、链接绕行、输入重合及无唯一归属的候选。

**传输与汇总**（FLOW-44）两种 CI 的分语言作业使用同一非空 `HARNESS_SHARD_ID` 标识本次流水线。可选 `HARNESS_SHARD_ROOT` 限定允许暂存的检出根目录，与实际根不同或无法核实时不暂存。它不替代流水线标识，也不改变下载路径。普通本地运行无须设置两者。

- 每个作业依次执行 `harness check integration --lang <语言>`、`harness check lint --lang <语言>`、`harness check unit --lang <语言>`。仅传输本次新建的 `.harness/session/shards/harness-reports-<语言>/`。单语言单作业省略 --lang，无须另行汇总。
- 每片含 `integration.manifest`、`lint.manifest`、`unit.manifest` 三份 JSON，字段为 Job、Language、RunID、Files。Job 等于流水线标识，RunID 与本片记录的 runId 一致且跨片唯一。Files 逐项给出 path 和 hash。集成清单依次列出已排序的原始报告及运行记录，另两份分别列出本轮 lint 和 unit 文件。各文件保留仓库相对路径。
- 多语言作业完成后，在同一提交的干净检出下载至上述独立目录，执行 `harness check collect [--json]`。它拒绝 --lang，不运行语言工具。先在内存中统一核对配置语言全集、输入、来源、清单、归属、全部目标路径与祖先目录的等价及文件—父目录冲突、以及文件字节，全部通过后再排他创建文件；任一分片（含末片）冲突时零写入退出。缺片、多片、编号不符、额外文件、父子路径冲突或目标已存在均非零退出。保留现场，核对标识，重跑分片后在新检出重试。汇总成功再执行 `harness check smoke` 和 `harness check`。
- **同语言跨平台补充分片**（FLOW-52，ADR-062）：语言配置可声明可选的 `platformTests.<平台>` 命令。在对应目标操作系统上运行 `harness check integration --lang <语言> --platform <平台>`（要求 `<平台>` 仅含可移植字符 `[a-z0-9-]+` 且等于 `runtime.GOOS`），产出 `.harness/reports/integration-<语言>--<平台>.json`（`version: 2`，附带 `"platform": "<平台>"` 字段，与主记录共享同一份 `IntegrationInputs` 但各自绑定命令摘要与互不重叠的报告路径）。启用 `HARNESS_SHARD_ID` 时，补充分片暂存至 `.harness/session/shards/harness-reports-<语言>--<平台>/` 并仅写出带 `Platform` 字段的 `integration.manifest`（无需重复上传 `lint`/`unit`）。`harness check collect` 拒绝 `--platform`，自动识别并整组校验主语言分片与全部平台补充分片后原子还原。只读验收合并同一语言全部有效记录的报告，按用例判定“至少一平台通过且全平台零失败”方为覆盖，全部平台均为 skipped 时仍阻断。

非功能需求可声明测量（AC-027-2）：

```markdown
### NFR-003 门禁延迟
- Measure: go run ./scripts/gate-latency
- Threshold: <= 200
```

`Measure` 命令在项目根运行，标准输出最后一行为数值；`Threshold` 为比较符（`<=`、`<`、`>=`、`>`）加数值。两者须成对出现（规则 perf.02）。

## 10. 依赖白名单 `docs/dependencies.md`

```markdown
# 依赖白名单

| 包 | 生态 | License | ADR |
|---|---|---|---|
| github.com/x/y | go | MIT | ADR-003 |
```

生态取 go、npm、pypi、maven、vcpkg、conan（IF-046）。文件正文是一个批准单位。规则 pkg.01 ~ pkg.03 读取本表。

## 11. 外部命令规则

标准输入为 IF-050 输出的项目模型 JSON：

```json
{"entities": [{"id": "FR-001", "kind": "FR", "title": "…", "fields": {"Status": "Active"}, "file": "docs/PRD.md", "line": 52}],
 "cases": [{"id": "AC-001-1/N1", "text": "…", "file": "docs/PRD.md", "line": 60}],
 "terms": [], "changes": [], "dependencies": []}
```

外部命令不得联网，也不得修改项目文件：它在全量检查与批准前检查中运行，结果须只取决于标准输入与已锁定的脚本。harness 不强制这一点，由项目自己保证（AC-046-6）。

标准输出为违规数组，空数组表示通过；`line` 可省略：

```json
[{"file": "docs/PRD.md", "line": 52, "message": "FR-001 缺少 Owner", "fix": "补上 Owner 字段"}]
```

## 12. 事件日志 `.harness/events.jsonl`

每行一个事件（字段见 IF-044），不提交到仓库；超过 10 MB 时轮转为 `.harness/events.1.jsonl`，只保留一份旧文件。

```json
{"at": "2026-12-02T10:00:00Z", "trigger": "gate:PreToolUse", "blocked": true, "rules": ["task.07"], "files": ["docs/tasks.md"], "millis": 42, "tasks": ["T-103"]}
```

FLOW-50 的可选 denials 数组只记录已拒绝的具体对象。每项包含 rule 和 cause，可附 task、target、scopeMatch、approval。target 仅限经静态确认的项目相对路径或对象编号（对 BSD sed 替换脚本等非路径参数或无法证明归属的命令参数，target 必须留空表示未知）。scopeMatch 取 matched、outside 或 unknown，approval 取 valid、invalid 或 unknown。未评估的字段不得写成失败。原因区分 no_task、outside_scope、approval_invalid、lint_missing、lint_stale、lint_invalid、lint_violation、task_evidence、task_progress、task_linked 和 unknown；多份分语言 lint 报告同时缺失、过期或损坏时，逐份按实际报告路径记录独立明细，不合并为单一错误目标。不得写入原始违规文本、命令、文件内容、凭据或批准正文。写入、流式读取与 10 MB 轮转使用一致的单事件行容量上限（支持包含 10,000 条及以上路径的单次拒绝事件），轮转前后单次拒绝恒计为 1 次事件。

例如一次检查同时命中 lint.01 和 task.08，前者的目标来自实际违规，后者记录被联动阻断的任务。保留外层 rules、files、tasks 的去重及统计口径。旧事件没有明细时不通过集合组合生成明细。沿用原轮转与写入失败策略。

```json
{"at":"2026-12-25T01:00:00Z","trigger":"check","blocked":true,"rules":["lint.01","task.08"],"files":["docs/tasks.md"],"millis":42,"denials":[{"rule":"lint.01","cause":"lint_stale"},{"rule":"task.08","cause":"task_linked","task":"T-103","target":"docs/tasks.md"}]}
```
