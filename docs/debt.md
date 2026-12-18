# 技术债清单

- Status: Draft
- Updated: 2026-12-14

每项格式见 `docs/architecture/formats.md` 第 3 节：`### DEBT-nnn 标题`，字段 Status（Open / Resolved）、Module。

## 技术债

### DEBT-001 Go 模块路径暂为 harness
- Status: Resolved
- Module: MOD-01

仓库还没有远程地址，`go.mod` 的模块路径暂用 `harness`。T-027 发布前改为仓库地址，否则 `go install` 不可用。CI 模板的安装步骤同样使用这个路径（`internal/scaffold/scaffold.go` 的 modulePath），需一并修改。

已解决（fd3898e）：模块路径改为 `github.com/donkeydluffy/harness`，modulePath 与本仓库 CI 配置一并修改。

### DEBT-002 解析诊断未被任何规则报告
- Status: Resolved
- Module: MOD-05

`workspace.Snapshot.Diags`（代码块未闭合、用例不在验收标准下、用例编号重复）目前没有规则输出，问题会被静默忽略。T-003 起 prd.07 报告用例相关诊断，T-005 起 arch.01 报告架构文档的诊断。adr.01（T-007）、debt.01（T-009）、task.01（T-011）已报告各自文件的诊断。仍未报告的：PRD 中与用例无关的诊断（如代码块未闭合、实体编号重复），以及 `docs/progress.md` 的诊断。

已解决（c780404，T-032）：`diagOwner` 统一判定每条诊断由哪条规则报告，其余诊断（PRD 中未结束的代码块、跨文件重复的编号、进度文件等）由 doc.01 报告；测试确认每条诊断恰好被一条规则报告且归属正确。

### DEBT-003 task.08 自行维护全量检查的排除列表
- Status: Resolved
- Module: MOD-05

`engine.FullCheck` 定义了"全量检查"不含的覆盖类规则（test.02、arch.05），会话结束检查与会话开始注入使用它；task.08 仍在 task_08.go 中重复列出这两条规则。T-018 的模块范围不含 MOD-05，没有一并修改。以后修改 task.08 的任务应改为调用 `engine.FullCheck("task.08")`，避免两处列表不一致。

已解决（c780404，T-032）：task.08 改为调用 `engine.FullCheck("task.08")`。

### DEBT-004 找不到 harness 二进制时 hook 失败放行
- Status: Resolved
- Module: MOD-12

`harness init` 生成的 hook 命令是裸 `harness`，依赖 Claude Code 进程的 PATH。T-026 启用后，PATH 里没有 `~/go/bin` 的那段时间，hook 以退出码 127 失败，Claude Code 把它当作非阻止错误，写操作没有经过门禁。应让 PreToolUse 在找不到二进制时拒绝写操作（例如 hook 命令外包一层 `command -v harness || 输出拒绝`），并在 SessionStart 提示安装。

已解决（T-030）：hook 命令先用 `command -v` 确认 harness 可执行；找不到时 PreToolUse 拒绝、SessionStart 注入说明，PostToolUse 与 Stop 不阻止。

### DEBT-005 harness init 不忽略门禁运行时目录
- Status: Resolved
- Module: MOD-13

门禁在 `.harness/snap/`、`.harness/session/` 下保存快照和会话计数，属于运行时状态，不应提交；`harness init` 没有把它们加进 `.gitignore`，本仓库目前只能靠提交时不加这两个目录。应由 init 写入（或追加）`.gitignore` 条目，并把 `.gitignore` 的这部分计入生成文件。

已解决（T-033）：init 写入 `.harness/.gitignore`（`snap/`、`session/` 与它自身），不改项目根目录的 `.gitignore`，不需要提交；已有项目重新运行 `harness init` 即补上。

### DEBT-006 secret.entropy 把含大写与数字的长路径误判为密钥
- Status: Resolved
- Module: MOD-11

