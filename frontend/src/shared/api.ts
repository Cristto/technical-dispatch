const base = import.meta.env.VITE_API_URL || '/api';

export async function get<T>(path: string): Promise<T> {
  const response = await fetch(`${base}${path}`);
  if (!response.ok) throw new Error(`HTTP ${response.status}: ${path}`);

  return response.json() as Promise<T>;
}
