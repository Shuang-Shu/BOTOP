# API 模块

> 文档类型：README
> 状态：已完成
> 更新时间：2026-03-01
> 适用范围：apps/api

## 目标与范围
- 提供 BOTOP MVP 后端能力。
- 当前聚焦目标创建、基线测评会话、基线查询，以及可扩展的分层架构。
  - 测评题集由 LLM 动态生成，用户只指定最低题量（最低 30 题），实际建议上限由模型规划。
  - 提供 OpenAI/Anthropic 模型参数配置并持久化。

## 架构与 API 设计
- 架构：`handler -> service -> repository(interface) -> gorm(sqlite impl)`。
- 接口：
  - `POST /api/v1/goals`
  - `GET /api/v1/goals?userId=<id>`
  - `POST /api/v1/assessments`
  - `GET /api/v1/assessments/{id}/progress`
  - `POST /api/v1/assessments/{id}/answers`
  - `GET /api/v1/baselines/{userId}`
  - `GET /api/v1/baseline-reports/{userId}`
  - `DELETE /api/v1/baseline-reports/{sessionId}`
  - `GET /api/v1/settings/llm`
  - `GET /api/v1/settings/llm/system?provider=<openai|anthropic>`
  - `PUT /api/v1/settings/llm`
  - `POST /api/v1/settings/llm/test`
  - 设置语义：
    - `GET /api/v1/settings/llm` 返回 `apiKeyConfigured`，不返回明文 `apiKey`。
    - `GET /api/v1/settings/llm/system?provider=openai` 返回服务端 OpenAI 环境预设，供前端显式读取。
    - `PUT /api/v1/settings/llm` 与 `POST /api/v1/settings/llm/test` 在 `apiKey` 为空字符串时会复用已保存密钥。
    - `GET /api/v1/baseline-reports/{userId}` 返回结构化长期基线报告历史列表，按测评会话保留记录，包含 `sessionId`、`domain`、`topics[]`、topic 分数、置信度、证据数、摘要等字段。
    - `DELETE /api/v1/baseline-reports/{sessionId}` 按单条 `sessionId` 精确删除历史结构化报告，同时清理关联 topic 明细；不影响当前 `baseline` 记录或其他历史会话。
    - `GET /api/v1/assessments/{id}/progress` 与答题提交结果会额外返回 `minQuestionCount`、`confidence`、`canStopEarly`、`groupLoadStates` 等动态测评字段，供前端展示题组缓冲窗口。
    - `POST /api/v1/assessments/{id}/answers` 现在会校验 `optionId` 必须是题目真实选项之一，或前端保留值 `__uncertain__`；后者表示用户标记“不确定”，会推进流程但不会增加正确数。
- 数据库：SQLite（自动迁移 `goals` 表）。

## 使用方式（启动/构建/配置)
- 启动：`go run ./cmd/server`
- 测试：`go test ./...`
- 配置：
  - `API_ADDR`（默认 `:24657`）
  - `SQLITE_PATH`（默认：从仓库根目录启动时使用 `apps/api/botop.db`；从 `apps/api` 目录启动时使用 `./botop.db`）
  - `LOG_LEVEL`（日志级别，可选值：`debug`、`info`、`warn`、`error`，默认 `info`）
  - `OPENAI_STYLE_BASE_URL` / `OPENAI_STYLE_API_KEY` / `OPENAI_STYLE_MODEL`（OpenAI 场景“读取系统预设值”默认读取；兼容旧变量 `OPENAI_BASE_URL` / `OPENAI_API_KEY` / `OPENAI_MODEL`）
  - `ANTHROPIC_BASE_URL` / `MODEL_ID` / `ANTHROPIC_API_KEY`（可用于 LLM 设置预填）

## 验收标准与风险
- 验收标准：服务可启动，API 可用，测试通过。
- 风险：SQLite 并发写入限制，后续可切换到 MySQL/PostgreSQL 实现。