`internal/gate/security.go` 的 `tokenRe` 包含 `/`，整条绝对路径（如 `/private/tmp/claude-501/-Users-…-Desktop-…/<uuid>/…`）成为一个 token，同时含大小写字母和数字，熵超过 4.3，命令被拒绝。T-027 期间读取 scratchpad 文件的命令因此被拦。修复方向：以 `/`、`./`、`~/` 开头的 token 按路径处理，或按 `/` 分段后再判断熵；需补一条路径不误报、base64 密钥仍命中的用例。

已解决（388f331，T-028）：以 `/`、`./`、`~/` 开头的 token 按路径处理；含多个 `/` 的 base64 密钥仍命中。

### DEBT-007 跨全部模块的机械改动没有合规路径
- Status: Resolved
- Module: MOD-05

task.05 要求文件范围跨模块的任务引用覆盖这些模块的调用流程，task.03 要求范围在关联模块内，commit.03 限制单个提交 400 行。模块路径改名（DEBT-001）这类只改 import 的机械改动跨全部 14 个模块、约 400 行，不对应任何调用流程。T-027 期间由人在终端运行脚本并以 `--no-verify` 提交（fd3898e）。Release 2 应给机械改动一个受约束的通道，例如任务声明 `Kind: mechanical` 时免于 task.05，但提交只能改动 import 路径，由规则校验。

已解决（T-051，FR-050）：任务声明 `Kind: mechanical` 与 `Rewrite: 旧前缀 -> 新前缀` 并引用 ADR 后，免于文件范围、调用流程与提交行数三项约束；提交只能把 import 路径与模块声明行中的旧前缀替换为新前缀（AC-050-3）。

### DEBT-008 失败的非用例测试不被任何规则报告
- Status: Resolved
- Module: MOD-05

test.02 只看用例编号的测试，arch.05 只看扩展点编号的测试；名字含 IF 编号或不含编号的测试失败时，`harness check` 与 task.08 都通过。T-028 提交时 `TestParseRepoArtifacts_IF_001` 失败而检查全部通过。应增加一条规则：测试报告中存在失败的测试时报告（或把它纳入完成定义），并给出失败的测试名。

已解决（c780404，T-032）：test.03 报告测试报告中每个失败的测试，计入全量检查，task.08 与会话结束检查随之失败。

### DEBT-009 门禁不允许代理按 cfg.02 的修复办法重新生成生成文件
- Status: Resolved
- Module: MOD-11

commit.02/commit.03 豁免生成文件（TERM-026），门禁却按源码路径判定 `.github/workflows/harness.yml` 这类不属于任何模块的生成文件，拒绝 `rm` 后再 `harness init`。cfg.02 的修复办法因此只能由人执行（T-027 模板变化后即如此）。应让门禁允许删除生成文件，再由单独的 `harness init` 写回，写回内容由 cfg.02 校验。

已解决（df67d88，T-031）：整条命令只是 `rm` CI 配置（`workspace.RegeneratedFiles`）时放行并保留删除，单独一次 `harness init` 写回的内容保留。hook 配置 `.claude/settings.json` 不在其中，仍只能由人重新生成（AC-025-4）。

### DEBT-010 用户项目的 CI 安装 @latest，与生成文件的 harness 版本可能不一致
- Status: Resolved
- Module: MOD-13

生成的 CI 配置用 `go install …/cmd/harness@latest`，而生成文件来自本地那个版本的模板。harness 发布了改动模板的新版本后，用户项目的 CI 会因 cfg.02 失败，本地却通过；代理缓存还会让 `@latest` 落后于最新提交（T-027 中本仓库的 CI 装到了旧提交）。本仓库已改为从源码构建（`SelfHosted`）；用户项目应把版本固定为生成时的 harness 版本（取自构建信息），升级 harness 后由 cfg.02 提示重新生成。

已解决（T-047，FR-051）：生成的 CI 配置下载生成时所用 harness 版本的发布包并校验 checksums.txt；本地 harness 与 CI 固定的版本不同时，cfg.02 提示重新运行 `harness init`。

### DEBT-011 测试包构建失败不被任何规则报告
- Status: Resolved
- Module: MOD-08

