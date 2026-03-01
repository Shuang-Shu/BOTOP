import { describe, expect, test } from "vitest";
import { resolveAssessmentAnswerFeedback } from "@/features/goals/utils/assessmentAnswerFeedback";

describe("resolveAssessmentAnswerFeedback", () => {
  test("returns correct when correct count increases", () => {
    expect(resolveAssessmentAnswerFeedback(3, 4)).toBe("correct");
  });

  test("returns incorrect when correct count stays the same", () => {
    expect(resolveAssessmentAnswerFeedback(3, 3)).toBe("incorrect");
  });

  test("returns incorrect when correct count decreases unexpectedly", () => {
    expect(resolveAssessmentAnswerFeedback(3, 2)).toBe("incorrect");
  });

  test("returns uncertain when user explicitly marks uncertainty", () => {
    expect(resolveAssessmentAnswerFeedback(3, 3, "uncertain")).toBe("uncertain");
  });
});
