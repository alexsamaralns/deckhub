import { LayoutGrid } from "lucide-react";
import { useTranslation } from "react-i18next";

export function DashboardPage() {
  const { t } = useTranslation();

  return (
    <section className="flex w-full flex-col gap-6">
      <header>
        <h1 className="text-2xl font-semibold tracking-tight">
          {t("dashboard.applications")}
        </h1>
      </header>
      <div className="flex min-h-64 flex-col items-center justify-center gap-4 rounded-xl border border-border bg-surface p-6">
        <div className="flex size-16 items-center justify-center rounded-2xl bg-primary/10">
          <LayoutGrid size={32} className="text-primary" />
        </div>
        <p className="text-center text-muted">{t("applications.empty")}</p>
      </div>
    </section>
  );
}
