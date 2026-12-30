# 调用流程

- Status: Approved

每个流程的 Steps 按调用顺序列出"调用方模块 -> 被调用接口"（格式见 `docs/architecture/formats.md` 第 4 节）。

### FLOW-01 全量检查
- Covers: FR-003, FR-007, FR-011, FR-017, FR-030, FR-035, FR-042, FR-046, FR-008, FR-046, FR-026, FR-028, FR-060, FR-061
- Steps: MOD-01 -> IF-022, MOD-02 -> IF-009, MOD-09 -> IF-010, MOD-09 -> IF-004, MOD-09 -> IF-001, MOD-09 -> IF-002, MOD-09 -> IF-006, MOD-09 -> IF-007, MOD-09 -> IF-008, MOD-09 -> IF-033, MOD-02 -> IF-014, MOD-02 -> IF-036, MOD-02 -> IF-013, MOD-02 -> IF-012, MOD-05 -> IF-003, MOD-05 -> IF-035, MOD-05 -> IF-028, MOD-17 -> IF-050, MOD-05 -> IF-046, MOD-01 -> IF-044, MOD-05 -> IF-063

cli 调用 app.Check；app 加载快照（配置、语言注册表、产物、锁文件、git 仓库、测试报告），注册内置规则后运行引擎；规则通过语言接口提取注释和测试名；cli 按格式输出并设置退出码。

Release 2：快照另读 lint 与 unit 报告；app 构造项目自定义规则并先用样本验证；依赖、封装、接口锚点类规则经 IF-035 解析 Go 源码，批准类规则经 IF-028 取批准状态。cli 把子命令名放入 CheckOptions，供文档引用检查。

Release 4：外部命令规则由 custom 经 IF-050 取项目模型 JSON 后运行；pkg.01 经 IF-046 解析依赖清单；cli 把结果追加到事件日志（IF-044）。

### FLOW-02 写操作门禁
- Covers: FR-012, FR-025, FR-037, FR-047, FR-048, FR-058, FR-028, FR-044
- Steps: MOD-01 -> IF-019, MOD-01 -> IF-025, MOD-02 -> IF-009, MOD-02 -> IF-017, MOD-11 -> IF-028, MOD-01 -> IF-019, MOD-01 -> IF-044, MOD-02 -> IF-059

claudecode 适配器解码 PreToolUse 输入为门禁请求，项目根取最近的含 harness.json 的目录（AC-058-1）；app 用轻量快照（不读测试报告和源码）调用 gate.Decide；产物写入不再按阶段判定；源码写入时 gate 查询 InProgress 任务的批准链（IF-028 Chain）；适配器把判定编码为 deny 输出。Release 5：codex 适配器按自己的事件解码为同样的请求（ADR-027）。项目无法加载时 app 改调 IF-059：读取只按默认敏感路径拒绝，写入与命令拒绝（AC-025-1/B2，ADR-030）。

### FLOW-03 命令执行后比对
- Covers: FR-012, FR-056, FR-044
- Steps: MOD-01 -> IF-019, MOD-01 -> IF-025, MOD-02 -> IF-017, MOD-11 -> IF-018, MOD-01 -> IF-019

除 FLOW-38 的独立只读等待外，PreToolUse(Bash) 放行时 gate 调用 Before 记录状态；PostToolUse(Bash) 时调用 After，恢复范围外改动并把恢复清单反馈给代理。恢复前另存被覆盖的内容，清单列出另存位置（AC-056-2）。

### FLOW-04 写后产物检查
- Covers: FR-012
- Steps: MOD-01 -> IF-019, MOD-01 -> IF-025, MOD-02 -> IF-017, MOD-11 -> IF-012, MOD-01 -> IF-019

PostToolUse 写入产物文件后，gate 按文件类型选择规则前缀（如 `prd.`）运行引擎，结果作为反馈返回代理。

### FLOW-05 会话结束检查
- Covers: FR-012, FR-024, FR-057
- Steps: MOD-01 -> IF-019, MOD-01 -> IF-025, MOD-02 -> IF-009, MOD-02 -> IF-017, MOD-11 -> IF-012, MOD-01 -> IF-019, MOD-02 -> IF-059

项目无法加载时 app 改调 IF-059，结束同样计入连续阻止次数，达到默认上限后放行（AC-012-4/E2）。

### FLOW-06 会话开始注入
- Covers: FR-024, FR-048
- Steps: MOD-01 -> IF-019, MOD-01 -> IF-025, MOD-02 -> IF-017, MOD-11 -> IF-028, MOD-11 -> IF-012, MOD-01 -> IF-019

注入批准状态摘要（IF-028 Summarize）与建议的 skill，取代当前阶段。

### FLOW-07 初始化
- Covers: FR-001, FR-013, FR-014, FR-016, FR-043, FR-051, FR-060, FR-061
- Steps: MOD-01 -> IF-037, MOD-01 -> IF-026, MOD-02 -> IF-020, MOD-13 -> IF-004, MOD-13 -> IF-034, MOD-13 -> IF-019, MOD-13 -> IF-037, MOD-13 -> IF-060, MOD-13 -> IF-062

cli 取当前版本放入 InitOptions；scaffold 按语言配置包生成配置与缺失的工具配置文件，CI 固定版本不是发布版本号时拒绝。

### FLOW-08 人工批准
- Covers: FR-037, FR-047, FR-046, FR-056
- Steps: MOD-01 -> IF-024, MOD-02 -> IF-018, MOD-02 -> IF-009, MOD-02 -> IF-029, MOD-02 -> IF-014, MOD-02 -> IF-036, MOD-02 -> IF-012, MOD-02 -> IF-005, MOD-02 -> IF-006

app 先确认交互式终端，有代理命令正在执行时等待其结束（IF-018 Running，ADR-018），列出范围内待批准的单位与差异，运行批准前检查（单位所在文件的结构规则、上游已批准、登记在该单位类型上的自定义规则），人确认后写入按单位的批准记录。

### FLOW-09 提交检查
- Covers: FR-010, FR-013, FR-034, FR-050, FR-028
- Steps: MOD-01 -> IF-022, MOD-02 -> IF-009, MOD-09 -> IF-007, MOD-02 -> IF-012, MOD-05 -> IF-035, MOD-01 -> IF-044

git 的 commit-msg hook 调用 `harness check commit adr.03 --msg-file <信息文件>`，检查暂存区与即将形成的提交信息；CI 调用 `harness check commits <范围>`，检查范围内每个提交。快照中的 Repo 提供提交与改动，规则 `commit.*`、`adr.03` 判定。pre-commit 钩子调用 `harness check pre-commit`，此时提交信息尚未写出，不运行依赖 Task 尾注的规则。只改产物与锁文件的需求提交可用 Change 尾注代替 Task 尾注（AC-013-5），此时依赖任务的 `commit.02`、`commit.04` 不适用。机械改动任务的提交由 `commit.05` 经 IF-035 逐行判定只改了 import 路径与模块声明行（AC-050-3）。

### FLOW-10 锁定
- Covers: FR-004, FR-041, FR-047, FR-048
- Steps: MOD-01 -> IF-023, MOD-02 -> IF-009, MOD-02 -> IF-012, MOD-02 -> IF-029, MOD-02 -> IF-005, MOD-02 -> IF-006

