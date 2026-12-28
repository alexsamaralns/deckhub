import { useState } from "react";
import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";
import {
  useTheme,
  DEFAULT_THEME,
  type ThemePreference,
} from "./hooks/useTheme";
import { MainLayout } from "./layouts/MainLayout";
import { DashboardPage } from "./pages/DashboardPage";
import { SettingsPage } from "./pages/SettingsPage";

export default function App() {
  const [theme, setTheme] = useState<ThemePreference>(DEFAULT_THEME);
  useTheme(theme);

  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<MainLayout />}>
          <Route index element={<DashboardPage />} />
          <Route
            path="settings"
            element={<SettingsPage theme={theme} onThemeChange={setTheme} />}
          />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}
