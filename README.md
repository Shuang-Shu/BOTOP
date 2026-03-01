# BOTOP Web Monorepo

> 文档类型：README
> 状态：已完成
> 更新时间：2026-03-01
> 适用范围：project-wide

## 目标与范围
- 本仓库实现 BOTOP 的 Web 首期工程基础：前端 `TypeScript + React` 与后端 `Go + GORM + SQLite`。
- 当前交付聚焦 MVP 的“目标设定”能力与可扩展架构，为后续测评、路径生成、掌握度验证模块预留接口。

## 架构与 API 设计
- 前端：`apps/web`，采用 Vite、React Router、TanStack Query、Zustand、Zod。
- 后端：`apps/api`，采用分层架构（handler/service/repository），通过 `Repository Interface + GORM` 解耦存储。
- 数据：MVP 阶段使用 SQLite；后续可在不改业务层的情况下切换 MySQL/PostgreSQL。
- 当前 API：
  - `GET /healthz`
  - `POST /api/v1/goals`
  - `GET /api/v1/goals?userId=<id>`
  - `POST /api/v1/assessments`
  - `POST /api/v1/assessments/{id}/answers`
  - `GET /api/v1/baselines/{userId}`
  - `GET /api/v1/baseline-reports/{userId}`
  - `GET /api/v1/settings/llm`
  - `GET /api/v1/settings/llm/system?provider=openai`
  - `PUT /api/v1/settings/llm`
  - `POST /api/v1/settings/llm/test`
  - 说明：`GET /api/v1/settings/llm` 不再返回明文 `apiKey`，而是通过 `apiKeyConfigured` 标记是否已配置；`PUT /api/v1/settings/llm` 中若 `apiKey=""`，会保留已有密钥不覆盖；`GET /api/v1/baseline-reports/{userId}` 返回按测评会话保留的历史结构化报告，`GET /api/v1/baselines/{userId}` 返回各领域当前知识水平。

## 使用方式（启动/构建/配置)
- 环境：Node.js 20+、Go 1.23+
- 前端：
  - `cd apps/web`
  - `cp .env.example .env`
  - `npm install`
  - `npm run dev`
- 后端：
  - `cd apps/api`
  - `go mod tidy`
  - `go run ./cmd/server`
- 一体化命令：
  - 根目录执行 `make test` / `make build`
  - 启动前端：`make start-fe`
  - 启动后端：`make start-be`
  - 同时启动：`make start-all`
  - 停止前端：`make stop-fe`
  - 停止后端：`make stop-be`
  - 全部停止：`make stop-all`
  - 查看状态：`make status`
  - 启动日志：后端 `./.run/be.log`，前端 `./.run/fe.log`
  - 说明：`make start-be` 会等待 `http://127.0.0.1:24657/healthz` 就绪后再返回；首次启动可能较慢（编译 sqlite3）。

## 验收标准与风险
- 验收标准：
  - 前后端均可启动。
  - 可通过前端页面创建目标并查询目标列表。
  - 后端单元测试通过。
- 风险：
  - SQLite 并发写能力有限；高并发阶段需迁移更强关系型数据库。
  - 当前仅实现 MVP 子集，未覆盖测评/路径/掌握度完整闭环。

## 变更记录
- 2026-02-23：初始化前后端工程，落地 `SQLite + GORM` 解耦方案与目标管理接口。
- 2026-02-23：新增 Makefile 进程管理命令（start/stop/status）。
- 2026-02-23：完成需求 1（测评会话），创建目标后自动进入答题并产出基线摘要。
- 2026-02-23：新增 LLM 驱动测评题集与模型设置持久化（OpenAI/Anthropic，最低题量>=30）。
- 2026-03-01：修复 LLM 设置接口明文返回密钥的问题；统一后端默认 SQLite 路径；前端补充测评启动失败提示与设置页密钥保留提示。
- 2026-03-01：设置页在 OpenAI 场景下新增“读取系统预设值”按钮，默认读取服务端环境变量 `OPENAI_STYLE_BASE_URL`、`OPENAI_STYLE_API_KEY`、`OPENAI_STYLE_MODEL` 到表单，并兼容旧变量 `OPENAI_BASE_URL`、`OPENAI_API_KEY`、`OPENAI_MODEL`。
- 2026-03-01：测评完成后新增长期、分 topic 的结构化基线报告持久化与查询接口 `GET /api/v1/baseline-reports/{userId}`；前端测评页同步展示 topic 级得分、置信度和证据数。
- 2026-03-01：结构化基线报告改为按测评会话保留历史记录；目标页新增“当前知识水平”和“历史评测报告”查看区块。
- 2026-03-01：测评流程改为真正的 5 题一组自适应调难度，首组完成后按组正确率即时生成下一组并调整难度。
- 2026-03-01：历史评测报告入口调整为 `domain` 级详情页，目标历史卡片提供多动作按钮，避免首页混排多个领域的长报告。
- 2026-03-01：基线结果等级升级为 16 档子等级体系，按“新人 / 进阶 / 高级 / 顶尖”四大层级细分，前后端统一展示细粒度结果。
- 2026-03-01：测评题量改为“最低题量 + LLM 建议上限”的动态模式；达到最低题量后，系统会按 5 题组边界评估置信度并可提前结束，答题页同步展示双缓冲的未来 5 组加载状态。
