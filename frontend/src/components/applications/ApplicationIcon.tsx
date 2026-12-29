import { useState } from "react";
import { AppWindow } from "lucide-react";

interface ApplicationIconProps {
  iconUrl?: string;
}

export function ApplicationIcon({ iconUrl }: ApplicationIconProps) {
  const [failedUrl, setFailedUrl] = useState<string>();
  const hasIcon = Boolean(iconUrl && iconUrl !== failedUrl);
  return (
    <div
      className="flex size-16 shrink-0 items-center justify-center"
      aria-hidden="true"
    >
      {hasIcon ? (
        <img
          src={iconUrl}
          alt=""
          loading="lazy"
          decoding="async"
          draggable={false}
          onError={() => setFailedUrl(iconUrl)}
          className="size-full object-contain"
        />
      ) : (
        <AppWindow className="size-10 text-muted" />
      )}
    </div>
  );
}
