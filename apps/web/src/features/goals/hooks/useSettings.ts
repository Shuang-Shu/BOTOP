import { useMutation, useQuery } from "@tanstack/react-query";
import { getLLMSettings, getSystemPreset, putLLMSettings, testLLMSettings } from "@/features/goals/api/settingsApi";
import type { LLMSettings } from "@/features/goals/types/settings";

export function useLLMSettings() {
  return useQuery({
    queryKey: ["llm-settings"],
    queryFn: getLLMSettings
  });
}

export function useSaveLLMSettings() {
  return useMutation({
    mutationFn: (payload: LLMSettings) => putLLMSettings(payload)
  });
}

export function useTestLLMSettings() {
  return useMutation({
    mutationFn: (payload: LLMSettings) => testLLMSettings(payload)
  });
}

export function useSystemPreset() {
  return useMutation({
    mutationFn: (provider: LLMSettings["provider"]) => getSystemPreset(provider)
  });
}
