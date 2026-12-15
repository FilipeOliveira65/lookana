export interface ServiceReturn {
  id: number;
  name: string;
  dns: string;
  last_time_offline: string | null;
  last_checked_at: string | null;
}