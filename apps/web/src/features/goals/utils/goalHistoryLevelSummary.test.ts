import { describe, expect, test } from "vitest";
import { getGoalHistoryLevelSummary } from "@/features/goals/utils/goalHistoryLevelSummary";

describe("getGoalHistoryLevelSummary", () => {
  test("returns formatted current and target level labels when a baseline exists", () => {
    expect(getGoalHistoryLevelSummary("进阶·二阶", "顶尖·一阶")).toEqual({
      currentLabel: "进阶·二阶",
      targetLabel: "顶尖·一阶"
    });
  });

  test("returns a pending label when there is no current baseline", () => {
    expect(getGoalHistoryLevelSummary(undefined, "高级·三阶")).toEqual({
      currentLabel: "待测评",
      targetLabel: "高级·三阶"
    });
  });
});
