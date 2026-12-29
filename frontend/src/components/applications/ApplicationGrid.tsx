import type { Application } from "../../types/application";
import { ApplicationCard } from "./ApplicationCard";

interface ApplicationGridProps {
  applications: Application[];
}

export function ApplicationGrid({ applications }: ApplicationGridProps) {
  return (
    <ul
      role="list"
      className="grid grid-cols-[repeat(auto-fill,minmax(120px,1fr))] gap-3 sm:gap-4"
    >
      {applications.map((application) => (
        <ApplicationCard key={application.id} application={application} />
      ))}
    </ul>
  );
}
