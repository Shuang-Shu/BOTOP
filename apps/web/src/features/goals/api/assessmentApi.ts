import { request } from "@/shared/api/httpClient";
import type {
  AssessmentProgressResponse,
  BaselineListResponse,
  BaselineReportListResponse,
  DeleteBaselineReportResponse,
  StartAssessmentPayload,
  StartAssessmentResponse,
  SubmitAnswerPayload,
  SubmitAnswerResponse
} from "@/features/goals/types/assessment";

export function startAssessment(payload: StartAssessmentPayload) {
  return request<StartAssessmentResponse>("/api/v1/assessments", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export function getAssessmentProgress(sessionID: string) {
  return request<AssessmentProgressResponse>(`/api/v1/assessments/${encodeURIComponent(sessionID)}/progress`);
}

export function submitAssessmentAnswer(sessionID: string, payload: SubmitAnswerPayload) {
  return request<SubmitAnswerResponse>(`/api/v1/assessments/${encodeURIComponent(sessionID)}/answers`, {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export function getBaselinesByUser(userID: string) {
  return request<BaselineListResponse>(`/api/v1/baselines/${encodeURIComponent(userID)}`);
}

export function getBaselineReportsByUser(userID: string) {
  return request<BaselineReportListResponse>(`/api/v1/baseline-reports/${encodeURIComponent(userID)}`);
}

export function deleteBaselineReport(sessionID: string) {
  return request<DeleteBaselineReportResponse>(`/api/v1/baseline-reports/${encodeURIComponent(sessionID)}`, {
    method: "DELETE"
  });
}
