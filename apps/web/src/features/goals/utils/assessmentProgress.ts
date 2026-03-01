import type { AssessmentGroupLoadState } from "@/features/goals/types/assessment";

const ASSESSMENT_GROUP_SIZE = 5;
const ASSESSMENT_FUTURE_WINDOW_SIZE = 5;

type ResolveGroupLoadStatesInput = {
  progress: number;
  total: number;
  generatedCount: number;
  groupLoadStates?: AssessmentGroupLoadState[];
};

export function resolveAssessmentGroupLoadStates({
  progress,
  total,
  generatedCount,
  groupLoadStates
}: ResolveGroupLoadStatesInput): AssessmentGroupLoadState[] {
  if (total <= 0) {
    return [];
  }

  const totalGroups = Math.ceil(total / ASSESSMENT_GROUP_SIZE);
  const currentGroup = Math.min(Math.floor(progress / ASSESSMENT_GROUP_SIZE) + 1, totalGroups);
  const loadedGroups = Math.ceil(generatedCount / ASSESSMENT_GROUP_SIZE);
  const states: AssessmentGroupLoadState[] = groupLoadStates && groupLoadStates.length > 0 ? [...groupLoadStates] : [];

  if (states.length === 0) {
    for (let offset = 0; offset < ASSESSMENT_FUTURE_WINDOW_SIZE; offset += 1) {
      const groupIndex = currentGroup + offset;
      if (groupIndex > totalGroups) {
        break;
      }

      let status: AssessmentGroupLoadState["status"] = "unloaded";
      if (groupIndex === currentGroup) {
        status = "current";
      } else if (groupIndex <= loadedGroups) {
        status = "loaded";
      }

      states.push({ groupIndex, status });
    }
  }

  const shouldMarkNextGroupLoading =
    loadedGroups < totalGroups &&
    generatedCount - progress <= ASSESSMENT_GROUP_SIZE &&
    !states.some((item) => item.status === "loading");

  if (shouldMarkNextGroupLoading) {
    const nextLoadingIndex = states.findIndex((item) => item.groupIndex > currentGroup && item.status === "unloaded");
    if (nextLoadingIndex >= 0) {
      states[nextLoadingIndex] = {
        ...states[nextLoadingIndex],
        status: "loading"
      };
    }
  }

  return states;
}