`go test -json` 的包级结果（如测试包编译失败）在解析时被跳过，只保留测试级结果。包编译失败时其中的测试不出现在报告里：引用用例的测试由 test.02 报告为缺失，单元测试则无人报告。应把包级 fail 记为一条失败结果，由 test.03 报告。

已解决（T-034）：包级结果为 fail 而包内没有失败的测试时，解析结果增加一条名为 `testreport.PackageFailure` 的失败记录，由 test.03 报告。

### DEBT-012 门禁按仓库根目录解析命令中的相对路径，不跟随 cd
- Status: Resolved
- Module: MOD-11

`cd internal/x && mkdir -p y` 中的 `y` 被当作仓库根目录下的 `y` 判定。T-032 写规则样本时因此被误拒（改用仓库相对路径后通过）。反方向同样成立：`cd` 到范围外目录后写相对路径，命令前判定会按根目录放行，只能靠命令后比对恢复。应在解析命令时跟踪同一条命令里字面量的 `cd`，无法判定时交给命令后比对。

已解决（T-035）：门禁跟随顺序执行（`;`、`&&`）的顶层字面量 `cd`，之后的相对路径按新目录解析；子 shell、`||`、管道中的 `cd` 以及 `cd -`、无参数或含变量的目标使之后的相对路径无法判定，写入交给命令后比对，递归删除直接拒绝。

### DEBT-013 secret.entropy 把长的驼峰标识符判为密钥
- Status: Resolved
- Module: MOD-11

长度不少于 32、大小写混合且含数字的标识符（如由 Test、Parse、Go、JSON、Package、Failure 与用例编号拼成的测试名）熵超过 4.3，写入测试文件的命令被拒绝；T-034 中把测试名改短才通过，登记本条时原样引用该测试名也被拒绝。真实密钥很少由可读单词拼成：可考虑对按大小写边界能切成多个常见单词的 token 降权，或只对引号内、等号右侧的值计算熵。需补一条长标识符不误报、随机 token 仍命中的用例。

已解决（T-036）：计算熵之前排除由英文单词拼成的标识符（按大小写、数字与 `_` 切段后，短段与数字段少、像单词的段至少 3 个、非缩写段元音占比不低于 30%）。用随机 base62 token 估算，约百万分之十几会被放过；单元测试把上限定为万分之 0.5。

### DEBT-014 secret.entropy 把较长的仓库相对路径判为密钥
- Status: Resolved
- Module: MOD-11

T-028 只豁免以 `/`、`./`、`~/` 开头的路径。`docs/architecture/modules/` 加上大小写混合、含数字的模块文件名，去掉扩展名后长度超过 32，命令被拒绝（2026-11-26 修改架构时遇到，改用通配符绕过）。可考虑：token 含 `/` 且每一段都是标识符形状（T-036 的单词判定）或常见文件名时不按熵判定；随机密钥中的 `/` 两侧多为随机碎片，仍按熵判定。需补长相对路径不误报、含 `/` 的 base64 密钥仍命中的用例。

另一种形式：`=` 也在 token 字符集中，`S=/private/tmp/...` 这样的赋值使 token 以变量名开头而不被视为路径（2026-11-26 预演 Release 2 时遇到，给路径加引号绕过）。

已解决（T-076，AC-025-2）：路径形状的 token 不按熵判定，去掉开头的 `变量名=` 后判断；含 / 的随机 base64 token 仍判为密钥（单元测试 10 万余个随机样本无一放过）。

### DEBT-015 shell 停在子目录时门禁把子目录当作仓库根
- Status: Resolved
- Module: MOD-01

`harness gate` 以进程当前目录为根（`internal/cli/cli.go` 的 `os.Getwd()`），没有使用适配器从 hook 输入的 cwd 向上查找到的项目根。代理的 shell 停在 `docs/architecture` 时，命令前快照建在 docs/architecture 下的 .harness/snap/，判定只加载该目录（没有任务、锁文件），命令后比对也只覆盖该目录（2026-11-26 实际发生）。后果是保护可被绕过：在子目录执行 `echo x > ../harness.lock`，路径被判为仓库外而放行，命令后比对也看不到它。修复：门禁使用项目根判定，并补"在子目录执行写保护文件的命令被拒绝"的回归测试。

