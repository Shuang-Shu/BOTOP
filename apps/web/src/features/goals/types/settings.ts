export type LLMProvider = "openai" | "anthropic";

export type LLMSettings = {
  provider: LLMProvider;
  model: string;
  apiKey: string;
  apiKeyConfigured?: boolean;
  baseUrl: string;
  temperature: number;
  topP: number;
  maxTokens: number;
  systemPrompt: string;
  updatedAt?: string;
};
