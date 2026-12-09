export type Technician = {
  id: string;
  name: string;
  latitude: number;
  longitude: number;
  status: 'AVAILABLE' | 'BUSY' | 'UNAVAILABLE';
  accepting_jobs: boolean;
};