## 变更记录
- 2026-02-23：完成 Go/GORM/SQLite 基础 API。
- 2026-02-23：新增测评会话与基线接口（开始测评、提交答案、查询基线）。
- 2026-02-23：新增 LLM 设置持久化与动态题集生成（OpenAI/Anthropic）。
- 2026-02-24：修复 Anthropic 测试连接请求，改为 `POST /v1/messages` 并补全最小请求体与单测。
- 2026-02-24：测评题集改为分批生成（每批 10 题）并统一题目 ID；升级 LLM 结构化输出协议（`assessment.v1`）以稳定解析为评测题。
- 2026-02-24：测评启动改为异步生成，新增 `GET /api/v1/assessments/{id}/progress` 返回真实生成进度（generated/total/progress/status）。
- 2026-02-24：新增题库缓存（SQLite `assessment_question_bank`）：测评优先复用历史题，不足再调用 LLM 并回填入库，减少重复请求。
- 2026-03-01：修复设置接口敏感信息泄漏；空 `apiKey` 保存/测试时改为保留现有密钥；统一默认 SQLite 路径避免不同启动目录读写不同数据库。
- 2026-03-01：新增系统预设读取接口，默认支持 OpenAI 环境变量 `OPENAI_STYLE_BASE_URL`、`OPENAI_STYLE_API_KEY`、`OPENAI_STYLE_MODEL` 的显式读取，并兼容旧变量 `OPENAI_BASE_URL`、`OPENAI_API_KEY`、`OPENAI_MODEL`。
- 2026-03-01：OpenAI 测试连接改为调用最小 `POST /chat/completions` 探活，不再依赖兼容性较差的 `GET /models`。
- 2026-03-02：LLM 默认 HTTP 请求超时从 90 秒提高到 240 秒；当前未额外设置更短的生成链路 context deadline，慢响应模型将以 240 秒作为客户端上限。
- 2026-03-01：结构化长期基线报告改为按测评会话保留历史记录，不再按 `userId + domain` 覆盖；查询接口 `GET /api/v1/baseline-reports/{userId}` 可返回历史报告列表，`GET /api/v1/baselines/{userId}` 继续返回各领域当前知识水平。
- 2026-03-01：测评流程改为真正的 5 题一组自适应状态机：启动时仅生成首组，组末按正确率 `>=80% / <=40% / 其余` 升难度、降难度或维持难度，并即时生成下一组题。
- 2026-03-01：为评测启动链路补充性能诊断日志：后端会记录异步启动受理、题库命中、批次准备、单次 LLM 请求、JSON 修复与首批就绪耗时，便于定位“开始测评”阶段的主要耗时环节。
- 2026-03-01：修复测评在第 2 组后因 `GeneratedCount` 未持久化而重复卡组的问题；后端现在会在每轮追加题目后同步回写批次计数。
- 2026-03-01：收紧 LLM 题目生成约束并新增基础质量校验，拦截“正确答案明显最长/最完整”“选项长度严重失衡”“以上都对/错”这类显性泄题模式。
- 2026-03-01：修复题库复用导致的同会话重复出题：批次准备现在会排除当前 session 已出现过的题目，必要时用 LLM 补足唯一题，避免后续分组继续捞回上一组题。
- 2026-03-01：基线结果等级从粗粒度三级扩展为“新人 / 进阶 / 高级 / 顶尖”四个顶级层级，并细分为 16 档子等级；后端会直接返回如 `新人·一阶`、`顶尖·四阶` 这类细粒度等级结果。
- 2026-03-01：测评题量改为动态模式：启动时由 LLM 规划建议上限、用户只提供最低题量；达到最低题量后，系统在每个 5 题组边界基于 topic 证据、最近正确率和稳定组状态评估是否提前结束，并以双缓冲方式后台预取下一组。
- 2026-03-01：未来题组 `loading` 状态改为以后端真实预取状态返回，不再由前端长期猜测；题库复用会优先排除该用户已做过的题，并为每道题保留精细等级字段，目标等级输入也统一规范到系统 16 档等级体系。
- 2026-03-01：答题提交新增保留值 `__uncertain__` 支持前端“不确定”按钮；服务层同时收紧 `optionId` 校验，拒绝不属于当前题目的任意字符串提交。
- 2026-03-01：加固测评题 JSON 本地修复：新增对字符串内部未转义双引号的启发式转义，并在解析失败日志中附带附近上下文片段，便于定位 OpenAI-style 模型返回的坏 JSON。
- 2026-03-02：引入结构化日志（`log/slog`）：在 handler/service 层关键位置添加 JSON 格式日志，记录请求链路、业务状态变更、错误上下文，提升生产环境可观测性；日志级别通过环境变量 `LOG_LEVEL` 控制（默认 `info`）。
- 2026-03-01：新增 `DELETE /api/v1/baseline-reports/{sessionId}`，支持按单条历史评测会话删除结构化报告，并同步清理关联 topic 明细；同时修复 16 档等级到难度带的映射，避免“新人/高级”目标被错误归到 `intermediate`。