已解决（T-039）：适配器在请求中填写项目根与代理的当前目录；`harness gate` 以项目根加载快照、保存命令前快照与会话状态，命令中的相对路径从代理的当前目录解析。回归测试覆盖子目录中经 `../` 写锁文件被拒绝、相对路径按子目录判定范围、快照建在项目根、命令后比对恢复整个仓库的改动。

### DEBT-016 cp 目标含变量时门禁把来源当作写入目标
- Status: Resolved
- Module: MOD-11

`writeTargets` 取 `cp`、`install`、`ln` 的最后一个非空操作数作为目标，而含变量的词被解析为空串后跳过。`cp -R /abs/docs /abs/harness.json "$S"/` 的目标是 `"$S"/`，门禁却把来源 `harness.json` 当作目标，按保护文件拒绝（2026-11-26 遇到）。方向是安全的，但判定错误。修复：最后一个操作数无法静态判定时，目标视为无法判定，交给命令后比对；补"目标含变量时不把来源当目标"的用例。

已解决（T-077，AC-012-2）：`cp`、`install`、`ln` 的目标含变量时视为无法判定，交给命令后比对，不再把来源当作目标。

### DEBT-017 先改设计的接口签名无法批准
- Status: Resolved
- Module: MOD-02

`harness approve IF-n` 对待批准单位运行 if.03，要求设计签名与代码一致；而代码要等任务的批准链有效后才能修改（gate.write、task.07）。先改设计时两边互相等待，只能先回退设计、改代码、再恢复设计（2026-11-27 改 IF-035 时遇到）。修复方向：if.03 比对的是下游的代码，像其他要求下游覆盖的规则一样不参与批准前检查，只由全量检查要求一致；补"设计先改的接口能批准"的用例。
同类问题：InProgress 任务的批准因上游变化失效后，`harness approve T-n` 被 task.07 拒绝（task.07 报的正是这次批准要解决的失效），只能先把任务改回 Todo 再批准。task.07 也不应参与该任务自身的批准前检查。

已解决（T-059）：批准前检查不再运行 if.03 与 task.07，签名与代码的一致、任务批准的有效仍由全量检查要求。IF-024 的单元测试覆盖签名先改的接口与 InProgress 任务的重新批准。

### DEBT-018 已存在的 Git 钩子无法随 harness 升级更新
- Status: Resolved
- Module: MOD-13

`harness init` 不覆盖内容不同的已有文件，`.git/hooks/pre-commit` 也按此跳过；harness 升级后钩子中的规则列表（如 T-058 去掉的 phase）不会更新，只能删掉钩子再运行 init（2026-11-27 遇到）。钩子由 harness 生成、不由人编辑，可考虑让 init 识别自己生成的旧版钩子并替换，或让钩子只调用一个不带规则列表的子命令。

已解决（T-080，AC-013-3）：pre-commit 钩子只调用 `harness check pre-commit`，规则列表随 harness 版本更新；init 替换带生成标记的旧版钩子。

### DEBT-019 门禁把含 docs/PRD.md 的子目录当作项目根
- Status: Resolved
- Module: MOD-11

在 `internal/scaffold/templates/artifacts/docs` 下执行命令时，门禁向上找到 `templates/artifacts/docs/PRD.md`，把 `templates/artifacts` 当作项目根，在其中写入 `.harness/snap/<会话>/`；这些文件随后被嵌入模板，init 的集成测试失败（2026-11-27 遇到）。项目根应以 harness.json 或 git 仓库根判定，不以 docs/PRD.md 判定。

已解决（T-073，FR-058）：项目根取最近的含 harness.json 的目录，其次 git 仓库根，不再按 docs/PRD.md 判定。

### DEBT-020 清除"未完成"段时连带删掉其后的进度记录
- Status: Resolved
- Module: MOD-11

