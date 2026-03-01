# 历史列表页删除按钮计划

> 文档类型：PLAN
> 状态：已完成
> 当前节点状态：结束
> 更新时间：2026-03-01
> 适用范围：apps/web, apps/api
> 日期分支：feat/2026-03-01
> 功能分支：feat/2026-03-01-history-list-delete-button
> Worktree 目录：/home/shuangshu/study/code/demos/ts-demo/wt-2026-03-01-history-list-delete-button
> 关联规格文件路径：spec/2026-03-01-23/history-list-delete-button.md
> 关联计划文件路径：plan/2026-03-01-23/history-list-delete-button.md

## 目标与范围
- 为 `apps/web/src/features/goals/components/GoalReportPage.tsx` 的历史评测报告卡片增加单条删除入口与确认交互。
- 为 `apps/api` 补充按 `sessionId` 删除单条历史评测报告的接口与服务链路，保证删除粒度精确到单条记录。
- 删除成功后刷新前端历史报告列表；删除失败时给出清晰反馈。

## 架构与 API 设计
- 前端通过 `DELETE /api/v1/baseline-reports/{sessionId}` 发起删除，调用位置为 `apps/web/src/features/goals/api/assessmentApi.ts`，由 `useMutation` 驱动并在成功后失效 `["baseline-reports", userId]` 查询缓存。
- 后端在 `apps/api/internal/handler/assessment_handler.go` 增加删除入口，在 `apps/api/internal/service/assessment_service.go` 增加删除服务，在 `apps/api/internal/repository/assessment_repository.go` 与 SQLite 仓储实现中补 `DeleteReportBySessionID`，仅删除目标报告及其关联 `baseline_topic_scores`。
- 删除确认交互放在历史报告卡片内部，使用浏览器原生 `confirm` 作为本轮最低复杂度确认方案，避免额外引入弹层状态机。

## 分阶段实施步骤
1. 步骤 1：输入为现有 `spec` 与 `GoalReportPage`/assessment 分层代码 -> 创建 `plan/2026-03-01-23/history-list-delete-button.md`，回写 `spec` 元信息并明确目标页面 -> 代码变更位置：`spec/2026-03-01-23/history-list-delete-button.md`、`plan/2026-03-01-23/history-list-delete-button.md` -> 输出为可进入 develop 的文档闭环。
2. 步骤 2：输入为现有 assessment handler/service/repository 实现 -> 在仓储接口、SQLite 仓储、service、handler、router 增加按 `sessionId` 删除历史报告能力，并补充 repository/service/handler 单测 -> 代码变更位置：`apps/api/internal/repository/assessment_repository.go`、`apps/api/internal/infrastructure/repository/assessment_sqlite_repository.go`、`apps/api/internal/service/assessment_service.go`、`apps/api/internal/handler/assessment_handler.go`、`apps/api/internal/infra/http/router.go` 及相关 `*_test.go` -> 输出为可被前端调用且有回归测试覆盖的删除接口。
3. 步骤 3：输入为现有 `GoalReportPage`、assessment API/hook/types -> 为历史报告卡片增加删除按钮、删除中态、失败反馈与成功后列表刷新，并保持现有视觉风格与 `Created By Deerflow` 签名不变 -> 代码变更位置：`apps/web/src/features/goals/api/assessmentApi.ts`、`apps/web/src/features/goals/hooks/useAssessment.ts`、`apps/web/src/features/goals/components/GoalReportPage.tsx`、`apps/web/src/app/styles.css`、相关前端测试文件 -> 输出为用户可在页面上删除单条历史报告。
4. 步骤 4：输入为完成后的代码与文档 -> 更新模块 README 与计划日志，执行 `go test ./...`、`npm run test`、`npm run build` 验证，并在 `验收 1` 中记录单测通过与用户验收待确认 -> 代码变更位置：`apps/api/README.md`、`apps/web/README.md`、`plan/2026-03-01-23/history-list-delete-button.md` -> 输出为可提交验收的完整变更。

## 验收标准与风险
- 验收标准：
  - 历史报告卡片上可看到删除入口，点击后有明确确认。
  - 删除成功后仅目标报告从列表移除，其他同领域历史报告保留。
  - 删除失败时页面出现可感知错误提示。
  - `apps/api` 与 `apps/web` 全量测试、前端构建全部通过。
- 风险：
  - 历史旧数据若 `sessionId` 为空，无法精确删除；本轮仅支持存在稳定 `sessionId` 的报告。
  - SQLite 删除若未同时清理 topic 明细，可能留下孤儿数据。
  - 前端若只做本地过滤不做 query 失效，后续重新进入页面可能出现陈旧缓存。

