# UI 设计规范：C4 Architecture Studio 离线评审工作台

- Status: Draft
- Updated: 2026-12-14

本规范定义 `harness` 输出的全部离线 HTML 界面（`harness preview` 与 `harness approve --view` 生成的只读评审页，含 C4 架构工作台 `C4-1`~`C4-4`、任务 DAG、需求影响面与 UI Token 规范页）的设计系统、三层设计 token、可访问性与状态矩阵。视觉与图元语言严格对齐 Simon Brown / Structurizr 的 **C4 Model 官方样式与配色规范**。

## 1. 媒介、视口与工作台布局

- **界面媒介**：三栏全视口架构评审工作台（Structurizr / IcePanel 风格），面向开发者与架构师在终端批准前的宏观到微观只读评审。
- **视觉方向**：工程蓝图图纸美学（Architectural Blueprint Paper）——中央全出血细/粗双层建筑网格画布（`20px` 辅线 + `100px` 主线），以 C4 官方深浅蓝五阶色阶建立一眼可辨的抽象层级；消灭多层堆叠表单栏，所有主干工具收口为单条 `52px` 顶栏与 `48px` C4 深蓝底栏。
- **命名维度分离（严禁撞名）**：
  - **C4 抽象视角（宏观→微观缩放维度）**：统一标为 **`C4-1` 系统上下文**、**`C4-2` 容器与架构分层**、**`C4-3` 模块聚焦与场景时序**、**`C4-4` 接口契约代码**。
  - **系统内部架构分层（依赖方向维度）**：统一标为 **`Tier 4` 入口层** → **`Tier 3` 编排层** → **`Tier 2` 能力层** → **`Tier 1` 加载层** → **`Tier 0` 基础层**。
- **三栏布局与断点**：
  - **桌面端主视口（`≥ 1280px`）**：左栏 `274px`（C4-1~C4-4 缩放阶梯 + 按 Tier 分组的可搜索大纲） / 中央全出血蓝图画布（悬浮顶面包屑与高亮图例 + 滚轮缩放/拖拽平移/一键适应 + 悬浮 C4 图例） / 右栏 `384px` 常驻实时检查器（可一键折叠，展示职责/非职责边界、指标、接口说明、下游调用接口理由与关联时序）。
  - **平板端（`768px – 1279px`）**：左右栏紧凑收窄并支持折叠检查器，中央画布保持完整缩放与拖拽能力。
  - **窄屏端（`390px – 767px`）**：工作台自动转为纵向流式布局，按钮与信息卡保持清晰触控与阅读留白。
- **栅格与间距基准**：严格基于 `4px` / `8px` 步进体系（`2px`、`4px`、`6px`、`8px`、`10px`、`12px`、`14px`、`16px`、`20px`、`24px`）。

## 2. C4 官方色彩层级与三层 Token 架构

全部设计 token 的单一事实源为 `design/tokens.json`（W3C DTCG 格式），由 `harness ui build` 自动构建 `design/tokens.css` 与 `design/tailwind.theme.js`，并经 `design/embed.go` 内嵌至单二进制；`internal/preview/template.html` 严格仅引用 `var(--...)` CSS 变量（零硬编码颜色与长度字面量），同时由内嵌 `design/tokens.json` 自动生成 `[data-theme="dark"]` 深色主题规则。

### 2.1 基础层（Primitive）

- **Simon Brown C4 官方五阶色值与关系色**：
  - `primitive.color.c4-navy-900`：`#08427B`（Person 角色深蓝，描边 `#073B6F`）
  - `primitive.color.c4-blue-700`：`#1168BD`（Software System 核心蓝，描边 `#0E5AA7`）
  - `primitive.color.c4-blue-500`：`#438DD5`（Container 容器泳道中蓝，描边 `#3C7FC0`）
  - `primitive.color.c4-blue-300`：`#85BBF0`（Component 模块浅蓝，描边 `#5D9AD4`）
  - `primitive.color.c4-ext-500`：`#999999`（External System 官方灰，描边 `#8A8A8A`）
  - `primitive.color.c4-rel-600`：`#707070`（C4 关系虚线与箭头）
  - `primitive.color.c4-boundary-600`：`#666666`（C4 系统/聚焦虚线边界框）
- **画布、文字与语义状态原语**：冷蓝灰图纸阶梯（`#EEF3F9`、`#FFFFFF`、`#F6F9FD`、`#EBF3FC`、`#D5E0EE`、`#0F172A`、`#475569`），夜间蓝图阶梯（`#09111E`、`#0F1A2B`、`#142238`、`#1A2C47`、`#243651`、`#F1F5F9`、`#94A3B8`），以及色盲友好的翠绿 / 琥珀 / 玫红状态色阶。

### 2.2 语义层（Semantic）与双主题映射