门禁在会话结束检查连续阻止 3 次后把未通过项写入 docs/progress.md 末尾的"## 未完成"段；检查通过后清除该段，但段的结束只认下一个 `## ` 标题，而进度记录是 `### ` 标题，追加在该段之后的记录被一并删除（2026-11-27 T-059 的记录因此丢失，此前 T-049 的记录也丢过一次）。修复方向：把"未完成"段的正文限定为门禁自己写入的内容（如以结束标记收尾），或写入时放在文件开头、追加记录时插到它之前；补"段后追加的记录在清除后保留"的用例。

已解决（T-072，FR-057）："未完成"段到下一个任意级别的标题结束，门禁写入的正文中以 # 开头的行转义；段后的进度记录在清除与再次写入时都保留。

### DEBT-021 命令后比对把人同时写入的锁文件恢复掉
- Status: Resolved
- Module: MOD-11

门禁在代理命令前给受保护文件做快照，命令后发现内容变化就恢复为快照。人在自己的终端执行 `harness approve` 时，若代理的长命令（如 `harness check unit`，约 80 秒）正在运行，命令结束时 harness.lock 被判为代理改动并恢复，人的批准记录全部丢失，且没有任何提示给人（2026-11-27 一次批准 62 个单位后遇到）。修复方向：命令后比对只恢复由该命令进程写入的改动，或对受保护文件的变化先比对写入者（如锁文件中批准记录的身份与时间晚于命令开始时间则保留）；恢复前把被覆盖的内容另存，便于找回。

已解决（T-070、T-071，FR-056，ADR-018）：`harness approve` 等待正在执行的代理命令结束，写入锁文件前再查一次；命令后比对恢复或删除文件前把当前内容另存到 `.harness/session/restored/`，恢复报告列出另存位置。

### DEBT-022 lint 的 gofmt 扫到门禁快照中的文件副本
- Status: Resolved
- Module: MOD-16

T-056 起 `tools` 中的 `gofmt -l .` 按文件名解析输出。全量检查在代理命令中运行时，门禁的命令前快照 `.harness/snap/<会话>/files/` 里有源文件的副本；命令前未格式化的文件，其副本也被 gofmt 列出并报为 lint.01（2026-11-28 T-073 遇到，格式化后再运行一次即通过）。修复方向：lint 报告只保留 sourcePaths 内的文件，或运行工具时排除 `.harness/`；补"快照中的未格式化副本不报告"的用例。

已解决（T-078，AC-014-4）：lint 解析工具输出时丢弃 `.harness/` 下的文件。

### DEBT-023 main 分支的 CI 不在打了 tag 的提交上运行测试
- Status: Resolved
- Module: MOD-13

Go 从源码构建时，干净且被 tag 指向的提交取 tag 为模块版本。依赖构建版本的测试在 main 的 CI 中都通过，打 tag 后才在发布流程中失败：v0.2.0 ~ v0.2.2 三次发布失败（T-074、T-075 修复）。修复方向：harness 自身仓库的 CI 构建前给当前提交打临时的发布版本 tag，每次推送都按发布构建的版本运行测试。

已解决（T-079，AC-051-2）：harness 自身仓库的 CI 在构建与测试前执行 `git tag -f v0.0.0`。

### DEBT-024 Bash 命令失败时命令前快照不清除，harness approve 一直等待
- Status: Resolved
- Module: MOD-11

代理的 Bash 命令以非 0 退出时，Claude Code 触发 PostToolUseFailure 而不是 PostToolUse。门禁只在 PostToolUse 中做命令后比对并清除 `.harness/snap/<会话>`，失败命令留下的快照让 `harness approve` 认为代理命令仍在执行，直到下一条成功的 Bash 命令；同时失败命令的写入也没有经过命令后比对。修复方向：适配器同时处理 PostToolUseFailure，按 PostToolUse 处理。

已解决（T-083，AC-056-1）：适配器处理 PostToolUseFailure，生成的 hook 配置包含该事件。

### DEBT-025 doc.04 漏检只隔一个字符的相邻编号
- Status: Resolved
- Module: MOD-05

