import { describe, expect, test } from "vitest";
import { formatAssessmentLevel } from "@/features/goals/utils/level";

describe("formatAssessmentLevel", () => {
  test("keeps new labels and maps legacy values", () => {
    expect(formatAssessmentLevel("新人·三阶")).toBe("新人·三阶");
    expect(formatAssessmentLevel("顶尖·二阶")).toBe("顶尖·二阶");
    expect(formatAssessmentLevel("advanced")).toBe("高级");
    expect(formatAssessmentLevel("intermediate")).toBe("进阶");
    expect(formatAssessmentLevel("foundation")).toBe("新人");
  });
});
