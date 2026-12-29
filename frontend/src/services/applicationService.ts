import type { Application, ApplicationsResponse } from "../types/application";

function parseApplication(value: unknown): Application {
  if (typeof value !== "object" || value === null) {
    throw new Error("Invalid application");
  }
  const item = value as Record<string, unknown>;
  const categories = item.categories ?? [];
  if (
    typeof item.id !== "string" ||
    typeof item.name !== "string" ||
    !Array.isArray(categories) ||
    !categories.every((category) => typeof category === "string")
  ) {
    throw new Error("Invalid application data");
  }
  return {
    id: item.id,
    name: item.name,
    categories,
    ...(typeof item.description === "string" && {
      description: item.description,
    }),
    ...(typeof item.iconUrl === "string" && { iconUrl: item.iconUrl }),
  };
}

export async function getApplications(
  signal: AbortSignal,
): Promise<ApplicationsResponse> {
  const response = await fetch("/api/applications", {
    method: "GET",
    cache: "no-store",
    signal,
  });
  if (!response.ok) {
    throw new Error(`Failed to load applications: ${response.status}`);
  }
  const data: unknown = await response.json();
  if (
    typeof data !== "object" ||
    data === null ||
    !("applications" in data) ||
    !Array.isArray(data.applications)
  ) {
    throw new Error("Invalid applications response");
  }
  return {
    applications: data.applications.map(parseApplication),
  };
}
