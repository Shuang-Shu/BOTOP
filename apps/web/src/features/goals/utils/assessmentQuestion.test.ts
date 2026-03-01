import { describe, expect, test } from "vitest";
import { shuffleAssessmentQuestionOptions } from "@/features/goals/utils/assessmentQuestion";

describe("shuffleAssessmentQuestionOptions", () => {
  test("returns a shuffled copy while preserving option ids", () => {
    const question = {
      id: "q-1",
      prompt: "题干",
      options: [
        { id: "a", text: "选项A" },
        { id: "b", text: "选项B" },
        { id: "c", text: "选项C" },
        { id: "d", text: "选项D" }
      ]
    };

    const numbers = [0.8, 0.1, 0.6];
    const shuffled = shuffleAssessmentQuestionOptions(question, () => numbers.shift() ?? 0);

    expect(shuffled).not.toBe(question);
    expect(shuffled.options.map((item) => item.id)).toEqual(["c", "b", "a", "d"]);
    expect(shuffled.options.map((item) => item.id).sort()).toEqual(["a", "b", "c", "d"]);
    expect(question.options.map((item) => item.id)).toEqual(["a", "b", "c", "d"]);
  });
});
