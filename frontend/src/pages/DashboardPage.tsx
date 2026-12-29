import { useState } from "react";
import { LayoutGrid, LoaderCircle, RefreshCw } from "lucide-react";
import { useTranslation } from "react-i18next";
import { ApplicationGrid } from "../components/applications/ApplicationGrid";
import { ApplicationSearch } from "../components/applications/ApplicationSearch";
import { Button } from "../components/ui/Button";
import { useApplications } from "../hooks/useApplications";

function normalizeSearch(value: string): string {
  return value.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase().trim();
}

export function DashboardPage() {
  const { t } = useTranslation();
  const { applications, status, refresh } = useApplications();
  const [search, setSearch] = useState("");
  const query = normalizeSearch(search);
  const filteredApplications = applications.filter((application) =>
    normalizeSearch(application.name).includes(query),
  );
  const hasApplications = applications.length > 0;
  const isLoading = status === "loading";
  return (
    <section className="flex w-full flex-col gap-6">
      <header className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">
            {t("dashboard.applications")}
          </h1>
          {(status === "ready" || hasApplications) && (
            <p className="mt-1 text-sm text-muted">
              {t("applications.count", { count: filteredApplications.length })}
            </p>
          )}
        </div>
        <div className="flex w-full items-center gap-2 sm:w-auto sm:min-w-72">
          <ApplicationSearch value={search} onChange={setSearch} />
          <Button
            variant="secondary"
            className="shrink-0"
            onClick={refresh}
            disabled={isLoading}
            title={t("applications.refresh")}
            aria-label={t("applications.refresh")}
          >
            <RefreshCw
              className={`size-5 ${isLoading ? "motion-safe:animate-spin" : ""}`}
              aria-hidden="true"
            />
          </Button>
        </div>
      </header>
      {status === "error" && (
        <div
          role="alert"
          className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-danger/30 bg-danger/5 p-4"
        >
          <p className="text-sm text-danger">{t("applications.loadError")}</p>
          <Button variant="secondary" size="sm" onClick={refresh}>
            {t("applications.retry")}
          </Button>
        </div>
      )}
      {isLoading && !hasApplications && (
        <div
          role="status"
          className="flex min-h-64 flex-col items-center justify-center gap-4 rounded-xl border border-border bg-surface p-6"
        >
          <LoaderCircle
            className="size-8 text-primary motion-safe:animate-spin"
            aria-hidden="true"
          />
          <p className="text-sm text-muted">{t("common.loading")}</p>
        </div>
      )}
      {filteredApplications.length > 0 && (
        <ApplicationGrid applications={filteredApplications} />
      )}
      {filteredApplications.length === 0 &&
        (status === "ready" || hasApplications) && (
          <div className="flex min-h-64 flex-col items-center justify-center gap-4 rounded-xl border border-border bg-surface p-6">
            <div className="flex size-16 items-center justify-center rounded-2xl bg-primary/10">
              <LayoutGrid size={32} className="text-primary" />
            </div>
            <p className="text-center text-muted">
              {t(
                hasApplications
                  ? "applications.noResults"
                  : "applications.empty",
              )}
            </p>
          </div>
        )}
    </section>
  );
}