Release 2：锁文件为 Release 1 格式时经 IF-029 Migrate 迁移为按单位批准，并删除 phase 字段。

### FLOW-11 外部工具报告
- Covers: FR-014, FR-021, FR-023, FR-027, FR-027, FR-061
- Steps: MOD-01 -> IF-038, MOD-02 -> IF-009, MOD-02 -> IF-030, MOD-02 -> IF-031, MOD-02 -> IF-032, MOD-02 -> IF-043, MOD-16 -> IF-034, MOD-16 -> IF-040, MOD-16 -> IF-007, MOD-16 -> IF-033, MOD-02 -> IF-014, MOD-02 -> IF-012, MOD-02 -> IF-048, MOD-16 -> IF-062, MOD-16 -> IF-061, MOD-05 -> IF-063

`harness check lint|unit|smoke|mutation`：app 按 kind 调用 toolrun；toolrun 按语言配置包（或项目覆盖）运行工具，unit 用 IF-040 采集覆盖率，mutation 经 IF-007 取相对基线改动的文件，写报告；app 重新加载快照，运行同名区域的规则。

### FLOW-12 接口与领域事件快照
- Covers: FR-018, FR-072
- Steps: MOD-01 -> IF-039, MOD-02 -> IF-009, MOD-09 -> IF-035

`harness snapshot`：app 经 workspace 对 sourcePaths 内实现 IF-035 的语言文件（含 protobuf 与 OpenAPI 契约）提取接口与领域事件锚点声明；按接口编号排序写入 `docs/architecture/interfaces.txt`；当存在 docs/architecture/events.md 或源码含 `harness:EVT-n` 锚点时，同步按事件编号排序写入独立快照文件 docs/architecture/events.txt（ADR-044）。

### FLOW-13 生成 CODEOWNERS
- Covers: FR-009
- Steps: MOD-01 -> IF-042, MOD-02 -> IF-009

harness codeowners 命令：app 经 workspace 读取模块的 Paths、Owner、Depends 与源码锚点，写入 .github 目录下的 CODEOWNERS。

### FLOW-14 依赖审计
- Covers: FR-026
- Steps: MOD-01 -> IF-051, MOD-01 -> IF-049, MOD-02 -> IF-009, MOD-02 -> IF-047, MOD-16 -> IF-046, MOD-16 -> IF-006

`harness audit deps`：cli 把 audit 的 Fetch（IF-051）传给 app；app 加载快照，toolrun 对依赖白名单中的包按生态找到语言的 Manifester 经 Fetch 查询包仓库，按冷却期判定后写入锁文件的 Deps。`harness check` 的 pkg.03 只读锁文件，不联网（ADR-025）。

### FLOW-15 统计
- Covers: FR-028, FR-032
- Steps: MOD-01 -> IF-045, MOD-19 -> IF-044, MOD-19 -> IF-009, MOD-19 -> IF-012

`harness stats`：cli 调用 metrics；metrics 读取事件日志，`--modules` 时另加载快照、运行 deps.*、test.04、test.05、test.02 统计各模块的违规与未通过的验收用例，按模块 Paths 归属拦截事件（ADR-024）。

### FLOW-16 UI 构建
- Covers: FR-015
- Steps: MOD-01 -> IF-057, MOD-02 -> IF-058, MOD-02 -> IF-053, MOD-02 -> IF-056

harness ui build：cli 调用 app.UIBuild；app 读 token 文件经 design 解析，tokenfmt 用全部输出格式生成文件后由 app 写入。harness init --ui 在 init 之后以 skeleton 为真调用同一接口，先写入 scaffold 的骨架（ADR-029）。

### FLOW-17 UI 检查
- Covers: FR-015, NFR-010
- Steps: MOD-01 -> IF-022, MOD-02 -> IF-009, MOD-02 -> IF-014, MOD-02 -> IF-012, MOD-05 -> IF-053, MOD-05 -> IF-054, MOD-05 -> IF-055, MOD-05 -> IF-056

harness check ui：与全量检查相同的路径，ui.* 规则读 token 文件经 design 解析、检查对比度并扫描样式文件，经 tokenfmt 重新生成输出文件并与工作区比较。新增输出格式只登记到 tokenfmt，ui.02 经 All() 覆盖它（EXT-05）。

### FLOW-18 批准网页图文评审
- Covers: FR-070
- Steps: MOD-01 -> IF-068, MOD-01 -> IF-024

单独执行 preview 子命令时，cli 调用 preview.Build（IF-068）生成离线单文件 HTML 并按 `--open` 尝试打开浏览器；执行 `harness approve --view`（可与 `--cascade` 组合）时，cli 先验证交互终端并调用 IF-068 生成并打开评审页，再调用 app.Approve / ApproveCascade（IF-024）由人在终端确认写入锁文件（ADR-042）。

### FLOW-19 质量场景树与适应度评估
- Covers: FR-071
- Steps: MOD-01 -> IF-069, MOD-02 -> IF-009, MOD-02 -> IF-014, MOD-02 -> IF-036, MOD-02 -> IF-012, MOD-01 -> IF-068, MOD-24 -> IF-009, MOD-24 -> IF-036, MOD-24 -> IF-012

执行 `harness trace --quality [--format md|json]` 时，cli 调用 app.QualityTree（IF-069）：app 加载快照（含 NFR 质量场景字段、隐式绑定规则与 `quality` 配置），注册内置规则与项目自定义规则后，仅针对被 NFR 绑定的规则子集运行 engine.Run（IF-012）判定每条质量场景的适应度函数状态（通过/告警/失败/人工豁免/未绑定）并输出质量场景树。执行 `harness preview` 时，preview（MOD-24）经相同快照与规则子集评估逻辑渲染离线质量场景树视图（ADR-043）。

### FLOW-20 领域事件建模与异步流校验
- Covers: FR-072
- Steps: MOD-01 -> IF-039, MOD-02 -> IF-009, MOD-09 -> IF-001, MOD-09 -> IF-035, MOD-01 -> IF-022, MOD-02 -> IF-012, MOD-05 -> IF-035, MOD-05 -> IF-028, MOD-01 -> IF-068

存在可选产物 docs/architecture/events.md 时：workspace 经 IF-001 解析 `EVT-n` 实体，经 IF-035 在 8 种编程语言源码中提取 `harness:EVT-n` 锚点及完整 Payload 字段签名；`harness snapshot`（IF-039）按需写出独立快照 docs/architecture/events.txt；全量检查（IF-022）经 `evt.01` ~ `evt.05` 校验事件结构、孤儿告警、FLOW 异步 `=>` 发布/订阅一致性、跨事件异步逻辑环（经 IF-028 核验 `Exempt-Cycle` 引用的 ADR 已批准）、源码签名一致性与 Breaking CHG 保护；`harness preview`（IF-068）按需渲染领域事件通道叠加层与虚线异步时序箭头（ADR-044）。

### FLOW-21 演进耦合观测与热点诊断
- Covers: FR-073
- Steps: MOD-01 -> IF-071, MOD-19 -> IF-009, MOD-19 -> IF-070, MOD-19 -> IF-044, MOD-01 -> IF-022, MOD-02 -> IF-012, MOD-05 -> IF-071, MOD-01 -> IF-068, MOD-24 -> IF-071