所有语义颜色均在 `design/tokens.json` 通过 `{primitive.color.*}` 别名定义浅色值，并在 `$extensions.harness.dark` 声明深色主题值：

| 语义 Token | 浅色用途 | 深色用途 | 典型使用场景 |
|---|---|---|---|
| `color.bg` | 工程蓝图画布底色 | 夜间深蓝图底色 | 中央画布与页面底色 |
| `color.surface` | 纯白侧栏与悬浮卡面 | 深蓝卡片面 | 顶栏、左右侧栏、悬浮 HUD、检查器、详情卡 |
| `color.surface-subtle` | 浅蓝灰辅助区 | 深蓝灰辅助区 | 缩放阶梯卡、大纲分组头、搜索输入框、空态底 |
| `color.surface-hover` | 浅蓝悬停高亮面 | 深蓝悬停高亮面 | 按钮/树节点悬停与选中底 |
| `color.text` | 主文字（深炭蓝） | 高亮浅灰白 | 标题、正文、按钮文字 |
| `color.muted` | 次要说明文字 | 次要浅蓝灰 | 辅助说明、统计元数据、空态提示 |
| `color.border` | 技术细线边框 | 深色分隔线 | 侧栏、卡片、悬浮 HUD 与控件边框 |
| `color.primary` | Software System 蓝 `#1168BD` | 高亮蓝 `#58A6EE` | 激活标签、选中大纲项、主操作按钮、焦点环 |
| `color.on-primary` | 纯白 `#FFFFFF` | 深炭蓝 `#07182B` | `color.primary` 上的高对比文字 |
| `color.c4-person` | Person 官方深蓝 `#08427B` | 深海蓝 `#0A3A6B` | C4-1 经典人像轮廓、品牌标识、底部只读批准栏 |
| `color.c4-system` | System 官方蓝 `#1168BD` | 明亮蓝 `#155EA6` | C4-1 核心系统卡、上游高亮连线与角标 |
| `color.c4-container` | Container 官方蓝 `#438DD5` | 容器蓝 `#438DD5` | C4-2 左侧容器色脊（含分层职责与准入标准）、C4-3 聚焦中心卡 |
| `color.c4-component` | Component 官方浅蓝 `#85BBF0` | 柔和蓝 `#7AB6EE` | C4-2/C4-3 模块卡片、任务节点、时序参与者 |
| `color.c4-external` | External 官方灰 `#999999` | 外部灰 `#8E99A8` | C4-1 外部系统与外部依赖（配 `color.c4-on-light` 深色高对比文字） |
| `color.ok` / `color.ok-bg` | 已批准 / 下游依赖 / 新增 | 暗色翠绿 / 深绿底 | `✓ 已批准`、职责范围卡、`→ 我依赖它` 连线与角标、`+` diff 行 |
| `color.warn` / `color.warn-bg` | 待批准 / 告警 | 暗色琥珀 / 深棕底 | `● 待批准` 胶囊与未批准状态点 |
| `color.danger` / `color.danger-bg` | 批准失效 / 非职责 / Breaking | 暗色玫红 / 深红底 | `✕ 已失效`、非职责边界卡、`Breaking` 徽章、`-` diff 行 |
| `color.code-bg` / `color.code-text` | 深色代码框 | 更深代码框 | C4-4 接口签名 `<pre>` 块 |
| `color.footer-bg` / `color.footer-text` | C4 Person 深蓝底栏 | 夜间深蓝底栏 | 底部固定只读批准命令栏 |

### 2.3 字号、间距、圆角与阴影标尺

- **字号（`font-size`）**：`2xs`（`10.5px`）、`xs`（`11.5px`）、`sm`（`12.5px`）、`md`（`14px`）、`lg`（`15px`）、`xl`（`20px`）。
- **间距（`spacing`）**：`0-5`（`2px`）、`1`（`4px`）、`1-5`（`6px`）、`2`（`8px`）、`2-5`（`10px`）、`3`（`12px`）、`3-5`（`14px`）、`4`（`16px`）、`5`（`20px`）、`6`（`24px`）。
- **圆角（`radius`）**：`sm`（`6px`）、`md`（`8px`）、`lg`（`12px`）、`pill`（`999px`）。
- **阴影（`shadow`）**：`card`（轻质图纸卡片投影）、`float`（悬浮 HUD 与缩放条投影）、`focus`（清晰 `3px` 键盘焦点环）。

## 3. WCAG 2.2 AA 对比度与无障碍约束

