import { afterEach, describe, expect, test, vi } from "vitest";
import { deleteBaselineReport } from "@/features/goals/api/assessmentApi";

describe("assessmentApi", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  test("deleteBaselineReport uses DELETE baseline report endpoint", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ deleted: true, sessionId: "session-1" })
    });
    vi.stubGlobal("fetch", fetchMock);

    const result = await deleteBaselineReport("session-1");

    expect(fetchMock).toHaveBeenCalledWith(
      "http://localhost:24657/api/v1/baseline-reports/session-1",
      expect.objectContaining({
        method: "DELETE"
      })
    );
    expect(result).toEqual({ deleted: true, sessionId: "session-1" });
  });
});