执行 `harness stats --evolution [--commits N] [--by task|commit] [--format md|json]` 时，cli 直接调用 metrics（IF-071）：metrics 加载快照（IF-009）、单次批量拉取滑动窗口 Git 提交历史与作者/增删行（IF-070）并读取近 30 天事件日志拦截次数（IF-044），排除机械改动与大范围提交后按任务或提交聚合输出模块演进事实与变更共现对（标注 `implicit` 与 `crossOwner`）。全量检查（IF-022）中的 `evo.01`、`evo.02` 与 `harness preview`（IF-068）的演进热力/隐性耦合叠加层均直接复用 IF-071，确保规则告警、命令行统计与评审页数据单一来源且只列事实不打分（ADR-045）。

### FLOW-22 批准前只读预检与批次校验
- Covers: FR-074
- Steps: MOD-01 -> IF-073, MOD-02 -> IF-009, MOD-02 -> IF-029, MOD-02 -> IF-072, MOD-02 -> IF-012, MOD-02 -> IF-036, MOD-01 -> IF-068, MOD-24 -> IF-072, MOD-01 -> IF-024

代理或开发者执行 harness preflight [--cascade] [--json] <target>（或别名 `harness approve --dry-run`）时，cli 直接调用 app.Preflight（IF-073，不创建 Terminal、不调用 awaitAgent、不写锁文件）：app 加载快照（IF-009）、收集待批单位（IF-029）、计算 8 位批次校验码（IF-072），并复用与真实批准一致的规则校验管线（IF-012、IF-036、未来版本用例检查与上游硬阻断）返回预检报告。随后调用 `harness preview`（IF-068）在评审页底栏通过 IF-072 渲染同一批次校验码；人在交互终端执行 `harness approve`（IF-024）时现场重算并展示同一 8 位批次校验码供核对确认（ADR-046）。

### FLOW-23 长产物归档、锁文件 v3 与按需上下文
- Covers: FR-075
- Steps: MOD-01 -> IF-075, MOD-02 -> IF-009, MOD-02 -> IF-074, MOD-01 -> IF-076, MOD-01 -> IF-077, MOD-01 -> IF-023, MOD-15 -> IF-074

执行 harness archive --release <R> 时，cli 调用 app.Archive（IF-075）加载快照（IF-009）、迁移已完成任务与进度至只读归档目录，并通过 IF-074（`WriteV3`）写出不含内嵌正文的 `version: 3` 锁文件与裁剪归档正文后的 `.harness/approved-texts.json.gz`；`harness lock`（IF-023）亦自动经 IF-074 迁移至 `version: 3`。普通门禁与检查热路径不解压 `.gz`，仅 `approve`/`preflight`/`preview` 经 `MOD-15`（IF-029）按需调用 IF-074（`ReadTexts`）回填差异旧正文。harness shard prd（IF-076）按原文保哈希拆分 `docs/PRD.md` 至 `docs/prd/*.md`；harness index 与 harness context <ID>（IF-077）按追溯图输出最小依赖锥上下文（ADR-047）。

### FLOW-24 架构演进规则分布与文件共现剖析
- Covers: FR-076
- Steps: MOD-01 -> IF-071, MOD-01 -> IF-078, MOD-19 -> IF-009, MOD-19 -> IF-070, MOD-19 -> IF-044

执行 `harness stats --evolution` 时，cli 调用 metrics.Evolution（IF-071）聚合模块演进事实及按规则编号拆解的近 30 天拦截分布 `blocksByRule`（经 IF-044）；传入 `--xray <MOD-n>` 时，cli 调用 metrics.XRay（IF-078）加载快照（IF-009）并批量读取窗口提交（IF-070），下钻输出目标模块的文件级热点与共现簇，供 `evolve` skill 识别行为拆分接缝（ADR-048）。

### FLOW-25 新工程环境只读诊断
- Covers: FR-077
- Steps: MOD-01 -> IF-079, MOD-02 -> IF-009, MOD-02 -> IF-062, MOD-02 -> IF-021

执行 harness doctor [--json] 时，cli 调用 app.Doctor（IF-079）：app 加载配置与快照（IF-009）、按各声明语言取合并后的工具设置（IF-062）并校验工具链可执行性、核验 Git 仓库与本地钩子及 `start`/`smoke` 状态，并经 IF-021 比对代理钩子一致性，输出只读诊断报告，供 `init` skill 引导环境就绪验收（ADR-048）。

### FLOW-26 需求与架构驱动的无用代码候选审计
- Covers: FR-078
- Steps: MOD-01 -> IF-080, MOD-19 -> IF-009, MOD-19 -> IF-035, MOD-19 -> IF-046

执行 harness prune [--format md|json] 时，cli 调用 metrics.Prune（IF-080）：metrics 加载含源码快照（IF-009），结合语言源码分析器（IF-035）与依赖清单解析器（IF-046），零外部依赖地扫描 7 类无用代码与冗余依赖候选并输出确定性只读清单，供 `prune` skill 经人确认后走合规变更与小切片清理（ADR-048）。

### FLOW-27 现有工程存量扫描与基线棘轮
- Covers: FR-079
- Steps: MOD-01 -> IF-082, MOD-02 -> IF-009, MOD-02 -> IF-012, MOD-02 -> IF-081, MOD-01 -> IF-022, MOD-05 -> IF-081, MOD-02 -> IF-017

老工程迁移时，cli 调用 app.MigrateScan（IF-082）加载快照（IF-009）并运行原始规则集（IF-012），对照白名单（IF-081）只读输出存量可冻结噪音与红线统计；人在终端执行基线冻结或单向收缩后，IF-081 确定性写入 .harness/baseline.json。日常执行 `harness check`（IF-022）时，app 在返回前过滤命中的白名单旧债（落在当前 `git diff` 变更行号内或属红线规则的违规绝不豁免），同时内置规则 `base.01`（经 IF-081）校验相对 `HEAD` 不得无有效已批准 ADR 新增指纹；门禁判定（IF-017）将 .harness/baseline.json 列为受保护文件并禁止代理直接写入或冻结基线（ADR-049）。

### FLOW-28 产品模式与离线规格包跨仓同步
- Covers: FR-080
- Steps: MOD-01 -> IF-026, MOD-02 -> IF-020, MOD-01 -> IF-083, MOD-02 -> IF-009, MOD-02 -> IF-029, MOD-02 -> IF-006

产品经理执行 `harness init --mode product`（IF-026 → IF-020）生成轻量产品工作区，完成需求与 UI 澄清批准后调用 app.ExportSpec（IF-083）：校验产品层规则通过且无 `Open` 待澄清项后导出 PRD/UI 产物与确定性清单 spec-manifest.json（含文件 SHA-256 与产品层已批准单位）。研发代码仓调用 app.SyncSpec（IF-083）核验完整性并同步文件，经 IF-029 与 IF-006 将上游产品层批准（附 `source` 出处）合并入本地锁文件，同时保留本地工程层批准并利用 `upstream` 哈希图精准失效受改动需求波及的下游设计与任务（ADR-049）。

### FLOW-29 多仓契约导出与跨仓工作区协调
- Covers: FR-081
- Steps: MOD-01 -> IF-084, MOD-02 -> IF-009, MOD-02 -> IF-006, MOD-01 -> IF-022, MOD-02 -> IF-012, MOD-05 -> IF-006

