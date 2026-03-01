export type Goal = {
  id: number;
  userId: string;
  domain: string;
  targetLevel: string;
  assessmentCount: number;
  cycleDays: number;
  dailyMinutes: number;
  learningIntent: string;
  createdAt: string;
};

export type GoalListResponse = {
  items: Goal[];
};

export type CreateGoalPayload = {
  userId: string;
  domain: string;
  targetLevel: string;
  assessmentCount: number;
  cycleDays: number;
  dailyMinutes: number;
  learningIntent: string;
};
