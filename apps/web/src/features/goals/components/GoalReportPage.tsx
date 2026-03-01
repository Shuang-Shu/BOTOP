import { useMemo, useState } from "react";
import { PolarAngleAxis, PolarGrid, PolarRadiusAxis, Radar, RadarChart, ResponsiveContainer } from "recharts";
import { useParams, useSearchParams } from "react-router-dom";
import { useBaselineReports, useBaselines, useDeleteBaselineReport } from "@/features/goals/hooks/useAssessment";
import { useGoals } from "@/features/goals/hooks/useGoals";
import { HTTPError } from "@/shared/api/httpClient";
import { formatAssessmentLevel } from "@/features/goals/utils/level";

export function GoalReportPage() {
  const { goalId = "" } = useParams();
  const [searchParams] = useSearchParams();
  const userId = searchParams.get("userId") ?? "";
  const section = searchParams.get("section") ?? "reports";

  const goalsQuery = useGoals(userId);
  const baselinesQuery = useBaselines(userId);
  const reportsQuery = useBaselineReports(userId);
  const deleteReportMutation = useDeleteBaselineReport(userId);
  const [deleteError, setDeleteError] = useState<string | null>(null);

  const goal = useMemo(() => {
    const id = Number(goalId);
    return goalsQuery.data?.items.find((item) => item.id === id) ?? null;
  }, [goalId, goalsQuery.data?.items]);

  const baseline = useMemo(() => {
    if (!goal) return null;
    return baselinesQuery.data?.items.find((item) => item.domain === goal.domain) ?? null;
  }, [baselinesQuery.data?.items, goal]);

  const reports = useMemo(() => {
    if (!goal) return [];
    return (reportsQuery.data?.items ?? []).filter((item) => item.domain === goal.domain);
  }, [goal, reportsQuery.data?.items]);

  const focusClass = (target: string) => (section === target ? "insight-card is-focused" : "insight-card");

  const handleDeleteReport = async (sessionId: string, domain: string, generatedAt: string) => {
    const confirmed = window.confirm(`确认删除 ${domain} 在 ${formatDateTime(generatedAt)} 生成的历史报告？该操作不可恢复。`);
    if (!confirmed) {
      return;
    }

    setDeleteError(null);

    try {
      await deleteReportMutation.mutateAsync(sessionId);
    } catch (error) {
      setDeleteError(resolveDeleteReportError(error));
    }
  };

  if (!userId) {
    return (
      <main className="layout layout-wide">
        <section className="card">
          <h1>缺少用户上下文</h1>
          <p className="muted">请从目标历史卡片进入领域报告页。</p>
        </section>
      </main>
    );
  }

  if (goalsQuery.isLoading) {
    return (
      <main className="layout layout-wide">
        <section className="card">
          <p className="muted">领域报告加载中...</p>
        </section>
      </main>
    );
  }

  if (!goal) {
    return (
      <main className="layout layout-wide">
        <section className="card">
          <h1>目标不存在</h1>
          <p className="muted">未找到对应目标，请返回目标历史重新进入。</p>
        </section>
      </main>
    );
  }

  return (
    <main className="layout layout-wide">
      <section className="hero report-hero">
        <p className="hero-badge">BOTOP · Domain Insight</p>
        <h1>{goal.domain} 领域报告</h1>
        <p>按领域查看当前知识水平与历史评测轨迹，避免在首页混杂多个 domain 的长报告。</p>
        <div className="metric-row">
          <article className="metric-card">
            <span>目标等级</span>
            <strong>{goal.targetLevel}</strong>
          </article>
          <article className="metric-card">
            <span>历史报告</span>
            <strong>{reports.length}</strong>
          </article>
          <article className="metric-card">
            <span>当前用户</span>
            <strong>{goal.userId}</strong>
          </article>
        </div>
      </section>

      <section className="workbench report-workbench">
        <section className={focusClass("baseline")}>
          <div className="card-header">
            <h2>当前知识水平</h2>
            <p>这是该 domain 最新一次确认后的当前水平，不和其他领域混放。</p>
          </div>
          {baselinesQuery.isLoading && <p className="muted">加载中...</p>}
          {baselinesQuery.isError && <p className="error-text">当前知识水平加载失败。</p>}
          {!baseline && !baselinesQuery.isLoading && <p className="muted">该领域暂时还没有基线记录。</p>}
          {baseline && (
            <div className="baseline-highlight">
              <div>
                <span className="baseline-label">Current Level</span>
                <strong>{formatAssessmentLevel(baseline.level)}</strong>
                <p className="muted">最近更新时间 {formatDateTime(baseline.updatedAt)}</p>
              </div>
              <div className="baseline-score-badge">
                <span>Score</span>
                <strong>{baseline.score}</strong>
              </div>
            </div>
          )}
        </section>

        <section className={focusClass("reports")}>
          <div className="card-header">
            <h2>历史评测报告</h2>
            <p>同一领域下的多次测评报告会按时间保留，支持观察长期变化。</p>
          </div>
          {deleteError && <p className="error-text report-inline-error">{deleteError}</p>}
          {reportsQuery.isLoading && <p className="muted">加载中...</p>}
          {reportsQuery.isError && <p className="error-text">历史评测报告加载失败。</p>}
          {reports.length === 0 && !reportsQuery.isLoading && <p className="muted">该领域还没有历史评测报告。</p>}
          <div className="report-gallery">
            {reports.map((report, index) => {
              const overallScore = Math.round(report.overallScore * 100);
              const confidence = Math.round(report.confidence * 100);
              const coverage = Math.round(report.coverage * 100);
              const deleting = deleteReportMutation.isPending && deleteReportMutation.variables === report.sessionId;
              const canDelete = Boolean(report.sessionId);
              return (
                <article className="report-card" key={report.sessionId || `${report.domain}-${report.generatedAt}`} style={{ animationDelay: `${index * 70}ms` }}>
                  <div className="report-card-head">
                    <div className="report-chip-stack">
                      <span className="report-chip">{report.domain}</span>
                      <span className="report-chip report-chip-soft">{formatAssessmentLevel(report.overallLevel)}</span>
                    </div>
                    <div className="report-card-tools">
                      <div className="report-timestamp">
                        <span>报告时间</span>
                        <strong>{formatDateTime(report.generatedAt)}</strong>
                      </div>
                      <button
                        className="report-delete-btn"
                        disabled={!canDelete || deleteReportMutation.isPending}
                        onClick={() => handleDeleteReport(report.sessionId, report.domain, report.generatedAt)}
                        title={canDelete ? "删除这条历史报告" : "旧历史记录缺少 sessionId，暂不支持删除"}
                        type="button"
                      >
                        {deleting ? "删除中..." : canDelete ? "删除报告" : "暂不可删"}
                      </button>
                    </div>
                  </div>

                  <div className="report-scoreboard">
                    <div className="report-score-main">
                      <span>Overall Score</span>
                      <strong>{overallScore}</strong>
                      <em>/100</em>
                    </div>
                    <div className="report-metrics-grid">
                      <div className="report-metric-tile">
                        <span>Topic</span>
                        <strong>{report.topicCount}</strong>
                      </div>
                      <div className="report-metric-tile">
                        <span>置信度</span>
                        <strong>{confidence}%</strong>
                      </div>
                      <div className="report-metric-tile">
                        <span>覆盖度</span>
                        <strong>{coverage}%</strong>
                      </div>
                    </div>
                  </div>

                  {report.summaryMarkdown && <p className="report-summary">{report.summaryMarkdown}</p>}

                  <div className="report-radar-section">
                    <div className="report-radar-shell">
                      <ReportRadar topicCount={report.topics.length} topics={report.topics} />
                    </div>
                    <div className="report-radar-legend">
                      {report.topics.map((topic, topicIndex) => {
                        const score = Math.round(topic.score * 100);
                        const topicConfidence = Math.round(topic.confidence * 100);
                        return (
                          <div className="report-radar-legend-item" key={`${report.sessionId}-${topic.topicId}`}>
                            <span className="report-radar-dot">{String(topicIndex + 1).padStart(2, "0")}</span>
                            <div className="report-radar-copy">
                              <strong>{topic.topicName}</strong>
                              <span>得分 {score}% · 置信度 {topicConfidence}% · 证据 {topic.evidenceCount}</span>
                            </div>
                          </div>
                        );
                      })}
                    </div>
                  </div>

                  <div className="report-card-foot">
                    <span>{report.sessionId ? `Session · ${report.sessionId}` : "Legacy Record · 缺少 Session ID，暂不支持删除"}</span>
                    <a href="https://deerflow.tech" target="_blank" rel="noreferrer" className="deerflow-signature">
                      Created By Deerflow
                    </a>
                  </div>
                </article>
              );
            })}
          </div>
        </section>
      </section>
    </main>
  );
}

