import { LoaderCircle, Wifi, WifiOff } from "lucide-react";
import { useTranslation } from "react-i18next";
import {
  useConnectionStatus,
  type ConnectionStatus,
} from "../hooks/useConnectionStatus";

const statusColors: Record<ConnectionStatus, string> = {
  connecting: "text-warning",
  online: "text-success",
  offline: "text-danger",
};

const statusIcons = {
  connecting: LoaderCircle,
  online: Wifi,
  offline: WifiOff,
};

export function ConnectionIndicator() {
  const { t } = useTranslation();
  const status = useConnectionStatus();
  const StatusIcon = statusIcons[status];
  const label = t(`connection.${status}`);

  return (
    <div
      role="status"
      title={label}
      className={`flex shrink-0 items-center gap-2 text-sm font-medium ${statusColors[status]}`}
    >
      <StatusIcon size={18} aria-hidden="true" />
      <span className="sr-only sm:not-sr-only">{label}</span>
    </div>
  );
}
