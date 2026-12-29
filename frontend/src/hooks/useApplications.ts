import { useCallback, useEffect, useState } from "react";
import { getApplications } from "../services/applicationService";
import type { Application } from "../types/application";

const REFRESH_INTERVAL = 30_000;
const RETRY_INTERVAL = 10_000;
const REQUEST_TIMEOUT = 8_000;

type ApplicationsStatus = "loading" | "ready" | "error";

interface ApplicationsState {
  applications: Application[];
  status: ApplicationsStatus;
}

export function useApplications() {
  const [state, setState] = useState<ApplicationsState>({
    applications: [],
    status: "loading",
  });
  const [requestVersion, setRequestVersion] = useState(0);
  const refresh = useCallback(() => {
    setState((current) => ({ ...current, status: "loading" }));
    setRequestVersion((current) => current + 1);
  }, []);
  useEffect(() => {
    let active = true;
    let timer: number | undefined;
    let controller: AbortController | undefined;
    async function load() {
      controller = new AbortController();
      const requestController = controller;
      const timeout = window.setTimeout(
        () => requestController.abort(),
        REQUEST_TIMEOUT,
      );
      let interval = REFRESH_INTERVAL;
      try {
        const response = await getApplications(requestController.signal);
        if (active) {
          setState({
            applications: response.applications,
            status: "ready",
          });
        }
      } catch {
        interval = RETRY_INTERVAL;
        if (active) {
          setState((current) => ({ ...current, status: "error" }));
        }
      } finally {
        window.clearTimeout(timeout);
        if (active) {
          timer = window.setTimeout(load, interval);
        }
      }
    }
    void load();
    return () => {
      active = false;
      controller?.abort();
      window.clearTimeout(timer);
    };
  }, [requestVersion]);
  return { ...state, refresh };
}