提供方仓调用 app.ExportContracts（IF-084）经 IF-009 读取 Active 接口/事件快照与 `HEAD` 哈希，确定性写出离线契约包 harness-contracts.json；消费方配置 `upstreamContracts` 后调用 app.SyncContracts（IF-084）将上游快照锁入本地锁文件 `contracts` 段（IF-006）并报告 `Breaking` 差异。日常 `harness check`（IF-022 → IF-012）通过内置规则 `ctr.01` 100% 离线查本地锁文件（IF-006）验证 `<alias>:IF-n`、`<alias>:EVT-n` 引用；顶层工作区存在 harness.work.json 时，cli 调用 IF-084 的只读追溯与兼容检查汇总跨仓覆盖矩阵并识别提供方/消费方契约漂移（ADR-049）。

### FLOW-30 全量拓扑引导批准与全局试算预检
- Covers: FR-082
- Steps: MOD-01 -> IF-086, MOD-02 -> IF-009, MOD-02 -> IF-085, MOD-15 -> IF-072, MOD-02 -> IF-014, MOD-02 -> IF-036, MOD-02 -> IF-012, MOD-02 -> IF-018, MOD-02 -> IF-006, MOD-02 -> IF-074

无参执行 `harness preflight [--by-unit] [--json]` 或 `harness approve --dry-run` 时，cli 调用 app.PreflightAll（IF-086）：加载快照（IF-009）、经 approval.Plan（IF-085）执行全量待批扫描与全局 Kahn 拓扑分批（含成环检测与批次 8 位校验码 IF-072），并将全部待批队列写入临时锁快照试算全部批准前规则（IF-014、IF-036、IF-012），消除顺序假阳性后一次性输出有序批次与真实阻断违规。无参执行 `harness approve --no-view`（或浏览器回退终端模式）时，cli 调用 app.ApproveGuided（IF-086）：通过全量预检后逐批提示 `y`/`s`/`q`，每批落盘前经 IF-018 等待活跃代理命令并经 IF-006/IF-074 即时写入锁文件 v3 与正文快照，跳过某上游批次时自动级联跳过下游依赖批次（ADR-050）。

### FLOW-31 回环 PIN 顺序确认与批准完成自动唤醒
- Covers: FR-083
- Steps: MOD-01 -> IF-068, MOD-01 -> IF-086, MOD-01 -> IF-087, MOD-24 -> IF-009, MOD-24 -> IF-072, MOD-01 -> IF-044, MOD-01 -> IF-061

执行 `harness preview` 时，cli 在交互终端且非无头环境下默认将 `Open` 置真（`--no-open` 可关闭）后调用 IF-068 生成并打开离线评审页。交互终端执行无参 `harness approve`（默认不传 `--no-view`）时，cli 先经 IF-086（`NewGuidedSession`）完成全量预检并构造有状态批次控制器，再经 DIP 注入 `MOD-24` 的 IF-087（`ServeApproval`）：仅监听本机 `127.0.0.1` 随机端口，内存生成 256 位随机令牌与 4 位终端一次性 PIN（5 次错锁、15 分钟空闲退出），通过 URL fragment 打开浏览器；人输入 PIN 解锁后按序逐批提交带当前 `BatchDigest`（IF-072）的确认请求，每批由控制器现场复检并落盘锁文件。批准会话结束后，cli 调用 IF-044 追加 `approve_complete` 事件，若剩余待批清零且配置了 `onApproveComplete` 则经 IF-061 执行完成钩子（失败仅告警不回滚）；后台运行中的只读命令 harness wait-approve（经 IF-086 `WaitApprove`）检测到全部待批清零后立即退出码 0 并输出可开工任务与下一步建议 skill，自动唤醒代理继续工作（ADR-050）。

### FLOW-32 项目平滑升级与托管资产四态协调
- Covers: FR-089
- Steps: MOD-01 -> IF-092, MOD-02 -> IF-090, MOD-09 -> IF-089, MOD-02 -> IF-091, MOD-13 -> IF-088, MOD-02 -> IF-028, MOD-02 -> IF-006, MOD-02 -> IF-074, MOD-02 -> IF-088, MOD-11 -> IF-090

用户升级本机二进制后执行 harness upgrade（支持 `--dry-run`/`--diff`/`--json`/`--force-managed`/`--allow-dirty`/`--hooks-only`/`--rollback`）时，cli 调用 app.Upgrade（IF-092）：先经 workspace.CheckVersionCompat（IF-090 → IF-089）验证当前二进制不低于项目 .harness/manifest.json 声明的 `minHarnessVersion` 与 `schemaVersion`（旧二进制立即 Fail-Closed）；再经 scaffold.PlanManaged（IF-091 → IF-088）离线计算托管资产四态动作（CREATE / UPDATE / SYNC / CONFLICT / PRUNE / ORPHAN）与冷启动推断，绝不覆写用户脚手架文件；落盘前经 approval.Evaluate（IF-028）记录既有批准基线并将受影响旧文件备份至 .harness/backups/<timestamp>/，存在冲突且未传 `--force-managed` 时写出旁路参考文件并中止覆盖；随后原子替换托管文件、经 IF-006/IF-074 幂等迁移锁文件至 v3 并同步 `.harness/.gitignore`，经 IF-088 写出最新升级清单；落盘后复核审批不变量确认零新增 `Stale` 单位，任一步骤失败则自动全量回滚。同时，日常门禁（MOD-11）经 IF-090 拦截旧二进制版本漂移，保护 .harness/manifest.json 不被 AI 代理篡改，并仅放行只读的 harness upgrade --dry-run（ADR-054）。

### FLOW-33 代理 Hook 键控合并与离线三方合并
- Covers: FR-090
- Steps: MOD-01 -> IF-092, MOD-02 -> IF-091, MOD-13 -> IF-093, MOD-13 -> IF-007, MOD-13 -> IF-094, MOD-13 -> IF-088, MOD-02 -> IF-088, MOD-01 -> IF-022, MOD-02 -> IF-012

执行 `harness upgrade`（默认 `--conflict=merge`，可显式指定 `--conflict=sidecar`）时，cli 调用 app.Upgrade（IF-092）进入 scaffold.PlanManaged（IF-091）：
1. 对已启用编程代理的 hook 配置文件（`.claude/settings.json`、.codex/hooks.json、`.agents/hooks.json`），经 adapter.MergeHookConfig（IF-093）结合清单登记的 `ownedHooks` 执行键控 JSON 合并，仅原地更新、新增或清理 harness 拥有的 hook 条目，完整保留用户自定义顶层字段与其他工具 hook 及顺序，并在清单（IF-088）记为 `tier: "merged"` 与最新 `ownedHooks`。
2. 对发生双方修改冲突的常规托管资产，在 `--conflict=merge` 且未设 `--force-managed` 时，经 vcs.Repo（IF-007 `FileAt`）从本地 Git 对象库按 `lastUpgradeCommit`（必要时在 `lastUpgradeCommit..HEAD` 按基线哈希精确匹配）离线取回基线原文，再调用 scaffold.Merge3（IF-094）执行纯 Go 逐行三方合并：无行级重叠冲突时标为 `merge` 自动保留双方改动；存在行级重叠冲突、浅克隆缺失基线对象或显式 `--conflict=sidecar` 时不破坏原文件，回退写出 `.harness-new` 旁路参考文件与冲突行区段提示。
3. 日常 `harness check`（IF-022 → IF-012）触发 `cfg.02` 与 `harness doctor` 时，对代理 hook 配置文件经 IF-093（`VerifyHookConfig`）执行切片语义校验，放行用户自定义顶层字段与额外 hook，但任一 harness 门禁 hook 缺失或被降级篡改时立即拦截并报告具体事件（ADR-055）。

