export const colors: Record<string, string> = {
  AVAILABLE: '#22c55e',
  BUSY: '#3b82f6',
  UNAVAILABLE: '#ef4444',
  ASSIGNED: '#3b82f6',
  COMPLETED: '#22c55e',
  CANCELLED: '#ef4444',
  PENDING: '#f59e0b',
  IN_PROGRESS: '#a78bfa',
  ACTIVE: '#3b82f6',
  INTERRUPTED: '#ef4444',
};

export const color = (status: string) => colors[status] || '#94a3b8';

export const short = (id: string) => (id.length > 12 ? id.slice(0, 8) : id);
