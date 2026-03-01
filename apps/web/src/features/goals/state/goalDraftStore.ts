import { create } from "zustand";
import type { CreateGoalPayload } from "@/features/goals/types/goal";

type GoalDraftState = {
  draft: CreateGoalPayload;
  update: (patch: Partial<CreateGoalPayload>) => void;
  reset: () => void;
};

const initialDraft: CreateGoalPayload = {
  userId: "demo-user",
  domain: "programming",
  targetLevel: "entry",
  assessmentCount: 30,
  cycleDays: 30,
  dailyMinutes: 45,
  learningIntent: ""
};

export const useGoalDraftStore = create<GoalDraftState>((set) => ({
  draft: initialDraft,
  update: (patch) => set((state) => ({ draft: { ...state.draft, ...patch } })),
  reset: () => set({ draft: initialDraft })
}));