### FLOW-34 新二进制温和提示、规范升级提交与历史夹具回归
- Covers: FR-091
- Steps: MOD-11 -> IF-090, MOD-01 -> IF-079, MOD-02 -> IF-090, MOD-01 -> IF-092, MOD-02 -> IF-091, MOD-02 -> IF-014, MOD-02 -> IF-012

1. **新二进制温和提示（`B > P`）**：代理触发 `SessionStart`（MOD-11）或开发者运行 `harness doctor`（MOD-01 → IF-079）时，均调用 workspace.UpgradeHint（IF-090）比较当前二进制版本与项目 .harness/manifest.json 记录的 `harnessVersion`：当本机严格高于项目且兼容时输出单行版本差异与 `harness upgrade --dry-run` 引导（非阻断、`doctor` 标为 `warn`）；版本一致时零冗余提示。
2. **规范独立升级提交（`harness upgrade --commit`）**：开发者在干净 Git 工作区运行 `harness upgrade --commit` 时，cli 调用 app.Upgrade（IF-092 → IF-091）：若工作区存在无关未提交改动直接拒绝；若升级无实质变更则不创建空提交；升级落盘与审批不变量后检均通过后，仅暂存本次升级涉及的入库文件，生成带 `Upgrade: <目标版本>` 尾注的独立提交并经真实 `pre-commit` 与 `commit-msg` 钩子校验（内置规则 `commit.01` 经 IF-014/IF-012 严格核验该提交仅含升级托管与状态文件）；任一后检或提交钩子失败立即自动回滚并保持原提交历史不变。
3. **历史版本回归夹具**：测试套件加载仓库内置的多个历史版本项目夹具（含无清单 v2 锁文件、v0.22 标准模式与 `--mode product` 产品模式工作区等），自动执行 `harness upgrade` 并验证零新增失效批准单位、托管资产与清单对齐、`harness check`（退出码 0）与 `harness doctor` 全部通过且无跨模式资产误写（ADR-056）。

### FLOW-35 任务依赖从规划到逐提交复核
- Covers: FR-092
- Steps: MOD-01 -> IF-086, MOD-02 -> IF-028, MOD-15 -> IF-095, MOD-01 -> IF-025, MOD-02 -> IF-017, MOD-11 -> IF-095, MOD-01 -> IF-022, MOD-02 -> IF-012, MOD-05 -> IF-007, MOD-05 -> IF-095

1. 规划时 task.01 只拒绝缺失引用与环。SessionStart 和只读等待共用 Summarize，先检查批准链与待澄清项，再应用 IF-095。一次请求只构建一份依赖图和完成集合。
2. gate.write 在转入 InProgress 前按拟写入的任务图判断，在源码写入前按当前图复查。task.07 同样检查进行中及新标 Done 的任务。对未提交的状态变化同时检查当前值与 HEAD，不能仅凭前置在工作区改成 Done 就放行。
3. commit.06 按 FLOW-39 先复核归档增量，对 Task 尾注使用提交后的依赖图和父版本的完成集合。本地分别取暂存区和 HEAD，范围检查逐个取被检提交和第一父提交。通过 IF-007 读取对应版本的活跃任务与归档，禁止用当前工作区补齐历史缺口。Change 规划提交保持原语义。错误输出包含任务、依赖路径、状态和所在提交。

### FLOW-36 集成测试运行、报告绑定与验收
- Covers: FR-093
- Steps: MOD-01 -> IF-020, MOD-13 -> IF-062, MOD-01 -> IF-038, MOD-02 -> IF-097, MOD-16 -> IF-096, MOD-16 -> IF-061, MOD-16 -> IF-096, MOD-16 -> IF-008, MOD-01 -> IF-022, MOD-02 -> IF-009, MOD-09 -> IF-096, MOD-09 -> IF-008, MOD-02 -> IF-014, MOD-02 -> IF-012

1. 本地与生成的 CI 从项目根执行 `harness check integration`，多语言分片传 `--lang <语言>`。IF-038 把 integration 分派到 IF-097，首次加载不解析旧报告。语言包无测试命令时明确提示配置 tools 下该语言的 test 和报告位置。产品模式无此步骤。
2. 执行前将本语言旧记录置为未完成。仅隔离已确认属于本语言的报告输出，保留可找回的原件。执行后只接收空输出位置本次产生的文件，其他已有文件不得补录。多语言路径冲突、越出仓库或无法确定归属时停止并列出路径。每个分片先检查自己的结果，全部语言用例覆盖留到汇总。
3. 按语言在 .harness/reports/ 下写独立的 integration-<语言>.json。记录版本、语言、相对工作目录、命令摘要、退出码、IF-096 三项摘要及按相对路径排序的报告摘要列表。写同目录临时文件再替换。未完成标记或失败记录不能证明成功。多语言 CI 同时传递报告和记录，汇总只读复核。
4. test.02 与 task.08 需要证据时共用同一组逐文件诊断。任何缺证、旧输入、报告缺失或被替换均拒绝，输出具体原因及重跑命令。通过后仍按原测试名、用例、失败、跳过及计划中规则判断。test.03 保留报告中的实际失败。纯文档预检不启动测试。

### FLOW-37 人工确认后的并发复核与成对写入
- Covers: FR-094
- Steps: MOD-01 -> IF-024, MOD-01 -> IF-086, MOD-01 -> IF-087, MOD-02 -> IF-098, MOD-06 -> IF-006, MOD-06 -> IF-074, MOD-02 -> IF-009, MOD-02 -> IF-072, MOD-02 -> IF-028, MOD-02 -> IF-018, MOD-02 -> IF-029, MOD-01 -> IF-044

1. 指定目标及级联走 IF-024，终端引导及回环审批走 IF-086。阅读差异、PIN 解锁和确认均在写入临界区外。保留所见单位、内容、上游哈希与批准基线。
2. 两条路径进入同一 IF-098 回调。从最新主锁与正文重建当前批次，复核原始集合、完整内容哈希、上游和批准前规则。独立批次合并到最新状态，禁止整份写回确认前的锁。已由别人完成的相同批准不重复记数。目标、上游或原差异基线冲突时要求重新预检，不替人扩大批次。
3. 写入前复查活动命令，等待时退出临界区。仅在持久化成功后推进队列、更新批准数并沿用 IF-044 事件。异常退出时按 ADR-057 处理，失败不触发完成钩子。

### FLOW-38 只读等待跨命令前后事件
- Covers: FR-095
- Steps: MOD-01 -> IF-019, MOD-01 -> IF-025, MOD-02 -> IF-017, MOD-02 -> IF-018, MOD-01 -> IF-086, MOD-01 -> IF-024, MOD-01 -> IF-087, MOD-01 -> IF-019, MOD-01 -> IF-025

