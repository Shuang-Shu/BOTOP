import { describe, expect, test } from "vitest";
import { filterBaselineReportsByDomain, filterBaselinesByDomain } from "@/features/goals/utils/assessmentResults";

describe("assessment result domain filters", () => {
  test("only keeps baselines of the current domain", () => {
    const items = [
      { userId: "u1", domain: "golang", score: 80, level: "高级·一阶", updatedAt: "2026-03-01T00:00:00Z" },
      { userId: "u1", domain: "react", score: 65, level: "进阶·三阶", updatedAt: "2026-03-01T00:00:00Z" }
    ];

    expect(filterBaselinesByDomain(items, "golang")).toEqual([items[0]]);
  });

  test("only keeps reports of the current domain", () => {
    const items = [
      {
        sessionId: "s1",
        userId: "u1",
        domain: "golang",
        version: "v1",
        generatedAt: "2026-03-01T00:00:00Z",
        updatedAt: "2026-03-01T00:00:00Z",
        overallScore: 0.8,
        overallLevel: "高级·一阶",
        topicCount: 1,
        coverage: 0.8,
        confidence: 0.7,
        topics: []
      },
      {
        sessionId: "s2",
        userId: "u1",
        domain: "react",
        version: "v1",
        generatedAt: "2026-03-01T00:00:00Z",
        updatedAt: "2026-03-01T00:00:00Z",
        overallScore: 0.6,
        overallLevel: "进阶·二阶",
        topicCount: 1,
        coverage: 0.6,
        confidence: 0.6,
        topics: []
      }
    ];

    expect(filterBaselineReportsByDomain(items, "golang")).toEqual([items[0]]);
  });
});
