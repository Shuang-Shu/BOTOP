import { request } from "@/shared/api/httpClient";
import type { LLMSettings } from "@/features/goals/types/settings";

export function getLLMSettings() {
  return request<LLMSettings>("/api/v1/settings/llm");
}

export function getSystemPreset(provider: LLMSettings["provider"]) {
  return request<LLMSettings>(`/api/v1/settings/llm/system?provider=${encodeURIComponent(provider)}`);
}

export function putLLMSettings(payload: LLMSettings) {
  return request<LLMSettings>("/api/v1/settings/llm", {
    method: "PUT",
    body: JSON.stringify(payload)
  });
}

export function testLLMSettings(payload: LLMSettings) {
  return request<{ ok: boolean; message?: string; error?: string }>("/api/v1/settings/llm/test", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}
