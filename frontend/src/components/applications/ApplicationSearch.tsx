import { Search } from "lucide-react";
import { useTranslation } from "react-i18next";

interface ApplicationSearchProps {
  value: string;
  onChange: (value: string) => void;
}

export function ApplicationSearch({ value, onChange }: ApplicationSearchProps) {
  const { t } = useTranslation();
  return (
    <label className="relative block w-full sm:max-w-sm">
      <span className="sr-only">{t("applications.search")}</span>
      <Search
        className="pointer-events-none absolute left-3 top-1/2 size-5 -translate-y-1/2 text-muted"
        aria-hidden="true"
      />
      <input
        type="search"
        value={value}
        onChange={(event) => onChange(event.currentTarget.value)}
        placeholder={t("applications.search")}
        autoComplete="off"
        spellCheck={false}
        className="h-11 w-full rounded-lg border border-border bg-surface pl-10 pr-3 text-sm text-foreground outline-none placeholder:text-muted focus-visible:ring-2 focus-visible:ring-primary"
      />
    </label>
  );
}
