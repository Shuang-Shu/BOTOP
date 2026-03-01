import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createGoal, deleteGoal, listGoals } from "@/features/goals/api/goalsApi";
import type { CreateGoalPayload } from "@/features/goals/types/goal";

export function useGoals(userId: string) {
  return useQuery({
    queryKey: ["goals", userId],
    queryFn: () => listGoals(userId),
    enabled: Boolean(userId)
  });
}

export function useCreateGoal(userId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (payload: CreateGoalPayload) => createGoal(payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["goals", userId] });
    }
  });
}

export function useDeleteGoal(userId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (goalId: number) => deleteGoal(goalId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["goals", userId] });
    }
  });
}
