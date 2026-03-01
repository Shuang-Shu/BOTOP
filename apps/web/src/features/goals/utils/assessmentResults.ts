import type { Baseline, BaselineReport } from "@/features/goals/types/assessment";

export function filterBaselinesByDomain(items: Baseline[] | undefined, domain: string) {
  if (!items) return [];
  return items.filter((item) => item.domain === domain);
}

export function filterBaselineReportsByDomain(items: BaselineReport[] | undefined, domain: string) {
  if (!items) return [];
  return items.filter((item) => item.domain === domain);
}
