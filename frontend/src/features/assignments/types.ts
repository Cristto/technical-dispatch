export type Assignment = {
  id: string;
  job_id: string;
  technician_id: string;
  assigned_at: string;
  released_at: string | null;
  release_reason: string | null;
};
