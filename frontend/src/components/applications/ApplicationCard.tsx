import type { Application } from "../../types/application";
import { ApplicationIcon } from "./ApplicationIcon";

interface ApplicationCardProps {
  application: Application;
}

export function ApplicationCard({ application }: ApplicationCardProps) {
  return (
    <li className="flex min-h-36 min-w-0 flex-col items-center justify-center gap-3 rounded-xl border border-border bg-surface p-3 text-center">
      <ApplicationIcon iconUrl={application.iconUrl} />
      <span
        className="line-clamp-2 w-full wrap-break-word text-sm font-medium text-foreground"
        title={application.name}
      >
        {application.name}
      </span>
    </li>
  );
}
