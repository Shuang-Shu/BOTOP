import { describe, expect, test } from "vitest";
import {
  composeAssessmentLevel,
  formatAssessmentLevel,
  getAssessmentLevelOptions,
  getAssessmentLevelStageOptions,
  getAssessmentLevelTheme,
  getAssessmentLevelTierOptions,
  splitAssessmentLevel
} from "@/features/goals/utils/level";

describe("formatAssessmentLevel", () => {
  test("keeps new labels and maps legacy values", () => {
    expect(formatAssessmentLevel("新人·三阶")).toBe("新人·三阶");
    expect(formatAssessmentLevel("顶尖·二阶")).toBe("顶尖·二阶");
    expect(formatAssessmentLevel("advanced")).toBe("高级·一阶");
    expect(formatAssessmentLevel("intermediate")).toBe("进阶·一阶");
    expect(formatAssessmentLevel("foundation")).toBe("新人·一阶");
  });

  test("exposes the full system level options", () => {
    expect(getAssessmentLevelOptions()).toHaveLength(16);
    expect(getAssessmentLevelOptions()[0]).toBe("新人·一阶");
    expect(getAssessmentLevelOptions()[15]).toBe("顶尖·四阶");
  });

  test("supports tier and stage helpers for cascaded selection", () => {
    expect(getAssessmentLevelTierOptions()).toEqual(["新人", "进阶", "高级", "顶尖"]);
    expect(getAssessmentLevelStageOptions("高级")).toEqual(["一阶", "二阶", "三阶", "四阶"]);
    expect(composeAssessmentLevel("高级", "二阶")).toBe("高级·二阶");
    expect(splitAssessmentLevel("intermediate")).toEqual({
      label: "进阶·一阶",
      tier: "进阶",
      stage: "一阶"
    });
  });

  test("resolves stable summary themes by tier", () => {
    expect(getAssessmentLevelTheme("新人·四阶")).toBe("newcomer");
    expect(getAssessmentLevelTheme("进阶·一阶")).toBe("intermediate");
    expect(getAssessmentLevelTheme("高级")).toBe("advanced");
    expect(getAssessmentLevelTheme("顶尖·二阶")).toBe("expert");
  });
});
