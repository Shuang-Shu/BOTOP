import { describe, expect, test } from "vitest";
import { getGoalHistoryCardGradient } from "@/features/goals/utils/goalHistoryCardGradient";

describe("getGoalHistoryCardGradient", () => {
  test("anchors current level color on the left and target level color on the right", () => {
    expect(getGoalHistoryCardGradient("进阶·二阶", "顶尖·一阶")).toBe(
      "linear-gradient(90deg, #a855f7 0%, #a855f7 24%, #ef4444 76%, #ef4444 100%)"
    );
  });

  test("falls back to white on the left when there is no current baseline", () => {
    expect(getGoalHistoryCardGradient(undefined, "高级·三阶")).toBe(
      "linear-gradient(90deg, #ffffff 0%, #ffffff 24%, #f9a8d4 76%, #f9a8d4 100%)"
    );
  });
});
