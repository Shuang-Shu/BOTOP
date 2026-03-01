import { Navigate, Route, Routes, useLocation } from "react-router-dom";
import { AssessmentPage } from "@/features/goals/components/AssessmentPage";
import { GoalPage } from "@/features/goals/components/GoalPage";
import { GoalReportPage } from "@/features/goals/components/GoalReportPage";
import { SettingsPage } from "@/features/goals/components/SettingsPage";
import { AppTopBar } from "@/shared/components/AppTopBar";

export function App() {
  const location = useLocation();
  const topBar = getTopBarMeta(location.pathname);

  return (
    <>
      <AppTopBar title={topBar.title} subtitle={topBar.subtitle} fallbackTo={topBar.fallbackTo} />
      <Routes>
        <Route path="/goals" element={<GoalPage />} />
        <Route path="/goals/:goalId/report" element={<GoalReportPage />} />
        <Route path="/assessments/:sessionId" element={<AssessmentPage />} />
        <Route path="/settings" element={<SettingsPage />} />
        <Route path="*" element={<Navigate to="/goals" replace />} />
      </Routes>
    </>
  );
}

function getTopBarMeta(pathname: string) {
  if (pathname.startsWith("/assessments/")) {
    return {
      title: "基线测评",
      subtitle: "统一顶栏返回入口",
      fallbackTo: "/goals"
    };
  }
  if (pathname.startsWith("/goals/") && pathname.endsWith("/report")) {
    return {
      title: "领域报告",
      subtitle: "按 domain 查看当前水平与历史评测",
      fallbackTo: "/goals"
    };
  }
  if (pathname === "/settings") {
    return {
      title: "模型设置",
      subtitle: "统一顶栏返回入口",
      fallbackTo: "/goals"
    };
  }
  return {
    title: "目标设定",
    subtitle: "统一顶栏返回入口",
    fallbackTo: "/goals"
  };
}
