import { useMemo, useState } from "react";
import { useParams, useSearchParams } from "react-router-dom";
import { useBaselineReports, useBaselines, useSubmitAnswer } from "@/features/goals/hooks/useAssessment";
import { ASSESSMENT_UNCERTAIN_OPTION_ID } from "@/features/goals/types/assessment";
import type {
  AssessmentGroupLoadState,
  AssessmentQuestion,
  Baseline,
  BaselineReport
} from "@/features/goals/types/assessment";
import { resolveAssessmentAnswerFeedback, type AssessmentAnswerFeedbackStatus } from "@/features/goals/utils/assessmentAnswerFeedback";
import { shuffleAssessmentQuestionOptions } from "@/features/goals/utils/assessmentQuestion";
import { resolveAssessmentGroupLoadStates } from "@/features/goals/utils/assessmentProgress";
import { filterBaselineReportsByDomain, filterBaselinesByDomain } from "@/features/goals/utils/assessmentResults";
import { formatAssessmentLevel } from "@/features/goals/utils/level";

const ASSESSMENT_ANSWER_FEEDBACK_DELAY_MS = 450;

type AssessmentState = {
  question: AssessmentQuestion;
  progress: number;
  total: number;
  minQuestionCount: number;
  generatedCount: number;
  correctCount: number;
  currentDifficulty?: "foundation" | "intermediate" | "advanced";
  stableGroupCount: number;
  confidence: number;
  canStopEarly: boolean;
  groupLoadStates: AssessmentGroupLoadState[];
};

function formatDifficultyLabel(value?: string) {
  switch (value) {
    case "foundation":
      return "foundation";
    case "advanced":
      return "advanced";
    default:
      return "intermediate";
  }
}

function formatGroupStatusLabel(status: AssessmentGroupLoadState["status"]) {
  switch (status) {
    case "current":
      return "当前";
    case "loaded":
      return "已加载";
    case "loading":
      return "加载中";
    default:
      return "未加载";
  }
}

function formatAnswerFeedbackLabel(status: AssessmentAnswerFeedbackStatus) {
  switch (status) {
    case "correct":
      return "回答正确";
    case "uncertain":
      return "已标记不确定";
    default:
      return "回答错误";
  }
}

