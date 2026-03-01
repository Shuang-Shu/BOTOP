export type AssessmentAnswerFeedbackStatus = "correct" | "incorrect" | "uncertain";

export function resolveAssessmentAnswerFeedback(
  previousCorrectCount: number,
  nextCorrectCount: number,
  intent: "selected" | "uncertain" = "selected"
): AssessmentAnswerFeedbackStatus {
  if (intent === "uncertain") {
    return "uncertain";
  }
  return nextCorrectCount > previousCorrectCount ? "correct" : "incorrect";
}