1. 适配器将前置、成功和失败事件归一到原始命令。app.Gate 在 IF-017 放行后按 FLOW-42 核实等待身份后决定是否跳过 IF-018 的 Before，后置两个出口按原调用归属决定是否跳过 After。只读等待不读写其他命令的快照。未携带命令的事件不得据此删除会话快照。
2. 等待进程读取批准队列，人在独立终端或回环页确认。即使宿主延后发送命令后事件，批准也能完成，等待进程返回最新 ready。超时保留未批准编号且不写锁。
3. 仅接受可确认为当前 Harness 的单个简单命令、字面参数与合法的等待选项。禁止仅凭可执行文件名或字符串前缀认定只读。动态展开、重定向、管道、串联或无法确认的命令按 FLOW-03 处理，原有人工专属操作限制始终生效。

### FLOW-39 工作区、暂存区和历史归档的依赖取证
- Covers: FR-096
- Steps: MOD-01 -> IF-025, MOD-02 -> IF-009, MOD-09 -> IF-007, MOD-02 -> IF-017, MOD-11 -> IF-095, MOD-01 -> IF-086, MOD-02 -> IF-028, MOD-15 -> IF-095, MOD-01 -> IF-022, MOD-02 -> IF-012, MOD-02 -> IF-014, MOD-05 -> IF-007, MOD-05 -> IF-095

1. SessionStart、等待摘要、写门禁、task.07 和提交规则共用两份按任务编号索引的事实。候选分别取工作区、暂存区或提交树，基准分别取 HEAD、HEAD 或第一父树。每份独立枚举活跃与归档文件，保留状态、Depends 和文件位置。
2. 先查重复、缺失和新增归档。候选中归档而基准未完成的任务必须报错，即使已从活跃文件删除或没有 Task 尾注。继续列出该任务前置的阻断路径。只移动历史完成项不触发开工或重批。
3. 无锁与 v1 同样查新 Done。读取失败给出版本、路径与重试办法，摘要隐藏受影响项。确认非 Git 时仅用工作区依赖图。普通规划仍允许未完成前置。

### FLOW-40 隔离运行与逐文件验收
- Covers: FR-097, FR-100
- Steps: MOD-01 -> IF-038, MOD-02 -> IF-097, MOD-16 -> IF-062, MOD-09 -> IF-034, MOD-16 -> IF-096, MOD-16 -> IF-061, MOD-16 -> IF-096, MOD-16 -> IF-008, MOD-01 -> IF-022, MOD-02 -> IF-009, MOD-09 -> IF-096, MOD-09 -> IF-008, MOD-02 -> IF-014, MOD-02 -> IF-012

1. 以真实工作区与语言为键获取操作系统跨进程锁，冲突直接报忙。重新加载当前命令、工作目录、输入与输出计划。重跑使用独立 runId，先使旧成功记录失效，全部路径校验通过才能隔离旧报告。不同语言的输出不得重叠。
2. 运行期间独占本语言输出，子进程终止并回收后才能接受新文件。中断时若无法确认旧进程已退出，不复用其输出位置。空输出、外来结果、非零退出或输入漂移保留失败状态并打印找回路径。
3. 在锁内重算摘要，对同一份字节执行结构检查、计算报告摘要，最后原子替换该语言记录。再次验收从磁盘复算，失效时 test.02 与 task.08 指出文件与重跑命令。移除语言时单独取得其锁并隔离可确认的受管旧记录，无需同时持有两把语言锁。

### FLOW-41 批准、维护写入和命令快照的串行边界
- Covers: FR-098
- Steps: MOD-01 -> IF-049, MOD-02 -> IF-047, MOD-16 -> IF-098, MOD-01 -> IF-023, MOD-01 -> IF-075, MOD-01 -> IF-083, MOD-01 -> IF-084, MOD-01 -> IF-092, MOD-02 -> IF-098, MOD-01 -> IF-025, MOD-02 -> IF-098, MOD-02 -> IF-018, MOD-01 -> IF-024, MOD-01 -> IF-086, MOD-02 -> IF-098, MOD-02 -> IF-018, MOD-06 -> IF-006, MOD-06 -> IF-074

1. 各写入入口独立进入同一协议。人工交互、网络查询和升级准备在互斥外完成。已授权的写入命令若遇中断日志，先在互斥内恢复，释放后重建预检。普通读者不得启动恢复。
2. 持有互斥后，从最新版本校验操作依赖的旧值，应用字段级变更。记录批次、原始文件摘要及备份，按 ADR-057 发布并核验。归档与升级失败时只回滚本次拥有且仍匹配的变更，未知状态停止并保留现场。
3. 命令先登记时人工批准退出互斥再等待。批准先开始时从最后一次活动检查到发布完成保持互斥，新命令随后只能快照新版本。命令后持同一互斥核对归属和版本，防止撤销其他已提交更新。

### FLOW-42 等待命令的身份与前后事件匹配
- Covers: FR-099
- Steps: MOD-01 -> IF-019, MOD-01 -> IF-025, MOD-02 -> IF-017, MOD-02 -> IF-098, MOD-02 -> IF-018, MOD-01 -> IF-086, MOD-01 -> IF-019, MOD-01 -> IF-025

1. IF-019 归一事件，IF-017 先检查人工专属操作和命令结构，再按执行目录核验程序。独立受信等待直接进入只读轮询，跳过图中快照分支，不依赖延迟的后置事件。
2. 不受信的同名入口走 FLOW-41。后置先匹配原有登记，即使运行期间 PATH、目录或文件变化，也须处理对应普通命令的快照。没有对应登记的等待事件不触发恢复。终端、回环会话批准后均按 FLOW-43 唤醒。

### FLOW-43 一致的批准视图、会话结果和通知
- Covers: FR-101
- Steps: MOD-01 -> IF-073, MOD-01 -> IF-068, MOD-24 -> IF-009, MOD-01 -> IF-086, MOD-02 -> IF-009, MOD-09 -> IF-099, MOD-02 -> IF-029, MOD-02 -> IF-072, MOD-01 -> IF-024, MOD-01 -> IF-087, MOD-02 -> IF-098, MOD-02 -> IF-028, MOD-01 -> IF-044

1. 查询、差异与预览按同一视图计算。忙时丢弃整份视图，预检或预览可直接报忙。等待在首次读取前建立截止时间，每次轮询受剩余时间与取消信号约束，超时报告最近可信待批项或明确说明状态不可读。
2. 确认后按 FLOW-37 重算差异。互斥内对比真实提交前后队列，只有写入成功才返回对应计数和完成通知资格。两个会话各批一部分时，只有使剩余数从正数变为零的提交获得通知资格。
3. CLI 按返回值汇总，保留零新增和部分完成的事件语义。钩子在互斥外至多调用一次，失败记录告警，不回滚或自动重放。等待方以重读的实际队列为准。

### FLOW-44 固定版本检查与分片报告交付
- Covers: FR-102, FR-100, FR-105, FR-106
- Steps: MOD-01 -> IF-026, MOD-02 -> IF-020, MOD-01 -> IF-092, MOD-02 -> IF-091, MOD-13 -> IF-037, MOD-13 -> IF-062, MOD-09 -> IF-034, MOD-01 -> IF-038, MOD-02 -> IF-097, MOD-02 -> IF-030, MOD-02 -> IF-031, MOD-01 -> IF-038, MOD-02 -> IF-097, MOD-16 -> IF-096, MOD-16 -> IF-008, MOD-01 -> IF-022, MOD-02 -> IF-009, MOD-09 -> IF-096, MOD-02 -> IF-014

