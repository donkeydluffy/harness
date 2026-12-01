# ADR-022 本仓库的依赖稳定性豁免与扇出上限

- Status: Accepted
- Relates: FR-036, MOD-02, MOD-04, MOD-05, MOD-12, harness.json

## 背景

deps.05、deps.06（AC-036-2、AC-036-3）在本仓库上报告四处：MOD-02 app 直接依赖 9 个模块、MOD-05 builtin 直接依赖 8 个模块，超过默认上限 7；MOD-04 engine（I = 0.14）依赖更不稳定的 MOD-09 workspace（I = 0.38）；MOD-12 adapter（I = 0.33）依赖更不稳定的 MOD-11 gate（I = 0.57）。

## 决策

- harness.json 的 stability.maxFanOut 设为 9。app 是每条子命令的编排层，要把 cli 的请求接到规则、门禁、快照、锁文件、工具运行等各模块；builtin 的规则读取 workspace 提供的全部输入（模型、锁、git、测试报告、语言分析），扇出高来自职责本身。
- MOD-04 的 Exempt-Stability 登记 MOD-09：规则的输入就是 workspace 的快照，engine 只依赖快照类型；把快照类型移到更稳定的模块会让 workspace 的加载逻辑与类型分离，收益小于改动。
- MOD-12 的 Exempt-Stability 登记 MOD-11：adapter 只做代理事件与 gate 的 Request、Decision 之间的编解码，跟随 gate 变化是预期行为。
- 被否决：容差 stability.tolerance 设为 0.25。会让全仓库差值在 0.25 以内的反向依赖都不再报告，新增的问题无法发现。
- 被否决：拆分 app 与 builtin。拆分后的模块之间仍要互相编排，设计返工与重新批准的代价大于降低扇出的收益。

## 后果

- 新增的反向依赖仍按容差 0 报告；豁免只限上面两对模块。
- app 或 builtin 的扇出超过 9 时重新评估拆分。
