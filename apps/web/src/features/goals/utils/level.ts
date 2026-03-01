const assessmentLevelOptions = [
  "新人·一阶",
  "新人·二阶",
  "新人·三阶",
  "新人·四阶",
  "进阶·一阶",
  "进阶·二阶",
  "进阶·三阶",
  "进阶·四阶",
  "高级·一阶",
  "高级·二阶",
  "高级·三阶",
  "高级·四阶",
  "顶尖·一阶",
  "顶尖·二阶",
  "顶尖·三阶",
  "顶尖·四阶"
] as const;

const assessmentLevelTiers = ["新人", "进阶", "高级", "顶尖"] as const;
const assessmentLevelStages = ["一阶", "二阶", "三阶", "四阶"] as const;
const assessmentLevelThemeMap = {
  新人: "newcomer",
  进阶: "intermediate",
  高级: "advanced",
  顶尖: "expert"
} as const;

const assessmentLevelMainColorMap = {
  新人: "#60a5fa",
  进阶: "#f9a8d4",
  高级: "#fb7185",
  顶尖: "#a855f7"
} as const;

const legacyLevelMap: Record<string, string> = {
  entry: "新人·一阶",
  foundation: "新人·一阶",
  intermediate: "进阶·一阶",
  advanced: "高级·一阶",
  新人: "新人·一阶",
  进阶: "进阶·一阶",
  高级: "高级·一阶",
  顶尖: "顶尖·一阶"
};

function isAssessmentLevelTier(level: string): level is (typeof assessmentLevelTiers)[number] {
  return assessmentLevelTiers.includes(level as (typeof assessmentLevelTiers)[number]);
}

function isAssessmentLevelStage(level: string): level is (typeof assessmentLevelStages)[number] {
  return assessmentLevelStages.includes(level as (typeof assessmentLevelStages)[number]);
}

export function getAssessmentLevelOptions() {
  return [...assessmentLevelOptions];
}

export function getAssessmentLevelTierOptions() {
  return [...assessmentLevelTiers];
}

export function getAssessmentLevelStageOptions(_tier?: string) {
  return [...assessmentLevelStages];
}

export function normalizeAssessmentLevel(level: string) {
  if (assessmentLevelOptions.includes(level as (typeof assessmentLevelOptions)[number])) {
    return level;
  }
  return legacyLevelMap[level] ?? level;
}

export function composeAssessmentLevel(tier: string, stage: string) {
  const safeTier = isAssessmentLevelTier(tier) ? tier : assessmentLevelTiers[0];
  const safeStage = isAssessmentLevelStage(stage) ? stage : assessmentLevelStages[0];
  return `${safeTier}·${safeStage}`;
}

export function splitAssessmentLevel(level: string) {
  const normalized = normalizeAssessmentLevel(level);
  const [tier, stage] = normalized.split("·");
  const label = composeAssessmentLevel(tier ?? "", stage ?? "");

  return {
    label,
    tier: label.split("·")[0] as (typeof assessmentLevelTiers)[number],
    stage: label.split("·")[1] as (typeof assessmentLevelStages)[number]
  };
}

export function getAssessmentLevelTheme(level: string) {
  return assessmentLevelThemeMap[splitAssessmentLevel(level).tier];
}

export function formatAssessmentLevel(level: string) {
  return normalizeAssessmentLevel(level);
}

export function getLevelMainColor(level: string) {
  return assessmentLevelMainColorMap[splitAssessmentLevel(level).tier];
}
