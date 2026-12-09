# ADR-032 新仓库的基线

- Status: Proposed
- Relates: FR-060, FR-022, FR-026, MOD-05, MOD-07, MOD-13, IF-007, IF-060

## 背景

pkg.01 与 test.06 取 HEAD 与 baseline 的合并基点。刚 `git init` 的仓库没有任何提交，HEAD 无法解析，任何 baseline 都求不出合并基点，两条规则失败，会话结束检查连续阻止。项目配置缺省的 baseline 为 `origin/main`，没有远端的本地仓库即使有提交也求不出合并基点。

## 决策

- vcs 的 MergeBase 在 HEAD 无法解析时返回哨兵错误 `vcs.ErrNoCommits`。pkg.01、test.06 遇到它时输出一条告警（Warn）说明跳过的原因，不计为失败；其他错误照旧失败（AC-022-3/B1 不变）。`harness check mutation` 遇到它时按"没有改动的源文件"处理。
- init 写项目配置时由 vcs 新增的 DefaultBaseline 选 baseline：有 origin 远端时取 `origin/` 加远端默认分支（`git symbolic-ref refs/remotes/origin/HEAD`，取不到时为 `origin/main`）；没有远端时取本地当前分支名（`git symbolic-ref --short HEAD`，尚无提交时也能取到），再取不到时用 `git config init.defaultBranch`，仍为空则用 main。不是 git 仓库时为 `origin/main`。已有的项目配置不覆盖（AC-001-2），因此已有 baseline 不变。

被否决的方案：

- 基线不存在一律跳过：配置错误（如分支名拼错）也会被静默放过，AC-022-3/B1 失去作用。
- 没有提交时由 init 自动创建初始提交：init 不应替人提交，提交内容与信息也应由人决定。
- 在 Repo 接口上新增 HasCommits、CurrentBranch 等方法：所有 Repo 的测试替身都要实现，而调用方只需要"没有提交"这一种情况，哨兵错误足够；选 baseline 只在 init 时用一次，用独立函数而不扩大 Repo 接口。

## 后果

- 没有远端的仓库在默认分支上工作时，合并基点就是 HEAD，pkg.01 与 test.06 只比较未提交的改动；在功能分支上工作时照常比较。约定文档写明这一点。
- 第一次提交之后，跳过自动结束，两条规则按 baseline 正常检查。