doc.04 的 docRefRe 用 `(?:^|[^A-Za-z0-9-])` 与 `(?:$|[^A-Za-z0-9-])` 匹配编号两侧的分隔字符，后一侧会被当前匹配消耗，下一个编号就没有前导分隔字符可匹配。"FR-050、FR-0xx" 这样的写法只报告 FR-050，PRD 中 AC-014-1 对一条已被 FR-008 取代的需求的引用因此没有报出（T-101 发现）。修复方向：两侧改为不消耗字符的判断（Go regexp 不支持环视，可只匹配编号后手工检查前后字符）；修复后 AC-014-1 的引用会报出，一并改为 FR-008 并登记 CHG。

已解决（T-103，AC-030-3）：编号只匹配本身，两侧分隔字符由代码判断，不再被前一个匹配消耗；AC-014-1 的引用改为 FR-008（CHG-044）。

### DEBT-026 项目无法加载时门禁阻止一切工具调用，会话结束检查不计次
- Status: Resolved
- Module: MOD-02

`app.Gate` 在 `workspace.Load` 失败时（如 `harness.lock` 有合并冲突标记、无法解析）直接返回 gate.error 拒绝，不区分请求类型：Read 也被拒绝，代理看不到出错的文件；Stop 走不到 `gate.stop` 的连续阻止计数，AC-012-4/B1 的"连续阻止 3 次后放行"不生效，会话无法结束，只能由人在终端修复（T-139 期间 `git stash pop` 让锁文件冲突时出现）。修复方向：加载失败时 Stop 同样计入连续阻止次数，达到上限后放行并把加载错误写入进度文件"未完成"段；Read 在加载失败时的处理需先确定（敏感文件判定依赖配置），改动 AC-012-4 并登记 CHG。

已解决（T-143，AC-012-4/E2、AC-025-1/B2）：加载失败时 app 改调 gate.Unloaded（IF-059，ADR-030），读取按默认敏感路径判定，会话结束计入连续阻止次数并在 3 次后放行。

### DEBT-027 GitLab CI 的镜像不含 Rust 工具链
- Status: Resolved
- Module: MOD-13

`harness init --ci gitlab` 生成的 .gitlab-ci.yml 镜像固定：含 Go 时为 golang:latest，否则为 buildpack-deps:stable，都不带 cargo；该文件受 cfg.02 校验，项目改镜像后检查失败。ADR-031 原定"GitLab 需使用带 Rust 的镜像，写进约定文档"，在 cfg.02 下做不到，Rust 项目的 GitLab CI 测试步骤会因找不到 cargo 失败（T-146 发现）。修复方向：语言配置包声明 CI 镜像或安装步骤（如只有 Rust 时用 rust 镜像、Go 与 Rust 混合时在测试步骤前用 rustup 安装工具链），改动 AC-059-1 并登记 CHG。

已解决（T-156，CHG-062）：Rust 语言包的测试命令在没有 cargo 时用 rustup 安装 stable 最小工具链（含 clippy、rustfmt、llvm-tools-preview）并在当前 shell 生效，再安装 cargo-nextest 与 cargo-llvm-cov 的预编译包；GitLab 一个任务的各行脚本共用一个 shell，后续 lint、unit 步骤可用。镜像与 CI 生成代码不变。

### DEBT-028 Rust 内联模块中的 `mod x;` 按文件模块的子模块目录查找
- Status: Resolved
- Module: MOD-14

已解决（T-301）：`inlineModRe` 与 `inlineMods` 同步记录外层内联模块名，`Imports` 提取内联模块内的 `mod x;` 时按外层到内层拼接 `mod:<外层>/.../<x>` 路径前缀，`Resolve` 在 `<子模块目录>/<外层>/.../<x>.rs` 或 `mod.rs` 查找，不再误匹配文件模块同级目录的同名文件。

### DEBT-029 纯产物阶段会话结束时 gate.stop 仍执行源码与任务全量检查并写入进度文件
- Status: Resolved
- Module: MOD-11