function ReportRadar({ topics, topicCount }: { topics: Array<{ topicName: string; score: number }>; topicCount: number }) {
  const radarData = topics.map((topic, index) => ({
    subject: String(index + 1).padStart(2, "0"),
    score: Math.round(topic.score * 100)
  }));
  const chartWidth = Math.max(320, topicCount * 56);

  if (radarData.length === 0) {
    return <p className="muted">暂无可绘制的 topic 维度。</p>;
  }

  return (
    <div className="report-radar-scroll">
      <div className="report-radar-stage" style={{ width: `${chartWidth}px` }}>
        <ResponsiveContainer width="100%" height={300}>
          <RadarChart data={radarData} outerRadius="72%">
            <PolarGrid gridType="polygon" stroke="rgba(15, 23, 42, 0.10)" />
            <PolarAngleAxis dataKey="subject" tick={{ fill: "#425466", fontSize: 11 }} tickLine={false} />
            <PolarRadiusAxis angle={90} domain={[0, 100]} tick={{ fill: "#7c8aa5", fontSize: 10 }} axisLine={false} />
            <Radar name="掌握度" dataKey="score" stroke="#1363df" fill="rgba(19, 99, 223, 0.28)" strokeWidth={2.5} />
          </RadarChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
}

function formatDateTime(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return value;
  }
  return date.toLocaleString("zh-CN", { hour12: false });
}

function resolveDeleteReportError(error: unknown) {
  if (error instanceof HTTPError && error.code === "baseline_report_not_found") {
    return "这条历史报告已经不存在，列表已尝试刷新，请确认当前页面状态。";
  }
  if (error instanceof Error && error.message) {
    return `删除失败：${error.message}`;
  }
  return "删除失败，请稍后重试。";
}
