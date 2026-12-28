import { LayoutGrid, Settings } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Link, NavLink } from "react-router-dom";
import { ConnectionIndicator } from "./ConnectionIndicator";

export function Header() {
  const { t } = useTranslation();

  return (
    <header className="sticky top-0 z-10 border-b border-border bg-surface">
      <div className="mx-auto flex h-16 w-full max-w-screen-2xl items-center justify-between gap-4 px-4 sm:px-6">
        <Link to="/" className="flex shrink-0 items-center gap-3 rounded-lg">
          <div className="flex size-10 items-center justify-center rounded-xl bg-primary text-primary-foreground">
            <LayoutGrid size={22} />
          </div>
          <span className="text-xl font-bold tracking-tight">DeckHub</span>
        </Link>
        <div className="flex items-center gap-3 sm:gap-5">
          <ConnectionIndicator />
          <NavLink
            to="/settings"
            aria-label={t("common.settings")}
            title={t("common.settings")}
            className={({ isActive }) =>
              `flex size-11 items-center justify-center rounded-lg border transition-colors ${
                isActive
                  ? "border-primary bg-primary text-primary-foreground"
                  : "border-border bg-surface text-muted hover:bg-surface-hover hover:text-foreground"
              }`
            }
          >
            <Settings size={22} />
          </NavLink>
        </div>
      </div>
    </header>
  );
}
