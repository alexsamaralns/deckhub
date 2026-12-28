import { useEffect, useState } from "react";
import { checkHealth } from "../services/healthService";

export type ConnectionStatus = "connecting" | "online" | "offline";

const CHECK_INTERVAL = 10_000;
const REQUEST_TIMEOUT = 4_000;

export function useConnectionStatus(): ConnectionStatus {
  const [status, setStatus] = useState<ConnectionStatus>("connecting");

  useEffect(() => {
    let active = true;
    let timer: number | undefined;
    let controller: AbortController | undefined;

    async function poll() {
      controller = new AbortController();
      const timeout = window.setTimeout(
        () => controller?.abort(),
        REQUEST_TIMEOUT,
      );

      try {
        const healthy = await checkHealth(controller.signal);
        if (active) setStatus(healthy ? "online" : "offline");
      } catch {
        if (active) setStatus("offline");
      } finally {
        window.clearTimeout(timeout);
        if (active) timer = window.setTimeout(poll, CHECK_INTERVAL);
      }
    }

    void poll();

    return () => {
      active = false;
      window.clearTimeout(timer);
      controller?.abort();
    };
  }, []);

  return status;
}
