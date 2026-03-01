export type AssessmentAnswerFeedbackStatus = "correct" | "incorrect";

export function resolveAssessmentAnswerFeedback(previousCorrectCount: number, nextCorrectCount: number): AssessmentAnswerFeedbackStatus {
  return nextCorrectCount > previousCorrectCount ? "correct" : "incorrect";
}
