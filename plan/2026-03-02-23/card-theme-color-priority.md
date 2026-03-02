# 卡片主题色优先级调整计划

> 文档类型：PLAN
> 状态：已完成
> 当前节点状态：结束
> 更新时间：2026-03-02
> 适用范围：apps/web
> 日期分支：feat/2026-03-02
> 功能分支：feat/2026-03-02-card-theme-color-priority
> Worktree 目录：/home/shuangshu/study/code/demos/ts-demo/wt-2026-03-02-card-theme-color-priority
> 关联规格文件路径：spec/2026-03-02-23/card-theme-color-priority.md
> 关联计划文件路径：plan/2026-03-02-23/card-theme-color-priority.md

## 目标与范围

统一修正 `apps/web` 中与等级主题卡片相关的颜色优先级，确保“顶尖红色、高级粉色、进阶紫色、新人蓝色”在目标设定页及其他依赖等级主题的卡片展示中保持一致，并同步回写相关文档与测试。

## 架构与 API 设计

- 保持现有等级模型和对外接口不变，仅调整前端内部的等级到主题映射与颜色 token。
- 复用 `apps/web/src/features/goals/utils/level.ts` 作为等级主题入口，修正 `getAssessmentLevelTheme` 与 `getLevelMainColor` 的基础映射。
- 由 `apps/web/src/app/styles.css` 中 `goal-form-summary-tier-*` 样式类承接具体渐变、边框、文字颜色，按新优先级整体替换。
- 在 `apps/web/src/features/goals/utils/level.test.ts` 增补颜色断言，防止后续再次回退到旧配色顺序。

## 分阶段实施步骤

1. 读取现有等级主题映射与卡片样式实现 -> 确认 `apps/web/src/features/goals/utils/level.ts`、`apps/web/src/app/styles.css`、`apps/web/README.md` 中的旧配色位置 -> 形成可执行修改清单。
2. 以 `level.ts` 为单一等级入口 -> 调整等级到主题 class 和主色值映射，使 `新人/进阶/高级/顶尖` 分别落到蓝/紫/粉/红 -> 代码变更位置：`apps/web/src/features/goals/utils/level.ts` -> 输出为新的稳定主题映射。
3. 以 `styles.css` 的 `goal-form-summary-tier-*` 为样式承接层 -> 同步修改所有相关渐变、辉光、边框、标题与正文色 -> 代码变更位置：`apps/web/src/app/styles.css` -> 输出为与基础映射一致的卡片主题视觉。
4. 补充测试与文档 -> 在 `apps/web/src/features/goals/utils/level.test.ts` 增加主题色断言，并更新 `apps/web/README.md` 的颜色说明 -> 输出为可回归验证的行为说明。
5. 执行 `npm test` 与 `npm run build` 全量验证 -> 记录结果到验收节点日志 -> 输出为可交付结论。

## 验收标准与风险

- 验收标准：目标页“提交摘要”及所有依赖等级主题色的卡片展示符合“顶尖红色、高级粉色、进阶紫色、新人蓝色”。
- 验收标准：`apps/web` 现有单元测试全量通过，前端构建通过。
- 风险：若其他样式仍写死旧色值但未通过等级入口引用，可能遗漏；本次通过全文检索覆盖与等级主题相关的 class 和工具函数降低风险。

## 分支与 Worktree 关联

- 当前集成分支：`feat/2026-03-02`
- 当前功能分支：`feat/2026-03-02-card-theme-color-priority`
- 当前 Worktree：`/home/shuangshu/study/code/demos/ts-demo/wt-2026-03-02-card-theme-color-priority`
- 目标合入分支：`feat/2026-03-02`
- 关联 PR：TBD

## 开发中问题与解决

- Git 原计划命名 `feat/<date>` 与 `feat/<date>/<featName>` 存在 ref namespace 冲突，无法在同一仓库同时创建；本次改用可执行命名 `feat/2026-03-02-card-theme-color-priority` 保持日期与功能语义。
- 当前功能 worktree 初始缺少前端依赖，执行 `npm ci` 后再完成 `npm test` 与 `npm run build` 验证。
- 仓库 `.gitignore` 原先忽略了 `spec/` 与 `plan/` 目录，导致流程文档无法纳入版本管理；本次已移除相关忽略规则。

## 结束回写

- 核心变更：统一修正 `apps/web` 等级卡片主题色优先级，确保“顶尖红色、高级粉色、进阶紫色、新人蓝色”在等级主色映射、提交摘要卡渐变和文档说明中保持一致。
- 过程总结：先在独立 worktree 中补齐 `spec/plan` 与回归测试，再完成功能分支提交、按 `功能分支 -> 日期分支 -> main` 顺序合并，并修复了 `.gitignore` 对 `spec/plan` 的误忽略。
- 后续优化：可将等级主题色抽为统一 token 源，减少 `TS 映射 + CSS 变量` 双份维护带来的遗漏风险。

## 需求设计
### Log
- [2026-03-02 23:23] 明确需求为统一修正等级卡片主题色优先级，范围限定在 `apps/web` 的等级主题映射、样式和相关说明文档。

## 开发 1
### Log
- [2026-03-02 23:23] 完成代码检索，确认旧配色顺序存在于 `level.ts` 的主色映射、`styles.css` 的四组主题类和 `apps/web/README.md` 说明中。
- [2026-03-02 23:26] 已完成等级主色映射、目标摘要卡片四组主题样式、README 颜色说明和 `level.test.ts` 回归断言更新。
- [2026-03-02 23:26] 已移除 `.gitignore` 中对 `spec/` 与 `plan/` 的忽略，确保本次流程文档可被纳入版本管理。

## 验收 1
### Log
- [2026-03-02 23:23] 待开发完成后补充单测通过记录与用户验收结论。
- [2026-03-02 23:26] 单测通过记录：在 `apps/web` 执行 `npm test`，7 个测试文件、18 个测试全部通过。
- [2026-03-02 23:26] 构建通过记录：在 `apps/web` 执行 `npm run build` 成功，产物已生成到 `apps/web/dist`。
- [2026-03-02 23:26] 用户验收结论：待用户确认卡片主题色是否符合“顶尖红色、高级粉色、进阶紫色、新人蓝色”预期。

## 结束
### Log
- [2026-03-02 23:28] 用户同意结束：“直接合入”。
