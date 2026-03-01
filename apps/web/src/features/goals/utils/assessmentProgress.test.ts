import { describe, expect, test } from "vitest";
import { resolveAssessmentGroupLoadStates } from "@/features/goals/utils/assessmentProgress";

describe("resolveAssessmentGroupLoadStates", () => {
  test("uses backend states when provided", () => {
    const states = resolveAssessmentGroupLoadStates({
      progress: 5,
      total: 40,
      generatedCount: 10,
      groupLoadStates: [
        { groupIndex: 2, status: "current" },
        { groupIndex: 3, status: "loaded" }
      ]
    });

    expect(states).toEqual([
      { groupIndex: 2, status: "current" },
      { groupIndex: 3, status: "loaded" }
    ]);
  });

  test("derives the current window from progress and buffered count", () => {
    const states = resolveAssessmentGroupLoadStates({
      progress: 6,
      total: 40,
      generatedCount: 15
    });

    expect(states).toEqual([
      { groupIndex: 2, status: "current" },
      { groupIndex: 3, status: "loaded" },
      { groupIndex: 4, status: "unloaded" },
      { groupIndex: 5, status: "unloaded" },
      { groupIndex: 6, status: "unloaded" }
    ]);
  });

  test("marks the next unloaded group as loading when prefetch is likely in progress", () => {
    const states = resolveAssessmentGroupLoadStates({
      progress: 10,
      total: 40,
      generatedCount: 15,
      groupLoadStates: [
        { groupIndex: 3, status: "current" },
        { groupIndex: 4, status: "unloaded" },
        { groupIndex: 5, status: "unloaded" },
        { groupIndex: 6, status: "unloaded" },
        { groupIndex: 7, status: "unloaded" }
      ]
    });

    expect(states).toEqual([
      { groupIndex: 3, status: "current" },
      { groupIndex: 4, status: "loading" },
      { groupIndex: 5, status: "unloaded" },
      { groupIndex: 6, status: "unloaded" },
      { groupIndex: 7, status: "unloaded" }
    ]);
  });

  test("preserves explicit loading states from backend", () => {
    const states = resolveAssessmentGroupLoadStates({
      progress: 10,
      total: 40,
      generatedCount: 15,
      groupLoadStates: [
        { groupIndex: 3, status: "current" },
        { groupIndex: 4, status: "loading" },
        { groupIndex: 5, status: "unloaded" }
      ]
    });

    expect(states).toEqual([
      { groupIndex: 3, status: "current" },
      { groupIndex: 4, status: "loading" },
      { groupIndex: 5, status: "unloaded" }
    ]);
  });
});
