# 目标历史等级标签与卡片比例调整计划

> 文档类型：PLAN
> 状态：已完成
> 当前节点状态：结束
> 更新时间：2026-03-02
> 适用范围：apps/web
> 日期分支：feat/2026-03-02
> 功能分支：feat/2026-03-02-goal-history-labels-and-width-balance
> Worktree 目录：/home/shuangshu/study/code/demos/ts-demo/wt-2026-03-02-goal-history-labels-and-width-balance
> 关联规格文件路径：spec/2026-03-02-23/goal-history-labels-and-width-balance.md
> 关联计划文件路径：plan/2026-03-02-23/goal-history-labels-and-width-balance.md

## 目标与范围

在 `apps/web` 的目标页中，为目标历史卡片补齐显式的“当前水平 / 目标水平”文字标签与等级值，并重调桌面端“目标设定 / 目标历史”两列宽度比例，使右侧历史卡片获得更充足的可读空间。

## 架构与 API 设计

- 保持现有 `GoalPage` 的数据来源不变，继续使用 `useGoals` 和 `useBaselines` 组合目标与当前基线信息。
- 在组件内集中计算每个目标对应的当前基线，避免在 JSX 中重复查找并便于同时复用到渐变背景和标签文案。
- 使用现有 `formatAssessmentLevel` 保持等级文案展示一致，不新增等级转换规则。
- 在 `styles.css` 中局部调整 `workbench` 列比例和历史卡片内部样式，不影响移动端媒体查询下的单列布局。

## 分阶段实施步骤

1. 读取现有目标页实现 -> 梳理目标历史卡片的等级数据来源、缺失标签原因和 `workbench` 列宽定义 -> 代码变更位置为 `apps/web/src/features/goals/components/GoalPage.tsx`、`apps/web/src/app/styles.css` -> 输出为明确的实现切入点。
2. 创建本轮规格与计划 -> 在 `spec/2026-03-02-23/goal-history-labels-and-width-balance.md` 和 `plan/2026-03-02-23/goal-history-labels-and-width-balance.md` 记录范围、分支、worktree 和验收口径 -> 输出为满足流程约束的开发上下文。
3. 调整目标页组件与样式 -> 在 `GoalPage.tsx` 中补齐当前/目标水平标签，在 `styles.css` 中重配 `workbench` 列比例并优化历史卡片排版 -> 输出为用户可见的文字与布局修正。
4. 更新文档并执行验证 -> 更新 `apps/web/README.md` 的行为说明，执行 `apps/web` 全量测试与构建，并把结果追加到验收日志 -> 输出为可验收交付物。

## 验收标准与风险

- 验收标准：目标历史卡片显示“当前水平 / 目标水平”文字及对应等级值，无基线时展示明确占位文案。
- 验收标准：桌面端目标历史卡片宽度提升，目标设定卡片相对收窄，移动端仍保持单列。
- 验收标准：在 `apps/web` 执行 `npm test` 与 `npm run build` 全部通过。
- 风险：若外层列比例调整过大，目标设定表单两列输入可能显得过窄；本轮以“更均衡但仍可填写”为原则做有限调整。

## 分支与 Worktree 关联

- 当前集成分支：`feat/2026-03-02`
- 当前功能分支：`feat/2026-03-02-goal-history-labels-and-width-balance`
- 当前 Worktree：`/home/shuangshu/study/code/demos/ts-demo/wt-2026-03-02-goal-history-labels-and-width-balance`
- 目标合入分支：`feat/2026-03-02`
- 关联 PR：TBD

## 开发中问题与解决

- Git 分支命名若使用 `feat/2026-03-02/<name>` 会与已存在的 `feat/2026-03-02` 分支前缀冲突，因此本仓库继续沿用现有扁平命名方式 `feat/2026-03-02-<name>`。
- 新 worktree 初始未安装 `apps/web` 依赖，首次执行验证时 `vitest`/`tsc` 缺失；已在当前 worktree 内执行 `npm ci` 后恢复全量测试与构建能力。

## 结束回写

- 核心变更：目标历史卡片新增显式“当前水平 / 目标水平”等级标签，无基线时显示“待测评”；桌面端工作区列宽调整为更均衡并略偏向历史卡片。
- 过程总结：在独立 worktree 中补齐 `spec/plan`、抽出等级标签纯函数与回归测试、完成 `apps/web` 全量测试和构建后，再按 `功能分支 -> 日期分支 -> main` 顺序合并。
- 后续优化：若还需进一步压缩目标设定区宽度，可把目标页拆成更明确的左右分区容器，分别控制卡片栅格。

## 需求设计
### Log
- [2026-03-02 23:46] 根据用户反馈确认本轮范围为两项：补齐目标历史卡片中的“当前水平 / 目标水平”显式文字，以及收紧目标设定卡片宽度、放宽目标历史卡片宽度。

## 开发 1
### Log
- [2026-03-02 23:46] 已完成现状梳理：当前历史卡片只有领域与目标摘要，没有显式等级标签；`workbench` 桌面端列比例为 `1.15fr / 0.85fr`，右侧明显偏窄。
- [2026-03-02 23:50] 已完成 `GoalPage.tsx` 与 `styles.css` 调整：目标历史卡片新增“当前水平 / 目标水平”双标签与无基线“待测评”占位，并将桌面端 `workbench` 列比例调整为更均衡且略偏向右侧历史卡片。
- [2026-03-02 23:50] 已新增 `goalHistoryLevelSummary.ts` 纯函数及单测，用于固化历史卡片等级标签的展示文案；同时更新 `apps/web/README.md` 记录本轮行为变更。

## 验收 1
### Log
- [2026-03-02 23:46] 待开发完成后补充单测通过记录、构建通过记录和用户验收结论。
- [2026-03-02 23:50] 单测通过记录：在 `apps/web` 执行 `npm test`，9 个测试文件、22 个测试全部通过。
- [2026-03-02 23:50] 构建通过记录：在 `apps/web` 执行 `npm run build` 成功；Vite 仅提示主包体积超过 500 kB 阈值，但不影响本轮交付。
- [2026-03-02 23:50] 用户验收结论：用户已确认“直接合入”，认可本轮目标历史卡片标签与宽度比例调整结果。

## 结束
### Log
- [2026-03-02 23:56] 用户同意结束：“直接合入”。
