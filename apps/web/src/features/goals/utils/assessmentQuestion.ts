import type { AssessmentQuestion } from "@/features/goals/types/assessment";

export function shuffleAssessmentQuestionOptions(question: AssessmentQuestion, randomFn: () => number = Math.random): AssessmentQuestion {
  const options = [...question.options];

  for (let idx = options.length - 1; idx > 0; idx -= 1) {
    const swapIndex = Math.floor(randomFn() * (idx + 1));
    [options[idx], options[swapIndex]] = [options[swapIndex], options[idx]];
  }

  return {
    ...question,
    options
  };
}
