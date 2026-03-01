import { API_BASE_URL } from "@/shared/config/env";

export class HTTPError extends Error {
  constructor(
    message: string,
    public readonly status: number,
    public readonly code?: string
  ) {
    super(message);
  }
}

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE_URL}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(init?.headers ?? {})
    }
  });

  if (!response.ok) {
    let message = `request failed with status ${response.status}`;
    let code: string | undefined;

    try {
      const data = (await response.json()) as { error?: string; message?: string };
      if (typeof data.error === "string" && data.error) {
        code = data.error;
        message = data.message || data.error;
      } else if (typeof data.message === "string" && data.message) {
        message = data.message;
      }
    } catch {
      // Keep the default error when the response body is not JSON.
    }

    throw new HTTPError(message, response.status, code);
  }

  return (await response.json()) as T;
}
