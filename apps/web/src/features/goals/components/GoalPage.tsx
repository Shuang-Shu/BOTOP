import { z } from "zod";
import { type FormEvent, useState } from "react";
import { useNavigate } from "react-router-dom";
import { getAssessmentProgress } from "@/features/goals/api/assessmentApi";
import { useBaselines, useStartAssessment } from "@/features/goals/hooks/useAssessment";
import { useCreateGoal, useDeleteGoal, useGoals } from "@/features/goals/hooks/useGoals";
import { useGoalDraftStore } from "@/features/goals/state/goalDraftStore";
import type { Goal } from "@/features/goals/types/goal";
import {
  composeAssessmentLevel,
  formatAssessmentLevel,
  getAssessmentLevelOptions,
  getAssessmentLevelStageOptions,
  getAssessmentLevelTheme,
  getAssessmentLevelTierOptions,
  splitAssessmentLevel
} from "@/features/goals/utils/level";
import { getGoalHistoryCardGradient } from "@/features/goals/utils/goalHistoryCardGradient";
import { getGoalHistoryLevelSummary } from "@/features/goals/utils/goalHistoryLevelSummary";
import { HTTPError } from "@/shared/api/httpClient";

const assessmentLevelOptions = getAssessmentLevelOptions();
const assessmentLevelSet = new Set<string>(assessmentLevelOptions);
const assessmentLevelTiers = getAssessmentLevelTierOptions();

const goalSchema = z.object({
  userId: z.string().min(1),
  domain: z.string().min(1),
  targetLevel: z.string().refine((value) => assessmentLevelSet.has(value), "请选择系统等级"),
  assessmentCount: z.number().int().min(30),
  cycleDays: z.number().int().positive(),
  dailyMinutes: z.number().int().positive().max(1440),
  learningIntent: z.string()
});