- 全部 18 组前景色/背景色组合登记在 `design/tokens.json` 的根 `$extensions.harness.contrast`，由 `harness check ui`（`ui.04`）自动对**浅色与深色双主题**同时校验，**全部达到正文 ≥ 4.5:1**：
  - `color.text` / `color.bg`、`color.surface`、`color.surface-subtle`
  - `color.muted` / `color.bg`、`color.surface`、`color.surface-subtle`
  - `color.on-primary` / `color.primary`
  - `color.c4-on-dark` / `color.c4-person`、`color.c4-system`
  - `color.c4-on-light` / `color.c4-container`、`color.c4-component`、`color.c4-external`
  - `color.ok` / `color.ok-bg`、`color.warn` / `color.warn-bg`、`color.danger` / `color.danger-bg`
  - `color.code-text` / `color.code-bg`、`color.footer-text` / `color.footer-bg`、`color.footer-code-text` / `color.footer-code-bg`
- **非纯色唯一编码（色盲安全）**：所有批准状态、上下游关系与依赖变更均同时使用颜色、线型与文字/符号标签（`✓ 已批`、`● 待批`、`✕ 失效`、`← 上游调我`、`→ 我依赖它`、`+ 新增`、`- 删除`、`Breaking`）。
- **键盘可达性**：全部交互控件具备清晰 `:focus-visible` 焦点环；快捷键 `1`–`4` 快速切换 `C4-1`~`C4-4`。

## 4. 四视图核心视觉规范与状态矩阵

### 4.1 C4 官方图元与四视图规则

- **C4-1 系统上下文**：采用 Simon Brown 官方 Structurizr 人像轮廓（大圆头压在圆肩躯干顶边 + 颈部高光弧线，`#08427B`）、中心 `[Software System]` 主卡（`#1168BD`）、高对比暗字外部系统（`#999999` + `#081E38`）及带 `[协议]` 标注的虚线关系箭头。
- **C4-2 容器与架构分层（Tier 4 → Tier 0）**：采用标准左下角标注 `[Software System]` 的虚线系统边界；每层左侧 `#438DD5` 容器色脊标明该层名称、职责与**可衡量准入标准**；静息态无跨层乱线，仅保留清晰的层间单向依赖指示；悬停或单击任意模块时，顶部 HUD 显示色块图例，画布实时绘制带 `IF-n` 编号胶囊的显式调用连线并在关联卡片右上角贴出 `← 上游调我` / `→ 我依赖它` 角色标签；双击下钻 `C4-3`。
- **C4-3 模块聚焦与场景时序**：
  - **模块聚焦**：左（上游调用方）→ 中（虚线职责边界 + 中心模块卡含职责/非职责摘要与可点击导出接口）→ 右（下游依赖卡），每条连线直接标注所调用的 `IF-n` 编号与用途；右侧检查器完整展示「✓ 职责范围」「✕ 非职责边界」「对外接口详细说明」「依赖下游模块及调用接口」与「关联场景时序图」。
  - **场景时序图（Sequence Diagram）**：将 `FLOW-n` 渲染为标准 UML 垂直生命线时序图（左上角 `sd FLOW-n` 标签、关联 `FR-n`、参与者顶部盒与垂直虚线生命线、激活条、带序号实线同步调用与虚线返回箭头）。
  - **扩展点 OCP**：左侧 `[Extension Point · OCP]` 盒对接绿色虚线 Open 扩展路径区与玫红虚线 Closed 封闭核心区。
- **C4-4 接口契约代码**：展示接口语义说明、轻量语法着色的 Go 签名代码块、变更 Diff 与调用该接口的场景时序图跳转芯片。
- **任务 DAG / 需求影响面 / UI Token 规范页**：任务 DAG 默认聚焦活跃/近期任务并支持展开全量；需求影响面按 `Task.Design` 真实关联从对应设计节点右中点连到任务节点左中点（杜绝悬空线），右侧支持一键打开该需求关联的场景时序图；UI Token 页展示 C4 五阶色阶瀑布、浅/深双色卡、WCAG 2.2 AA 实测卡片与交互/反馈态矩阵。

### 4.2 交互与数据反馈态矩阵

| 状态维度 | 覆盖状态 | 视觉与交互表现 |
|---|---|---|
| 交互态 | `default` | 标准语义边框与图纸底面，清晰对比度 |
| 交互态 | `hover` | 边框切换 `color.c4-container` 或填充 `color.surface-hover`；SVG 节点轻投影反馈 |
| 交互态 | `focus-visible` | 显示 `shadow.focus` 外轮廓环，保留完整键盘 Tab 顺序 |
| 交互态 | `active` | 激活态填充 `color.primary` + `color.on-primary` |
| 交互态 | `disabled` | 透明度 `0.45`、禁用指针事件、移除悬停变化 |
| 数据与反馈态 | `loading` | 视图初始化时展示平滑占位提示 |
| 数据与反馈态 | `empty` | C4 虚线边界空态卡片（如“暂无模块依赖”“无匹配接口”“无匹配需求”） |
| 数据与反馈态 | `error` | `color.danger-bg` + `color.danger` 边框与 `✕` 图标提示 |
| 数据与反馈态 | `success` | 复制批准命令后按钮即时切换 `✓ 已复制`（`color.ok`）并在 1.8 秒后恢复 |
