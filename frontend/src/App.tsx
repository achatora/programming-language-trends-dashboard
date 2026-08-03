import { Navigate, Route, Routes } from "react-router-dom";
import { AppLayout } from "./layouts/AppLayout";
import { AboutDataPage } from "./pages/AboutDataPage";
import { ComparisonPage } from "./pages/ComparisonPage";
import { DashboardPage } from "./pages/DashboardPage";
import { JobDemandPage } from "./pages/JobDemandPage";
import { RankingsPage } from "./pages/RankingsPage";
import { TrendsPage } from "./pages/TrendsPage";

export default function App() {
  return (
    <Routes>
      <Route element={<AppLayout />}>
        <Route index element={<Navigate to="/dashboard" replace />} />
        <Route path="/dashboard" element={<DashboardPage />} />
        <Route path="/trends" element={<TrendsPage />} />
        <Route path="/rankings" element={<RankingsPage />} />
        <Route path="/compare" element={<ComparisonPage />} />
        <Route path="/job-demand" element={<JobDemandPage />} />
        <Route path="/about-data" element={<AboutDataPage />} />
        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Route>
    </Routes>
  );
}
