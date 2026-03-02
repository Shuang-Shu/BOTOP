import { formatAssessmentLevel } from "@/features/goals/utils/level";

export function getGoalHistoryLevelSummary(currentLevel: string | null | undefined, targetLevel: string) {
  return {
    currentLabel: currentLevel ? formatAssessmentLevel(currentLevel) : "待测评",
    targetLabel: formatAssessmentLevel(targetLevel)
  };
}