1. 生成与升级根据目标模板所用命令和证据格式检查版本能力。自举从当前提交构建，产品模式跳过未启用的测试能力检查。旧目标不兼容时列出受限命令及可用版本选择方式。安装工具与执行项目测试分步。
2. 两种 CI 均从独立检出运行 FLOW-40、lint 和 unit。每份作业使用空的语言专属暂存目录，以运行记录列出的相对路径复制原始报告和记录，另取本次明确的 lint、unit 文件。仅上传该目录，禁止递归打包共享报告树。
3. 汇总分别下载至互不重叠的目录，按预期语言集合验证记录、路径、字节摘要及归属。所有项通过后才在干净检出按原路径使用，拒绝重复、缺片或越界。不得先平铺覆盖再验证。单语言保留同样的来源检查。

4. 多语言作业按 AC-106-1 在同一流水线的干净检出还原各语言目录。第二次 IF-038 调用进入 IF-097 所述 Collect 分支，仅检查并还原文件。缺片、编号不符、目标冲突或递归候选不安全时保留原件，提示核对流水线、重新生成分片并换干净检出。成功后另行执行 smoke 和 IF-022 全量检查。
5. 按 AC-105-2 交换两种平台各自的下载顺序，核对路径、字节和验收结果。按 AC-106-2 对照可执行帮助、IF-020 初始化和 IF-091 升级指引。单语言在一个作业中验证，产品模式不执行 integration 或 collect。本地不设置分片变量时无需传输。

### FLOW-45 包装命令的输入与递归报告核对
- Covers: FR-103, FR-105
- Steps: MOD-01 -> IF-038, MOD-02 -> IF-009, MOD-02 -> IF-097, MOD-16 -> IF-062, MOD-16 -> IF-096, MOD-16 -> IF-061, MOD-16 -> IF-096, MOD-16 -> IF-008, MOD-01 -> IF-022, MOD-02 -> IF-009, MOD-09 -> IF-096, MOD-09 -> IF-008, MOD-02 -> IF-014, MOD-02 -> IF-012

1. FLOW-40 锁内按 AC-103-1、AC-103-2 取 cwd、解析包装参数并核对实际输入。执行器使用同一环境与目录。无法确定脚本或声明不匹配时停止，提示核对本语言 integrationInputs 和重新运行 integration。
2. 按 AC-105-1、AC-105-2 枚举全部深度的候选，合并明确的输出目标并验证归属。冲突时不移动任何原件。隔离旧文件并执行，待整个测试树退出后重新加载输入、重新发现输出。运行失败、输入变化、空集合或任一报告不合格时不得发布成功。
3. 再次验收在新进程中仅重算和读取。逐项比较实际文件与记录，缺失、多出、内容变化或失败定位到报告路径。包装脚本变化即使保留原报告也会阻断 test.02、task.08 及全量检查。FLOW-44 对传输文件按还原目标使用相同规则。

### FLOW-46 Windows 集成运行的退出与交接
- Covers: FR-104
- Steps: MOD-01 -> IF-038, MOD-02 -> IF-097, MOD-16 -> IF-096, MOD-16 -> IF-061, MOD-16 -> IF-096, MOD-16 -> IF-008

1. AC-104-1 在 FLOW-40 锁内登记本轮、创建专用作业并受控启动 IF-061 构造的命令。关联失败不得放行命令。父进程先退出时保存真实退出结果，尚有子孙进程就不能交还输出或宣布成功。父进程退出 7 即使留下通过报告也失败。
2. AC-104-2 中断或等待失败时停止发布。仅允许回收本次作业成员。不能确认安全时保留活动标记和备份，再次取得文件锁仍须验证标记，冲突返回忙。无法核实身份时提示人工核查或换独立检出，不按 PID 猜测进程归属。
3. 确认旧树已退出后，在互斥下核对标记仍属旧轮才解除占用。新轮重新隔离残留并使用新 runId。用同步信号控制孙进程延迟写入，另起 CLI 空跑，验证迟到报告不能通过第二轮。非 Windows 保留原有进程组行为。

### FLOW-47 实际脚本、跨语言输入与报告路径预检
- Covers: FR-107, FR-108, FR-109, FR-111, FR-114, FR-115
- Steps: MOD-01 -> IF-038, MOD-02 -> IF-009, MOD-02 -> IF-097, MOD-16 -> IF-062, MOD-16 -> IF-096, MOD-16 -> IF-061, MOD-16 -> IF-096, MOD-16 -> IF-008, MOD-01 -> IF-022, MOD-02 -> IF-009, MOD-09 -> IF-096, MOD-02 -> IF-014, MOD-02 -> IF-012

1. 延续 FLOW-45，在锁内先使旧成功记录失效。AC-107-1、AC-107-2、AC-111-1、AC-114-2、AC-114-3 从工作目录、解释器语法（含 Bash 无参长选项与 Python `-W...` 警告参数）、只读变量状态、未加引号展开及输入文件描述符重定向确定实际脚本，并以 `scripts-v2` 摘要域隔离跨版本证据（AC-114-1）。
2. AC-108-1、AC-108-2、AC-115-1 按实际访问顺序验证普通与 `>|` 强制覆盖重定向路径，拒绝缺失目录前缀被后续 `..` 折叠消去。AC-109-1、AC-115-2 在同一快照按卷大小写等价语义建立所有启用语言的输入与资源归属，同时覆盖已存在文件和落入 `testdata`/`go:embed` 范围的新建未来输出。任一冲突或越界整组返回错误，不移动、不启动。
3. 预检通过后仅隔离本语言旧输出，按 FLOW-48 确认退出后再次加载并比较输入及对象。对执行中变化、缺失、空跑或报告失败保留找回位置。新的成功记录只覆盖本轮实际结果。
4. AC-107-3、AC-111-2、AC-114-1、AC-115-3 在 FLOW-44 的暂存和汇总中以还原目标重做核对，对全部目标、祖先目录与内部记录完成文件—父目录冲突预检后才排他写入，末片冲突保持零写入。只读验收重算相同事实，禁止补写记录、启动工具或将失败降为告警。

### FLOW-48 共享检出的旧运行身份核查
- Covers: FR-110, FR-116
- Steps: MOD-01 -> IF-038, MOD-02 -> IF-009, MOD-02 -> IF-097, MOD-16 -> IF-096, MOD-16 -> IF-061, MOD-16 -> IF-096, MOD-16 -> IF-008

1. AC-110-1 在 FLOW-46 的同语言锁内读取活动标记与未完成记录。先比较工作区、语言、运行编号、执行环境和进程树标识，再查询对应的系统对象。身份未知、标记部分写入或无法验证时保留现场，提示核查或换独立检出。
2. 确认安全后在锁内再次比较标记再清理。新一轮先保存身份和启动状态，创建受控进程后补齐树标识。关联失败、等待失败与状态查询失败走各自独立分支（AC-116-1），关联失败不能启动测试代码，等待失败不能发布。中断后释放文件锁不构成已退出证明。
3. AC-110-2、AC-116-1 的验证以独立完成信号证明旧叶进程已完成写入或旧进程树已退出，严禁释放旧叶后未经同步直接空跑放行。旧叶与恢复轮使用不同报告内容，故意混入旧结果时断言必须失败。同快照集成测试通过受控共享构建复用二进制，使默认入口在 10 分钟预算内完成（AC-116-2）。
4. 单列原生 Windows、WSL 共享检出、其他主机或命名空间模拟和交叉编译结果。模拟覆盖失败分支，不能替代原生实测。原生环境不可用时保持验收阻断。

