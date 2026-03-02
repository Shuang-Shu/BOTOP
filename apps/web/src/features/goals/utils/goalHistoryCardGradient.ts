import { getLevelMainColor } from "@/features/goals/utils/level";

export function getGoalHistoryCardGradient(currentLevel: string | null | undefined, targetLevel: string) {
  const leftColor = currentLevel ? getLevelMainColor(currentLevel) : "#ffffff";
  const rightColor = getLevelMainColor(targetLevel);

  return `linear-gradient(90deg, ${leftColor} 0%, ${leftColor} 24%, ${rightColor} 76%, ${rightColor} 100%)`;
}