## 分支与 Worktree 关联
- 日期分支：`feat/2026-03-01`
- 功能分支：`feat/2026-03-01-history-list-delete-button`
- 目标合入分支：`feat/2026-03-01`
- Worktree：`/home/shuangshu/study/code/demos/ts-demo/wt-2026-03-01-history-list-delete-button`
- 关联 PR：TBD
- 说明：当前功能分支命名与规范中的三层斜杠格式存在差异，本轮按现有分支继续开发，避免额外分支切换影响上下文。

## 开发中问题与解决
- 问题 1：当前功能分支缺少 `plan` 文档，且 `spec` 仍保留“目标页面待确认”的草稿描述。
  解决：先补 `plan/2026-03-01-23/history-list-delete-button.md`，并把 `spec` 回写为已完成状态，明确本轮目标页面为 `GoalReportPage`。
- 问题 2：`apps/api` 在本轮开发前已存在编译/回归断点，`llm.AssessmentGenerationInput` 缺少 `DifficultyBand` 字段，且 16 档等级无法正确映射到 `foundation/intermediate/advanced`。
  解决：补齐 LLM 入参字段与 prompt 透传，修复 `normalizeDifficulty` 对细粒度等级标签的映射，并同步对齐测试夹具。
- 问题 3：`apps/web` 本地未安装依赖，首次执行 `npm run test` / `npm run build` 直接因 `vitest`、`tsc` 缺失失败。
  解决：在当前 worktree 的 `apps/web` 目录执行 `npm install`，随后完成测试与构建验证。
- 问题 4：`feat/2026-03-01 -> main` 合并阶段与主干上的 2026-03-02 超时/日志等新增改动发生冲突，涉及 `README`、LLM generator、assessment service 及其测试。
  解决：以主干较新的实现为基线保留超时、日志、细粒度等级等能力，再将本轮“历史报告单条删除”变更手工并入冲突文件后完成 merge。

## 结束回写
- 核心变更：
  - 后端新增 `DELETE /api/v1/baseline-reports/{sessionId}`，支持按单条历史评测会话删除结构化报告，并同步清理 `baseline_topic_scores` 关联明细。
  - 前端 `GoalReportPage` 为历史报告卡片增加删除入口、显式确认、删除中态与失败提示，删除成功后自动刷新历史报告列表。
  - 补充前后端测试，并修复分支中原有的 `DifficultyBand` 编译断点与 16 档等级到难度带的映射错误，恢复全量回归可执行状态。
- 过程总结：
  - 本轮先补齐缺失的 `plan` 文档再进入开发，按仓库流程完成 spec/plan/develop 闭环。
  - 合并前已完成 `apps/api` 全量 Go 测试、`apps/web` 全量 Vitest 与前端构建验证。
- 后续优化：
  - 若后续仍有较多 legacy 报告缺少 `sessionId`，可追加数据补齐或单独定义旧数据删除策略。

## 需求设计
### Log
- [2026-03-01 23:18] 结合现有代码上下文，确认目标页面为 `GoalReportPage` 的历史评测报告列表，删除粒度锁定为单条 `sessionId`。
- [2026-03-01 23:20] 创建计划文档并补齐 spec/plan 关联，进入开发阶段。

## 开发 1
### Log
- [2026-03-01 23:22] 开始实现历史报告删除能力，范围包括 API、前端交互、测试与 README 联动更新。
- [2026-03-01 23:31] 完成后端删除链路：新增 `DELETE /api/v1/baseline-reports/{sessionId}`、SQLite 精确删除与 repository/service 测试。
- [2026-03-01 23:39] 完成前端删除交互：历史报告卡片新增删除按钮、确认提示、删除中态、失败反馈与列表自动刷新，并补充前端 API 测试。
- [2026-03-01 23:44] 修复分支原有回归断点：补齐 `DifficultyBand` 入参与 16 档等级到难度带的映射，恢复 `apps/api` 全量测试通过。

## 验收 1
### Log
- [2026-03-01 23:46] 单测通过记录：`cd apps/api && go test ./...` 通过；`cd apps/web && npm run test` 通过；`cd apps/web && npm run build` 通过。
- [2026-03-01 23:47] 构建备注：Vite 构建输出存在 `index-*.js` 超过 500 kB 的 warning，但构建成功，当前不阻塞本轮删除功能验收。
- [2026-03-01 23:48] 用户验收结论：待用户手动验证历史报告删除交互与实际数据删除效果，确认后方可进入“结束”节点。

## 结束
### Log
- [2026-03-01 23:50] 用户同意结束：“通过，合并到主分支”。
