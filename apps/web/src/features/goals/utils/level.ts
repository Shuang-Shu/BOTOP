export function formatAssessmentLevel(level: string) {
  switch (level) {
    case "advanced":
      return "高级";
    case "intermediate":
      return "进阶";
    case "foundation":
      return "新人";
    default:
      return level;
  }
}
