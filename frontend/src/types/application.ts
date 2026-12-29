export interface Application {
  id: string;
  name: string;
  description?: string;
  categories: string[];
  iconUrl?: string;
}

export interface ApplicationsResponse {
  applications: Application[];
}