export function AssessmentPage() {
  const { sessionId = "" } = useParams();
  const [searchParams] = useSearchParams();

  const userId = searchParams.get("userId") ?? "";
  const domain = searchParams.get("domain") ?? "";
  const firstQuestion = searchParams.get("question");

  const initialQuestion = useMemo<AssessmentQuestion | null>(() => {
    if (!firstQuestion) return null;
    try {
      return shuffleAssessmentQuestionOptions(JSON.parse(decodeURIComponent(firstQuestion)) as AssessmentQuestion);
    } catch {
      return null;
    }
  }, [firstQuestion]);

  const [state, setState] = useState<AssessmentState | null>(
    initialQuestion
      ? {
          question: initialQuestion,
          progress: Number(searchParams.get("progress") ?? 0),
          total: Number(searchParams.get("total") ?? 0),
          minQuestionCount: Number(searchParams.get("minQuestionCount") ?? searchParams.get("total") ?? 0),
          generatedCount: Number(searchParams.get("generatedCount") ?? 0),
          correctCount: Number(searchParams.get("correctCount") ?? 0),
          currentDifficulty: initialQuestion.difficulty,
          stableGroupCount: 0,
          confidence: Number(searchParams.get("confidence") ?? 0),
          canStopEarly: searchParams.get("canStopEarly") === "true",
          groupLoadStates: resolveAssessmentGroupLoadStates({
            progress: Number(searchParams.get("progress") ?? 0),
            total: Number(searchParams.get("total") ?? 0),
            generatedCount: Number(searchParams.get("generatedCount") ?? 0)
          })
        }
      : null
  );
  const [selectedOption, setSelectedOption] = useState<string>("");
  const [answerFeedback, setAnswerFeedback] = useState<AssessmentAnswerFeedbackStatus | null>(null);
  const [result, setResult] = useState<Baseline | null>(null);
  const [report, setReport] = useState<BaselineReport | null>(null);

  const submitMutation = useSubmitAnswer(sessionId);
  const baselinesQuery = useBaselines(userId);
  const baselineReportsQuery = useBaselineReports(userId);
  const domainBaselines = useMemo(() => filterBaselinesByDomain(baselinesQuery.data?.items, domain), [baselinesQuery.data?.items, domain]);
  const domainReports = useMemo(() => filterBaselineReportsByDomain(baselineReportsQuery.data?.items, domain), [baselineReportsQuery.data?.items, domain]);

  if (!state) {
    return (
      <main className="layout layout-wide">
        <section className="card">
          <h1>测评会话不可用</h1>
          <p className="muted">请从目标页面重新发起测评。</p>
        </section>
      </main>
    );
  }

  const submitAnswer = async (optionId: string, intent: "selected" | "uncertain") => {
    const response = await submitMutation.mutateAsync({
      questionId: state.question.id,
      optionId
    });
    const feedback = resolveAssessmentAnswerFeedback(state.correctCount, response.correctCount, intent);

    setAnswerFeedback(feedback);
    await new Promise<void>((resolve) => {
      window.setTimeout(resolve, ASSESSMENT_ANSWER_FEEDBACK_DELAY_MS);
    });
    setAnswerFeedback(null);

    if (response.completed && response.baseline) {
      setResult(response.baseline);
      setReport(response.report ?? null);
      setSelectedOption("");
      setState((prev) =>
        prev
          ? {
              ...prev,
              progress: response.progress,
              total: response.total,
              minQuestionCount: response.minQuestionCount,
              generatedCount: response.generatedCount,
              correctCount: response.correctCount,
              currentDifficulty: response.currentDifficulty,
              stableGroupCount: response.stableGroupCount,
              confidence: response.confidence,
              canStopEarly: response.canStopEarly,
              groupLoadStates: resolveAssessmentGroupLoadStates({
                progress: response.progress,
                total: response.total,
                generatedCount: response.generatedCount,
                groupLoadStates: response.groupLoadStates
              })
            }
          : prev
      );
      return;
    }

    if (response.question) {
      setState({
        question: shuffleAssessmentQuestionOptions(response.question),
        progress: response.progress,
        total: response.total,
        minQuestionCount: response.minQuestionCount,
        generatedCount: response.generatedCount,
        correctCount: response.correctCount,
        currentDifficulty: response.currentDifficulty ?? response.question.difficulty,
        stableGroupCount: response.stableGroupCount,
        confidence: response.confidence,
        canStopEarly: response.canStopEarly,
        groupLoadStates: resolveAssessmentGroupLoadStates({
          progress: response.progress,
          total: response.total,
          generatedCount: response.generatedCount,
          groupLoadStates: response.groupLoadStates
        })
      });
      setSelectedOption("");
    }
  };

  const onSubmit = async () => {
    if (!selectedOption) return;
    await submitAnswer(selectedOption, "selected");
  };

  const onSubmitUncertain = async () => {
    await submitAnswer(ASSESSMENT_UNCERTAIN_OPTION_ID, "uncertain");
  };

  const currentGroup = Math.floor(state.progress / 5) + 1;
  const totalGroups = Math.ceil(state.total / 5);
  const groupProgress = (state.progress % 5) + 1;
  const currentGroupSize = Math.min(5, state.total - (currentGroup - 1) * 5);
  const minProgressPercent = Math.min(state.progress / Math.max(state.minQuestionCount, 1), 1) * 100;
  const remainingToMinimum = Math.max(state.minQuestionCount - state.progress, 0);
  const groupLoadStates = resolveAssessmentGroupLoadStates({
    progress: state.progress,
    total: state.total,
    generatedCount: state.generatedCount,
    groupLoadStates: state.groupLoadStates
  });
  const isAnswerTransitioning = answerFeedback !== null;
  const isSubmittingAnswer = submitMutation.isPending || isAnswerTransitioning;

  return (
    <main className="layout layout-wide">
      <section className="hero">
        <p className="hero-badge">BOTOP · 基线测评</p>
        <h1>用最低题量起步，由模型决定何时收敛</h1>
        <p>系统会先保障最低题量，再根据作答证据和 LLM 置信度决定是否继续追加题组。</p>
      </section>

      <section className="workbench">
        <section className="card">
          <div className="card-header">
            <h2>答题面板</h2>
            <p>
              用户：{userId || "-"} ｜ 领域：{domain || "-"}
            </p>
          </div>

          <div className="progress-wrap">
            <div className="progress-track">
              <div className="progress-fill" style={{ width: `${minProgressPercent}%` }} />
            </div>
            <span className="muted">
              最低题量进度 {state.progress}/{state.minQuestionCount} ｜ AI 预估上限 {state.total} 题 ｜ 已加载 {state.generatedCount} 题
            </span>
          </div>

          {!result && (
            <>
              <div className="goal-meta">
                <span>当前组 {currentGroup}/{totalGroups}</span>
                <span>组内进度 {groupProgress}/{currentGroupSize}</span>
                <span>当前难度 {formatDifficultyLabel(state.currentDifficulty ?? state.question.difficulty)}</span>
                <span>稳定组 {state.stableGroupCount}/2</span>
              </div>

              <div className="assessment-buffer-panel">
                <div className="assessment-buffer-head">
                  <strong>未来 5 个题组加载状态</strong>
                  <span className="muted">双缓冲预取：当前作答时后台准备下一组，无需横向滚动查看</span>
                </div>
                <div className="assessment-buffer-rail" role="list" aria-label="题组加载状态">
                  {groupLoadStates.map((item) => (
                    <article
                      key={item.groupIndex}
                      className={`assessment-buffer-chip assessment-buffer-chip-${item.status}`}
                      role="listitem"
                    >
                      <span className="assessment-buffer-index">第 {item.groupIndex} 组</span>
                      <strong>{formatGroupStatusLabel(item.status)}</strong>
                    </article>
                  ))}
                </div>
              </div>

              <div className="assessment-evidence-card">
                {remainingToMinimum > 0 ? (
                  <p className="muted">至少还需完成 {remainingToMinimum} 题，系统才会启动提前结束评估。</p>
                ) : (
                  <p className="muted">
                    已达到最低题量。当前模型置信度 {Math.round(state.confidence * 100)}%，
                    {state.canStopEarly ? "本组证据已足够，可收敛。" : "仍需继续补充证据。"}
                  </p>
                )}
              </div>
            </>
          )}

          {!result && (
            <>
              {answerFeedback && (
                <p
                  className={`assessment-answer-feedback assessment-answer-feedback-${answerFeedback}`}
                  aria-live="polite"
                >
                  {formatAnswerFeedbackLabel(answerFeedback)}
                </p>
              )}
              <h3 className="question-title">{state.question.prompt}</h3>
              <div className="options">
                {state.question.options.map((option) => (
                  <label key={option.id} className="option-item">
                    <input
                      type="radio"
                      name="answer"
                      value={option.id}
                      checked={selectedOption === option.id}
                      disabled={isSubmittingAnswer}
                      onChange={(e) => setSelectedOption(e.target.value)}
                    />
                    <span>{option.text}</span>
                  </label>
                ))}
              </div>
              <div className="assessment-action-row">
                <button className="primary-btn" onClick={onSubmit} disabled={!selectedOption || isSubmittingAnswer}>
                  {submitMutation.isPending ? "提交中..." : isAnswerTransitioning ? "切换中..." : "提交答案"}
                </button>
                <button className="secondary-btn assessment-uncertain-btn" onClick={onSubmitUncertain} disabled={isSubmittingAnswer}>
                  {submitMutation.isPending ? "提交中..." : isAnswerTransitioning ? "切换中..." : "不确定"}
                </button>
              </div>
              <p className="assessment-action-hint">没把握时可直接标记“不确定”，系统会记录这是一条低确定性作答并继续下一题。</p>
            </>
          )}

          {result && (
            <div className="result-box">
              <h2>测评完成</h2>
              <p>基线等级：{formatAssessmentLevel(result.level)}</p>
              <p>基线得分：{result.score}</p>
              <p>实际作答：{state.progress} 题</p>
              <p>LLM 置信度：{Math.round(state.confidence * 100)}%</p>
              {report && (
                <div className="result-box">
                  <p>结构化报告版本：{report.version}</p>
                  <p>Topic 数：{report.topicCount}</p>
                  <p>覆盖度：{Math.round(report.coverage * 100)}%</p>
                  <p>置信度：{Math.round(report.confidence * 100)}%</p>
                  {report.summaryMarkdown && <p>{report.summaryMarkdown}</p>}
                  <ul className="goal-list">
                    {report.topics.map((topic) => (
                      <li className="goal-item" key={topic.topicId}>
                        <div>
                          <strong>{topic.topicName}</strong>
                          <p>证据数 {topic.evidenceCount}</p>
                        </div>
                        <div className="goal-meta">
                          <span>得分 {Math.round(topic.score * 100)}%</span>
                          <span>置信度 {Math.round(topic.confidence * 100)}%</span>
                        </div>
                      </li>
                    ))}
                  </ul>
                </div>
              )}
            </div>
          )}
        </section>

        <section className="card">
          <div className="card-header">
            <h2>当前领域基线记录</h2>
            <p>仅展示当前测评领域的最新基线结果</p>
          </div>
          {baselinesQuery.isLoading && <p className="muted">加载中...</p>}
          {baselinesQuery.isError && <p className="error-text">加载失败</p>}
          {!baselinesQuery.isLoading && domainBaselines.length === 0 && <p className="muted">当前领域暂时没有基线记录。</p>}
          <ul className="goal-list">
            {domainBaselines.map((item) => (
              <li className="goal-item" key={`${item.userId}-${item.domain}`}>
                <div>
                  <strong>{item.domain}</strong>
                  <p>{formatAssessmentLevel(item.level)}</p>
                </div>
                <div className="goal-meta">
                  <span>得分 {item.score}</span>
                </div>
              </li>
            ))}
          </ul>
        </section>

        <section className="card">
          <div className="card-header">
            <h2>当前领域结构化报告</h2>
            <p>仅展示当前测评领域的历史能力画像</p>
          </div>
          {baselineReportsQuery.isLoading && <p className="muted">加载中...</p>}
          {baselineReportsQuery.isError && <p className="error-text">加载失败</p>}
          {!baselineReportsQuery.isLoading && domainReports.length === 0 && <p className="muted">当前领域暂时没有历史报告。</p>}
          <div className="goal-list">
            {domainReports.map((item) => (
              <div className="goal-item" key={item.sessionId}>
                <div>
                  <strong>{item.domain}</strong>
                  <p>{formatAssessmentLevel(item.overallLevel)}</p>
                  <p className="muted">{item.summaryMarkdown}</p>
                </div>
                <div className="goal-meta">
                  <span>总分 {Math.round(item.overallScore * 100)}%</span>
                  <span>Topic {item.topicCount}</span>
                </div>
                <ul className="goal-list">
                  {item.topics.slice(0, 5).map((topic) => (
                    <li className="goal-item" key={`${item.domain}-${topic.topicId}`}>
                      <div>
                        <strong>{topic.topicName}</strong>
                        <p>证据 {topic.evidenceCount}</p>
                      </div>
                      <div className="goal-meta">
                        <span>{Math.round(topic.score * 100)}%</span>
                      </div>
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </section>
      </section>
    </main>
  );
}
