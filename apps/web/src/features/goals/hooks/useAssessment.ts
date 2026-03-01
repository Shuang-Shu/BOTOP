import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { deleteBaselineReport, getBaselineReportsByUser, getBaselinesByUser, startAssessment, submitAssessmentAnswer } from "@/features/goals/api/assessmentApi";
import type { StartAssessmentPayload, SubmitAnswerPayload } from "@/features/goals/types/assessment";

export function useStartAssessment() {
  return useMutation({
    mutationFn: (payload: StartAssessmentPayload) => startAssessment(payload)
  });
}

export function useSubmitAnswer(sessionID: string) {
  return useMutation({
    mutationFn: (payload: SubmitAnswerPayload) => submitAssessmentAnswer(sessionID, payload)
  });
}

export function useBaselines(userID: string) {
  return useQuery({
    queryKey: ["baselines", userID],
    queryFn: () => getBaselinesByUser(userID),
    enabled: Boolean(userID)
  });
}

export function useBaselineReports(userID: string) {
  return useQuery({
    queryKey: ["baseline-reports", userID],
    queryFn: () => getBaselineReportsByUser(userID),
    enabled: Boolean(userID)
  });
}

export function useDeleteBaselineReport(userID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (sessionID: string) => deleteBaselineReport(sessionID),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: ["baseline-reports", userID] });
    }
  });
}
