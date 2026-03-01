export type AssessmentOption = {
  id: string;
  text: string;
};

export const ASSESSMENT_UNCERTAIN_OPTION_ID = "__uncertain__";

export type AssessmentQuestion = {
  id: string;
  prompt: string;
  difficulty?: "foundation" | "intermediate" | "advanced";
  difficultyLevel?: string;
  skillTag?: string;
  options: AssessmentOption[];
};

export type AssessmentGroupLoadState = {
  groupIndex: number;
  status: "current" | "loaded" | "loading" | "unloaded";
};

export type StartAssessmentPayload = {
  userId: string;
  domain: string;
  targetLevel: string;
  learningIntent: string;
  questionCount: number;
};

export type StartAssessmentResponse = {
  sessionId: string;
  total: number;
  minQuestionCount: number;
  status: "generating" | "ready" | "failed";
};

export type AssessmentProgressResponse = {
  sessionId: string;
  total: number;
  minQuestionCount: number;
  generated: number;
  progress: number;
  status: "generating" | "ready" | "failed";
  currentDifficulty?: "foundation" | "intermediate" | "advanced";
  stableGroupCount: number;
  confidence: number;
  canStopEarly: boolean;
  groupLoadStates: AssessmentGroupLoadState[];
  error?: string;
  question?: AssessmentQuestion;
};

export type SubmitAnswerPayload = {
  questionId: string;
  optionId: string;
};

export type Baseline = {
  userId: string;
  domain: string;
  score: number;
  level: string;
  updatedAt: string;
};

export type BaselineTopicScore = {
  topicId: string;
  topicName: string;
  score: number;
  confidence: number;
  evidenceCount: number;
  updatedAt: string;
};

export type BaselineReport = {
  sessionId: string;
  userId: string;
  domain: string;
  version: string;
  generatedAt: string;
  updatedAt: string;
  overallScore: number;
  overallLevel: string;
  topicCount: number;
  coverage: number;
  confidence: number;
  topics: BaselineTopicScore[];
  summaryMarkdown?: string;
};

export type SubmitAnswerResponse = {
  sessionId: string;
  completed: boolean;
  progress: number;
  total: number;
  minQuestionCount: number;
  generatedCount: number;
  currentDifficulty?: "foundation" | "intermediate" | "advanced";
  stableGroupCount: number;
  confidence: number;
  canStopEarly: boolean;
  groupLoadStates: AssessmentGroupLoadState[];
  question?: AssessmentQuestion;
  baseline?: Baseline;
  report?: BaselineReport;
  score: number;
  correctCount: number;
};

export type BaselineListResponse = {
  items: Baseline[];
};

export type BaselineReportListResponse = {
  items: BaselineReport[];
};

export type DeleteBaselineReportResponse = {
  deleted: boolean;
  sessionId: string;
};