`pre-commit`（FR-067、ADR-039）已按治理阶段裁剪检查范围（仅暂存 Stage 1 PRD 或 Stage 2 架构与 ADR 时不运行下游覆盖与源码规则），`if.01`、`unit.01` 也已豁免仅覆盖未来版本（`Release > Current-Release`）的新接口；但 `gate.stop` 在无 `InProgress` 任务且仅改动产物文档的纯需求/架构会话结束时仍强制运行含 `deps.03`、`deps.05` 与 `task.08` 的全量检查。Release 16 架构设计阶段（2026-12-14）为未来版本在 `overview.md` 新增 `Depends` 尚未进入 `/plan` 拆出 `Todo` 任务时，`gate.stop` 连续阻止 3 次并自动向 `docs/progress.md` 追加“## 未完成”段，而 `AC-067-1` 阶段提交门禁又禁止在 Stage 2 架构提交中混入 `docs/progress.md`，造成流程摩擦。修复方向：在 `gate.stop` 中对齐 `pre-commit` 的阶段感知判定（无 `InProgress` 任务且工作区仅涉及 Stage 1/Stage 2 产物变动时只运行对应阶段的文档规则），或同步让 `deps.03` 对尚未规划的未来版本依赖与 `if.01`/`unit.01` 保持一致豁免口径，并补充对应回归用例。

已解决（T-258，ADR-039）：在 `internal/gate/stage.go` 新增 `stopSelector` 并接入 `internal/gate/session.go` 的 `stop`，当无 `InProgress` 任务且工作区相对 `HEAD` 的非 `.harness/` 变动仅涉及 `harness.lock`、Stage 1（PRD）或 Stage 2（架构/ADR `.md`）时，与 `pre-commit` 对齐裁剪为对应阶段文档规则集（含 `qual`、`evt.01`~`evt.03`），不再误跑 `deps.03`/`task.08`/`lint.01` 等下游检查或污染 `docs/progress.md`；存在 `InProgress` 任务、干净工作区、非 git 仓库或涉及任务/源码/其他文件时仍保持全量检查，并补充回归单元测试。

### DEBT-030 pre-commit 集成测试硬编码旧规则清单导致新增文档规则接入受阻
- Status: Resolved
- Module: MOD-02

`internal/app/ci_integration_test.go` 中的 `TestCheck_AC_013_3_N3` 硬编码了 Release 15 的 11 项 `preCommitAllRules` 规则列表（不含 `qual` 与后续 `evt.01`~`evt.03`），并与 `harness check pre-commit --json` 输出逐字节比对。`T-238` 已将 `qual` 接入 `internal/app/check.go` 并同步更新 `TestCheck_AC_013_3_N3`；后续 `T-255` 接入 `evt.01`~`evt.03` 时仍需同步扩展其 `Scope` 并更新该测试后再标为 `Resolved`。

已解决（T-255，ADR-044）：已将 `evt.01`、`evt.02`、`evt.03` 接入 `internal/app/check.go` 的 `preCommitAllRules` 与 `preCommitStage2Rules`，并经人工批准扩展 `T-255` 范围后同步更新 `internal/app/ci_integration_test.go` 中的 `TestCheck_AC_013_3_N3`。

### DEBT-031 ExtractInterfaces 未按 IF- 前缀过滤 Anchors 导致未来与 EVT-n 锚点混排
- Status: Resolved
- Module: MOD-09

`internal/workspace/interfaces.go` 的 `ExtractInterfaces()` 遍历 `s.Anchors()` 时未限定 `strings.HasPrefix(d.ID, "IF-")`（同文件 `ParseInterfaces` 已限定 `IF-`）。按 `ADR-044` 复用 `IF-035 Analyzer.Anchors` 返回 `IF-n` 与 `EVT-n` 后，`ExtractInterfaces()` 会将 `EVT-n` 混排写入 `docs/architecture/interfaces.txt` 并引发 `if.02` 误报。`T-248` 的已批准 `Scope` 不含 `internal/workspace/interfaces.go`，需在 `T-255` 之前通过扩展范围或独立 `Kind: fix` 任务补齐 `IF-` 前缀过滤及单测后再标为 `Resolved`。

已解决（T-259，ADR-044）：`internal/workspace/interfaces.go` 的 `ExtractInterfaces()` 增加 `strings.HasPrefix(d.ID, "IF-")` 前缀过滤，并在 `internal/workspace/events_test.go` 补充 `IF-001` 与 `EVT-01` 同源共存时的隔离单元测试。