### FLOW-49 旧项目升级与分片指引核对
- Covers: FR-112, FR-118
- Steps: MOD-01 -> IF-026, MOD-02 -> IF-020, MOD-01 -> IF-092, MOD-02 -> IF-090, MOD-02 -> IF-091, MOD-02 -> IF-010, MOD-02 -> IF-028, MOD-02 -> IF-098, MOD-02 -> IF-014, MOD-02 -> IF-012, MOD-01 -> IF-038, MOD-02 -> IF-097, MOD-16 -> IF-096, MOD-01 -> IF-022

1. AC-112-2 用旧版初始化并保存项目、批准和原始文档。按 FLOW-34 经 IF-090、IF-091、IF-010 对照只读预演与正式升级。受管技能走现有三方合并与回退，自定义语言文档仅提示路径、差异主题和通过语义自检的新版技能位置（冲突未覆盖时指向旁路参考文件）。多语言项目依提示按 FLOW-44 运行，单语言、产品模式各按自身步骤核对。
2. AC-112-1、AC-118-1 用真实命令探测参数、工具调用与还原效果，按来源提取检查种类、参数允许与禁止关系、`HARNESS_SHARD_ID` 与 `HARNESS_SHARD_ROOT` 角色绑定、是否重跑测试、分片产出至 `check collect`/`check smoke`/`check` 的先后偏序，以及正文与示例一致性。任一单处反转、变量互换、步骤倒置或自相矛盾均定位具体来源文件与主题，同时接受等义改写。

### FLOW-50 门禁拒绝的逐项复核
- Covers: FR-113, FR-117, FR-118
- Steps: MOD-01 -> IF-019, MOD-01 -> IF-025, MOD-02 -> IF-009, MOD-02 -> IF-017, MOD-11 -> IF-095, MOD-11 -> IF-028, MOD-01 -> IF-044, MOD-01 -> IF-022, MOD-02 -> IF-009, MOD-02 -> IF-014, MOD-05 -> IF-063, MOD-02 -> IF-012, MOD-04 -> IF-011, MOD-01 -> IF-044, MOD-01 -> IF-045, MOD-19 -> IF-044

1. AC-113-1、AC-117-1 复用 FLOW-02 的写入/命令判定或 FLOW-01 的规则执行。门禁拒绝在 MOD-11 内部以私有 `denialDetail` 记录原因、任务、范围匹配和批准结果，仅在静态确认为仓库路径时填入 `Target`（BSD `sed` 替换脚本等非路径参数保持目标未知）。检查拒绝在 `lint.01` 经 IF-063 逐份保留各损坏/缺失/过期分语言报告的实际路径与原因（AC-117-2），在 `task.08` 区分直接缺项与联动阻断。
2. MOD-01 仅提取已核实字段构造 `metrics.Denial`，MOD-19 按 formats.md 第 12 节追加日志，写入、流式读取与 10 MB 轮转共享一致的大行容量上限以容纳 10,000+ 路径事件（AC-117-3）。告警和放行不生成拒绝明细。
3. 按 FLOW-15 读取新旧事件（含轮转日志），单次拒绝恒计为 1 次事件，逐项复核时不推断历史记录缺失的关系。读取新任务状态不能改变历史原因。

### FLOW-51 底座能力等价精简与契约快照校验
- Covers: FR-119
- Steps: MOD-01 -> IF-039, MOD-02 -> IF-009, MOD-09 -> IF-001, MOD-09 -> IF-002, MOD-09 -> IF-005, MOD-09 -> IF-006, MOD-09 -> IF-007, MOD-09 -> IF-035, MOD-09 -> IF-037, MOD-09 -> IF-089, MOD-01 -> IF-057, MOD-02 -> IF-053, MOD-02 -> IF-054, MOD-02 -> IF-055, MOD-02 -> IF-056, MOD-01 -> IF-049, MOD-01 -> IF-051, MOD-02 -> IF-047, MOD-01 -> IF-022, MOD-02 -> IF-036, MOD-17 -> IF-050, MOD-17 -> IF-061, MOD-02 -> IF-014, MOD-02 -> IF-012

1. 按 AC-119-1 对产物模型（MOD-03）、锁与批准事务（MOD-06）、Git 与版本及 shell（MOD-07、MOD-18、MOD-23）、设计 token 解析与格式输出（MOD-21、MOD-22）、自定义规则（MOD-17）及依赖审计（MOD-20）按任务范围与 400 行提交上限分批合入等价精简实现。
2. 每次切片经 IF-039 核对接口快照无未登记签名漂移，经 IF-009、IF-057、IF-049 与 IF-022 验证锁文件同态字节确定性、token 生成与扫描、自定义规则加载执行、跨平台构建及核心模块覆盖率阈值不退化。

### FLOW-52 同语言跨平台集成测试证据分片与汇总
- Covers: FR-120
- Steps: MOD-01 -> IF-026, MOD-02 -> IF-020, MOD-13 -> IF-062, MOD-01 -> IF-038, MOD-02 -> IF-009, MOD-02 -> IF-097, MOD-16 -> IF-096, MOD-16 -> IF-062, MOD-16 -> IF-061, MOD-16 -> IF-008, MOD-01 -> IF-022, MOD-02 -> IF-014, MOD-02 -> IF-012

1. 配置 `platformTests` 的项目经 IF-020 与 IF-021 生成并核验跨平台分片 CI 模板：主语言作业执行集成、lint、unit 并上传主分片，平台补充作业按目标操作系统仅执行 `--platform` 集成测试并上传平台补充分片，汇总作业待全部作业完成后收集还原。
2. 主平台运行 `harness check integration --lang <语言>` 生成主运行记录与报告；目标补充平台运行 `harness check integration --lang <语言> --platform <平台>`，MOD-01 校验参数并经 IF-038 调用 MOD-16 `IntegrationPlatform`。
3. MOD-16 校验平台标识合法且等于 `runtime.GOOS`，经 IF-096 绑定同一语言的当前源码、测试、配置输入摘要及该平台的 `platformTests` 命令摘要，在独立平台锁内仅隔离本平台旧报告并通过 IF-061 运行平台命令，经 IF-008 核验本轮报告后发布 `.harness/reports/integration-<语言>--<平台>.json`（互不覆盖主平台报告）。
4. 启用 `HARNESS_SHARD_ID` 时，平台补充运行暂存至独立分片目录并写入带 `Platform` 字段的 `integration.manifest`；在干净检出调用 `harness check collect` 时，MOD-16 一次性校验主分片与全部平台补充分片的流水线标识、跨片唯一 `RunID`、输入摘要与目标/祖先无冲突后原子还原。
5. MOD-01 经 IF-022 执行只读全量检查，MOD-09 同时验证并加载全部主记录与平台补充记录至 `Snapshot.Tests`，MOD-05 的 `test.02` 与 `task.08` 按用例合并多平台通过结果（任一平台失败或全部平台跳过仍阻断）。
