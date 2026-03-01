# LLM 请求超时调整到 240 秒计划

> 文档类型：PLAN
> 状态：进行中
> 当前节点状态：验收
> 更新时间：2026-03-02
> 适用范围：apps/api
> 日期分支：feat/2026-03-02
> 功能分支：feat/2026-03-02-llm-timeout-240s
> Worktree 目录：/home/shuangshu/study/code/demos/ts-demo/wt-2026-03-02-llm-timeout-240s
> 关联规格文件路径：spec/2026-03-02-00/llm-timeout-240s.md
> 关联计划文件路径：plan/2026-03-02-00/llm-timeout-240s.md

## 目标与范围
- 目标：确认 LLM 批量生成超时来源，并把默认 HTTP 客户端超时从 90 秒提高到 240 秒。
- 范围：`apps/api/internal/infrastructure/llm/generator.go`、`apps/api/internal/infrastructure/llm/generator_test.go`、`apps/api/README.md`、本计划日志。
- 偏差说明：主工作目录存在未提交改动，且相关文件也在脏工作区内；本轮按隔离要求在独立 worktree 基于已提交 `main` 实施，后续如需合并到主目录，需额外处理与未提交改动的衔接。

## 架构与 API 设计
- 超时策略：
  - 保持现有 `Generator` 内部单一 `http.Client` 结构不变，仅调整默认 `Timeout` 常量到 240 秒。
  - 保持调用方式 `http.NewRequestWithContext(ctx, ...)` 不变；有效超时仍由 `min(ctx deadline, http.Client.Timeout)` 决定。
- 测试策略：
  - 为 `NewGenerator()` 增加默认超时断言测试，确保后续修改会被单测覆盖。
- 文档策略：
  - 在 `apps/api/README.md` 的变更记录中补充本轮超时调整说明，便于排查类似慢请求问题。

## 分阶段实施步骤
1. 文档立项：输入为用户提供的超时日志与 240 秒目标；创建 `spec/2026-03-02-00/llm-timeout-240s.md` 与 `plan/2026-03-02-00/llm-timeout-240s.md`，明确超时来源、范围、风险与后续验证命令；输出为可执行的开发约束。
2. 超时实现：输入为 `apps/api/internal/infrastructure/llm/generator.go` 中 `NewGenerator()` 的默认 `http.Client` 配置；将默认超时由 `90 * time.Second` 调整到 `240 * time.Second`，必要时提取常量以降低魔法数字；代码变更位置为 `apps/api/internal/infrastructure/llm/generator.go`；输出为新的默认超时上限。
3. 测试与文档联动：输入为新的超时常量；在 `apps/api/internal/infrastructure/llm/generator_test.go` 增加默认超时断言，并在 `apps/api/README.md` 记录本次变更；输出为可回归验证的行为说明。
4. 验证：输入为改造后的后端代码；执行 `cd apps/api && go test ./internal/infrastructure/llm`、`make test`、`make build`，并将结果追加写回计划日志；输出为本轮验证闭环。

## 验收标准与风险
- 验收标准：
  - `NewGenerator()` 创建的 `http.Client.Timeout` 为 240 秒。
  - 未发现额外更短的调用链路超时覆盖默认值。
  - `make test` 与 `make build` 全量通过。
- 风险：
  - 提高超时会增加失败暴露延迟。
  - 若上游网关限制低于 240 秒，客户端调大后仍可能被更上游截断。

## 分支与 Worktree 关联
- 目标合入分支：`feat/2026-03-02`
- 功能分支：`feat/2026-03-02-llm-timeout-240s`
- Worktree 目录：`/home/shuangshu/study/code/demos/ts-demo/wt-2026-03-02-llm-timeout-240s`
- 关联 PR：待创建
- 偏差说明：仓库规则要求 `feat/<date>/<featName>`，但 Git 已存在 `feat/2026-03-02` 时无法再创建同名前缀子分支；本轮采用扁平化功能分支名记录该偏差。

## 开发中问题与解决
- [2026-03-02 00:13] 通过检索确认当前超时来源为 `apps/api/internal/infrastructure/llm/generator.go` 的 `http.Client{Timeout: 90 * time.Second}`；调用链上未发现额外 `context.WithTimeout`，因此当前有效上限就是 90 秒。
- [2026-03-02 00:14] 主工作目录存在未提交改动且相关文件已被修改；本轮在独立 worktree 基于已提交代码开发，并在计划中记录后续与主目录手工衔接风险。
- [2026-03-02 00:18] clean worktree 的已提交基线与当前评测代码不一致，`assessment_service.go` 已引用 `DifficultyBand`，但 `llm.AssessmentGenerationInput` 缺少该字段；本轮补回最小兼容字段以恢复 API 编译。
- [2026-03-02 00:19] `make test` 仍受 `apps/api/internal/service` 既有失败用例阻塞，`make build` 仍受 worktree 未安装 `apps/web` 前端依赖导致的 `tsc: not found` 阻塞；两者均非本轮 240 秒超时改动直接引入。

## 结束回写
- 待用户明确同意结束后填写。

## 需求设计
### Log
- [2026-03-02 00:13] 基于超时日志立项，确认目标为把 LLM 默认请求超时从 90 秒调整到 240 秒，并先排除调用链上是否存在更短 context 限制。

## 开发 1
### Log
- [2026-03-02 00:14] 进入开发阶段，准备修改 `generator.go` 默认超时并补充对应单测与 README 记录。
- [2026-03-02 00:16] 已将 `NewGenerator()` 的默认 HTTP 请求超时从 90 秒提升到 240 秒，并提取 `defaultLLMRequestTimeout` 常量。
- [2026-03-02 00:16] 已在 `generator_test.go` 增加默认超时断言测试，在 `apps/api/README.md` 补充本轮变更记录。
- [2026-03-02 00:18] 为兼容当前已提交代码中的评测调用链，补回 `AssessmentGenerationInput.DifficultyBand` 字段，避免 API 构建直接失败。

## 验收 1
### Log
- [2026-03-02 00:14] 预留节点，待执行测试与构建后仅追加记录。
- [2026-03-02 00:18] 单元测试通过记录：`cd apps/api && go test ./internal/infrastructure/llm` 通过。
- [2026-03-02 00:19] API 构建通过记录：`cd apps/api && go build ./...` 通过。
- [2026-03-02 00:19] 全量回归结果：执行 `make test` 失败，阻塞点为 `apps/api/internal/service` 既有失败用例，包括 `TestAssessmentFlow`、`TestAssessmentStartUsesQuestionBankWithoutLLMCall`、`TestAssessmentAdaptiveFlowRaisesDifficultyAfterStrongGroup`、`TestAssessmentAdaptiveFlowDoesNotReuseQuestionsWithinSameSession`。
- [2026-03-02 00:19] 全量构建结果：执行 `make build` 时 API 构建已通过，但 `apps/web` 因当前 worktree 未安装前端依赖导致 `tsc: not found`，故未完成仓库级全量构建。
- [2026-03-02 00:19] 用户验收结论：待用户确认是否接受“先仅交付 240 秒超时调整，后续再处理既有测试基线与前端依赖环境问题”，尚未进入结束节点。
- [2026-03-02 00:24] 用户要求先执行合入；本轮仅将功能分支合入日期分支 `feat-20260302`，不直接合入 `main`，并保留上述验证阻塞记录。