### DEBT-032 if.01 与 if.04 未按 IF- 前缀隔离领域事件锚点与快照条目
- Status: Resolved
- Module: MOD-05

`internal/rules/builtin/if_01.go` 遍历 `s.Anchors()` 时未限定 `IF-` 前缀，`internal/rules/builtin/if_04.go` 筛选锁文件快照条目时匹配全部 `snapshot:` 前缀而未限定 `snapshot:IF-`。在存在 `harness:EVT-n` 源码锚点或 `snapshot:EVT-n` 锁条目的仓库中，`if.01` 会误报未知接口锚点，`if.04` 会误报事件快照变更并与 `evt.05` 双重报告。`T-248` 与 `T-254` 的已批准 `Scope` 均不含 `if_01.go`/`if_04.go`，需在 `T-255` 端到端集成验收前通过扩展范围或独立 `Kind: fix` 任务补齐前缀隔离及回归测试后再标为 `Resolved`。

已解决（T-260，ADR-044）：`internal/rules/builtin/if_01.go` 按 `IF-` 前缀过滤 `s.Anchors()`，`internal/rules/builtin/if_04.go` 按 `snapshot:IF-` 前缀隔离接口快照条目，并补充 `testdata/if.01/ok-with-events` 与 `testdata/if.04/ok-with-events` 回归样本通过样本自检。

### DEBT-033 阶段提交门禁与 pre-commit/gate.stop 的 task.08 环状死锁
- Status: Resolved
- Module: MOD-02

`internal/app/check.go` 的 `preCommitRulesFor` 仅对 Stage 1（PRD）与 Stage 2（架构/ADR）裁剪 `pre-commit` 规则集，对仅暂存 `docs/tasks.md` 与锁文件的 Stage 3 纯任务规划提交仍回落到含 `task.08` 的 `preCommitAllRules`；当工作区存在回归失败测试（`test.03`）或过期 `unit.json`（`unit.02`）时，无法按正规流程先提交新增的 `Kind: fix` 修复任务，从而与 `gate.write`（只允许写入已批准 `InProgress` 任务的 `Scope`）形成环状阻断。同时：（1）手动运行无暂存文件的 `harness check pre-commit` 因 `Staged()` 为空退回全量 44 条规则，与实际 `git commit` 暂存 Stage 1/2 时的裁剪规则集不一致，容易导致误判 PRD 无法先提交；（2）存在 `InProgress` 任务期间若触发上游 PRD 修改，`gate.stop`（`internal/gate/stage.go`）在等待人工审批阶段仍因下游测试报告状态连续阻止 3 次并向 `docs/progress.md` 写入“未完成”段。

已解决（T-311、T-312，ADR-039）：（1）`T-311` 在 `internal/app/check.go` 为纯 Stage 3 任务文档提交（仅暂存 `docs/tasks.md`、`docs/debt.md`、`harness.lock`、`.harness/approved-texts.json.gz` 及上游文档，且相对 `HEAD` 无论暂存区或工作区均无新标 `Done` 任务）新增排除 `task.08` 的 `preCommitStage3Rules`，并在 `internal/app/stage_gate_integration_test.go` 补充 `TestPreCommitStage3FixTask_AC_067_1` 回归集成测试；按 `TestCheck_AC_013_3_N3` 与 `TestPreCommitStageDeadlock_AC_067_1` 的安全默认设计，无暂存文件时手工执行 `harness check pre-commit` 继续回退全量 `preCommitAllRules` 作为 fail-safe（暂存目标阶段文件后即自动按阶段裁剪，不再构成死锁）；（2）`T-312` 在 `internal/gate/stage.go` 扩展 `stopSelector`，对纯 Stage 3 规划改动裁剪为 `任务规划阶段检查`（排除 `task.08`），并在单位锁（v2/v3 非空 `units`）下存在 `InProgress` 任务且无新标 `Done` 但工作区含未提交待批/失效 Stage 1/2 文档改动时优先按对应上游阶段文档规则执行，同时在 `internal/gate/stage_test.go` 补充完整回归单元测试。
