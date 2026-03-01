import { request } from "@/shared/api/httpClient";
import type { CreateGoalPayload, Goal, GoalListResponse } from "@/features/goals/types/goal";

export function createGoal(payload: CreateGoalPayload) {
  return request<Goal>("/api/v1/goals", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export function listGoals(userId: string) {
  return request<GoalListResponse>(`/api/v1/goals?userId=${encodeURIComponent(userId)}`);
}

export function deleteGoal(goalId: number) {
  return request<void>(`/api/v1/goals/${goalId}`, {
    method: "DELETE"
  });
}