export function GoalPage() {
  const navigate = useNavigate();
  const { draft, update, reset } = useGoalDraftStore();
  const createMutation = useCreateGoal(draft.userId);
  const deleteGoalMutation = useDeleteGoal(draft.userId);
  const startAssessmentMutation = useStartAssessment();
  const goalsQuery = useGoals(draft.userId);
  const baselinesQuery = useBaselines(draft.userId);
  const [generationProgress, setGenerationProgress] = useState(0);
  const [activeGenerationTarget, setActiveGenerationTarget] = useState<"create" | number | null>(null);
  const [submitError, setSubmitError] = useState("");
  const goals = goalsQuery.data?.items ?? [];
  const baselines = baselinesQuery.data?.items ?? [];
  const totalGoals = goals.length;
  const avgMinutes = totalGoals === 0 ? 0 : Math.round(goals.reduce((sum, item) => sum + item.dailyMinutes, 0) / totalGoals);
  const isGenerating = activeGenerationTarget !== null;
  const isCreateGenerating = activeGenerationTarget === "create";
  const selectedTargetLevel = splitAssessmentLevel(draft.targetLevel);
  const summaryTheme = getAssessmentLevelTheme(selectedTargetLevel.label);
  const assessmentLevelStages = getAssessmentLevelStageOptions(selectedTargetLevel.tier);
  const targetSnapshot = [
    draft.domain || "待填写领域",
    selectedTargetLevel.label,
    `最低 ${draft.assessmentCount} 题`,
    `${draft.cycleDays} 天`,
    `${draft.dailyMinutes} 分钟/天`
  ].join(" · ");

  const getGoalBaseline = (goal: Goal) => {
    return baselines.find((b) => b.domain.trim().toLowerCase() === goal.domain.trim().toLowerCase());
  };

  const startAndNavigate = async (payload: {
    userId: string;
    domain: string;
    targetLevel: string;
    learningIntent: string;
    questionCount: number;
  }, generationTarget: "create" | number) => {
    setActiveGenerationTarget(generationTarget);
    setGenerationProgress(0);
    setSubmitError("");
    try {
      const started = await startAssessmentMutation.mutateAsync(payload);
      const sessionId = started.sessionId;

      while (true) {
        const progress = await getAssessmentProgress(sessionId);
        setGenerationProgress(progress.progress);

        if (progress.status === "failed") {
          throw new Error(progress.error || "题目生成失败");
        }
        if (progress.status === "ready" && progress.question) {
          setGenerationProgress(100);
          const query = new URLSearchParams({
            userId: payload.userId,
            domain: payload.domain,
            question: encodeURIComponent(JSON.stringify(progress.question)),
            progress: "0",
            total: String(progress.total),
            minQuestionCount: String(progress.minQuestionCount),
            generatedCount: String(progress.generated),
            confidence: String(progress.confidence),
            canStopEarly: String(progress.canStopEarly)
          });
          navigate(`/assessments/${sessionId}?${query.toString()}`);
          return;
        }

        await new Promise((resolve) => window.setTimeout(resolve, 500));
      }
    } catch (error) {
      setSubmitError(toUserFacingError(error));
      throw error;
    } finally {
      setActiveGenerationTarget(null);
    }
  };

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault();

    const parsed = goalSchema.safeParse({
      ...draft,
      targetLevel: selectedTargetLevel.label
    });
    if (!parsed.success) {
      setSubmitError("请完整填写目标信息，且最低题量不能低于 30。");
      return;
    }

    try {
      await createMutation.mutateAsync(parsed.data);
      await startAndNavigate({
        userId: parsed.data.userId,
        domain: parsed.data.domain,
        targetLevel: parsed.data.targetLevel,
        learningIntent: parsed.data.learningIntent,
        questionCount: parsed.data.assessmentCount
      }, "create");

      reset();
    } catch {
      // Error state is already mapped to submitError in startAndNavigate.
    }
  };

  const onStartFromHistory = async (goal: Goal) => {
    try {
      await startAndNavigate({
        userId: goal.userId,
        domain: goal.domain,
        targetLevel: goal.targetLevel,
        learningIntent: goal.learningIntent,
        questionCount: goal.assessmentCount
      }, goal.id);
    } catch {
      // Error state is already mapped to submitError in startAndNavigate.
    }
  };

  const openGoalInsight = (goal: Goal, section: "baseline" | "reports") => {
    const query = new URLSearchParams({
      userId: goal.userId,
      section
    });
    navigate(`/goals/${goal.id}/report?${query.toString()}`);
  };

  const handleDeleteGoal = async (goal: Goal) => {
    if (!window.confirm(`确认删除目标"${goal.domain}"？该操作不可恢复。`)) {
      return;
    }
    try {
      await deleteGoalMutation.mutateAsync(goal.id);
    } catch (error) {
      setSubmitError(`删除失败：${error instanceof Error ? error.message : "未知错误"}`);
    }
  };

  return (
    <main className="layout layout-wide">
      <section className="hero">
        <p className="hero-badge">BOTOP · 学习启动台</p>
        <h1>从目标到测评，一步进入你的学习闭环</h1>
        <p>先定义目标，再用测评锁定知识基线。你提交后会立即进入题目流。</p>
        <div className="action-row">
          <button className="secondary-btn" type="button" onClick={() => navigate("/settings")}>
            打开模型设置
          </button>
        </div>
        <div className="metric-row">
          <article className="metric-card">
            <span>历史目标</span>
            <strong>{totalGoals}</strong>
          </article>
          <article className="metric-card">
            <span>平均日投入</span>
            <strong>{avgMinutes} 分钟</strong>
          </article>
          <article className="metric-card">
            <span>当前用户</span>
            <strong>{draft.userId || "-"}</strong>
          </article>
        </div>
      </section>

      <section className="workbench">
        <section className="card goal-setup-card">
          <div className="card-header">
            <h2>目标设定</h2>
            <p>提交后自动进入测评</p>
          </div>
          <form className="goal-form" onSubmit={onSubmit}>
            <div className={`goal-form-summary goal-form-summary-tier-${summaryTheme}`} aria-live="polite">
              <span>提交摘要</span>
              <strong>{selectedTargetLevel.label}</strong>
              <p>{targetSnapshot}</p>
            </div>

            <section className="goal-form-section">
              <div className="goal-form-section-head">
                <strong>基础信息</strong>
                <p>先确认用户和学习领域，后续历史与当前水平都会按这两个维度关联。</p>
              </div>
              <div className="grid grid-two goal-form-grid">
                <label>
                  用户 ID
                  <input value={draft.userId} onChange={(e) => update({ userId: e.target.value })} />
                </label>

                <label>
                  学习领域
                  <input value={draft.domain} onChange={(e) => update({ domain: e.target.value })} />
                </label>
              </div>
            </section>

            <section className="goal-form-section">
              <div className="goal-form-section-head">
                <strong>目标与测评参数</strong>
                <p>系统会按目标等级对齐题目难度，并在基线测试阶段优先复用匹配题库。</p>
              </div>
              <div className="grid grid-two goal-form-grid">
                <div className="goal-level-picker">
                  <label>
                    目标段位
                    <select
                      value={selectedTargetLevel.tier}
                      onChange={(e) => update({ targetLevel: composeAssessmentLevel(e.target.value, selectedTargetLevel.stage) })}
                    >
                      {assessmentLevelTiers.map((option) => (
                        <option key={option} value={option}>
                          {option}
                        </option>
                      ))}
                    </select>
                  </label>
                  <label>
                    子阶
                    <select
                      value={selectedTargetLevel.stage}
                      onChange={(e) => update({ targetLevel: composeAssessmentLevel(selectedTargetLevel.tier, e.target.value) })}
                    >
                      {assessmentLevelStages.map((option) => (
                        <option key={option} value={option}>
                          {option}
                        </option>
                      ))}
                    </select>
                  </label>
                </div>

                <label>
                  最低题量（至少 30）
                  <input
                    type="number"
                    min={30}
                    value={draft.assessmentCount}
                    onChange={(e) => update({ assessmentCount: Number(e.target.value) })}
                  />
                </label>

                <label>
                  周期（天）
                  <input
                    type="number"
                    min={1}
                    value={draft.cycleDays}
                    onChange={(e) => update({ cycleDays: Number(e.target.value) })}
                  />
                </label>

                <label>
                  每日学习（分钟）
                  <input
                    type="number"
                    min={1}
                    max={1440}
                    value={draft.dailyMinutes}
                    onChange={(e) => update({ dailyMinutes: Number(e.target.value) })}
                  />
                </label>
              </div>
            </section>

            <section className="goal-form-section">
              <div className="goal-form-section-head">
                <strong>学习意图</strong>
                <p>用一句话描述这轮学习要解决什么，便于后续报告保持上下文一致。</p>
              </div>
              <label>
                学习意图
                <textarea value={draft.learningIntent} onChange={(e) => update({ learningIntent: e.target.value })} />
              </label>
            </section>

            <div className="goal-submit-bar">
              <p className="goal-submit-hint">提交后会立刻进入基线测试，首题就按当前目标等级开始对齐。</p>
              <button className="primary-btn goal-submit-btn" type="submit" disabled={createMutation.isPending || startAssessmentMutation.isPending || isGenerating}>
                {createMutation.isPending || isCreateGenerating ? "提交中..." : "创建目标并开始测评"}
              </button>
            </div>
            {isCreateGenerating && (
              <div className="progress-wrap">
                <div className="progress-track">
                  <div className="progress-fill" style={{ width: `${generationProgress}%` }} />
                </div>
                <span className="muted">
                  AI 分批生成题目中（真实进度）... {generationProgress}%
                </span>
              </div>
            )}
            {submitError && <p className="error-text">{submitError}</p>}
          </form>
        </section>

        <section className="card">
          <div className="card-header">
            <h2>目标历史</h2>
            <p>用于快速回看你的学习方向</p>
          </div>
          {goalsQuery.isLoading && <p className="muted">加载中...</p>}
          {goalsQuery.isError && <p className="error-text">加载失败，请确认后端服务已启动。</p>}
          {goals.length === 0 && <p className="muted">暂无目标，先创建你的第一个目标。</p>}
          <ul className="goal-list">
            {goals.map((goal) => {
              const baseline = getGoalBaseline(goal);
              const levelSummary = getGoalHistoryLevelSummary(baseline?.level, goal.targetLevel);
              const goalGradient = getGoalHistoryCardGradient(baseline?.level, goal.targetLevel);

              return (
                <li key={goal.id} className="goal-item goal-history-item" style={{ background: goalGradient }}>
                  <button className="goal-delete-btn" type="button" onClick={() => handleDeleteGoal(goal)} disabled={deleteGoalMutation.isPending} title="删除目标">
                    <svg width="16" height="16" viewBox="0 0 16 16" fill="none" xmlns="http://www.w3.org/2000/svg">
                      <path d="M2 4h12M5.333 4V2.667a1.333 1.333 0 0 1 1.334-1.334h2.666a1.333 1.333 0 0 1 1.334 1.334V4m2 0v9.333a1.333 1.333 0 0 1-1.334 1.334H4.667a1.333 1.333 0 0 1-1.334-1.334V4h9.334Z" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"/>
                    </svg>
                  </button>
                  <div className="goal-history-main">
                    <div className="goal-history-copy">
                      <strong>{goal.domain}</strong>
                      <p>最低 {goal.assessmentCount} 题</p>
                    </div>
                    <div className="goal-level-band" aria-label={`当前水平 ${levelSummary.currentLabel}，目标水平 ${levelSummary.targetLabel}`}>
                      <div className="goal-level-chip">
                        <span>当前水平</span>
                        <strong>{levelSummary.currentLabel}</strong>
                      </div>
                      <div className="goal-level-chip goal-level-chip-target">
                        <span>目标水平</span>
                        <strong>{levelSummary.targetLabel}</strong>
                      </div>
                    </div>
                  </div>
                  <div className="goal-meta goal-history-meta">
                    <span>{goal.cycleDays} 天</span>
                    <span>{goal.dailyMinutes} 分钟/天</span>
                    <div className="goal-action-cluster">
                      <button className="secondary-btn" type="button" disabled={startAssessmentMutation.isPending || isGenerating} onClick={() => onStartFromHistory(goal)}>
                        {activeGenerationTarget === goal.id ? "生成中..." : "开始测评"}
                      </button>
                      <button className="ghost-btn" type="button" onClick={() => openGoalInsight(goal, "baseline")}>
                        当前水平
                      </button>
                      <button className="ghost-btn" type="button" onClick={() => openGoalInsight(goal, "reports")}>
                        历史报告
                      </button>
                    </div>
                  </div>
                </li>
              );
            })}
          </ul>
        </section>

        <section className="card">
          <div className="card-header">
            <h2>当前知识水平</h2>
            <p>按领域查看当前最新等级与得分</p>
          </div>
          {!draft.userId && <p className="muted">先填写用户 ID 以加载当前知识水平。</p>}
          {draft.userId && baselinesQuery.isLoading && <p className="muted">加载中...</p>}
          {draft.userId && baselinesQuery.isError && <p className="error-text">当前知识水平加载失败。</p>}
          {draft.userId && (baselinesQuery.data?.items.length ?? 0) === 0 && <p className="muted">暂无基线记录，先完成一次测评。</p>}
          <ul className="goal-list">
            {baselinesQuery.data?.items.map((item) => (
              <li className="goal-item" key={`${item.userId}-${item.domain}`}>
                <div>
                  <strong>{item.domain}</strong>
                  <p>{formatAssessmentLevel(item.level)}</p>
                  <p className="muted">更新于 {formatDateTime(item.updatedAt)}</p>
                </div>
                <div className="goal-meta">
                  <span>当前得分 {item.score}</span>
                </div>
              </li>
            ))}
          </ul>
        </section>

        <section className="card insight-bridge-card">
          <div className="card-header">
            <h2>领域报告入口</h2>
            <p>从“目标历史”进入每个领域的独立知识画像页，查看当前水平与历史评测报告。</p>
          </div>
          <div className="insight-bridge-copy">
            <strong>报告已经切到二级页面</strong>
            <p>避免首页同时堆叠多个 domain 的长报告，信息入口统一收敛到对应目标卡片。</p>
          </div>
          <a href="https://deerflow.tech" target="_blank" rel="noreferrer" className="deerflow-signature">
            Created By Deerflow
          </a>
        </section>
      </section>
    </main>
  );
}

function toUserFacingError(error: unknown) {
  if (error instanceof HTTPError) {
    if (error.code === "llm_not_configured") {
      return "测评启动失败：请先在模型设置页保存可用的模型配置。";
    }
    if (error.code === "assessment_not_found") {
      return "测评会话不存在，请重新发起。";
    }
    return `测评启动失败：${error.message}`;
  }
  if (error instanceof Error) {
    if (error.message.includes("Failed to fetch")) {
      return "测评启动失败：后端未启动或接口地址不可达。";
    }
    if (error.message.includes("unexpected end of JSON input")) {
      return "测评启动失败：模型返回的数据无法解析，请检查 provider、base URL 和 model 是否兼容。";
    }
    return `测评启动失败：${error.message}`;
  }
  return "测评启动失败：发生未知错误。";
}

function formatDateTime(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return value;
  }
  return date.toLocaleString("zh-CN", {
    hour12: false
  });
}
