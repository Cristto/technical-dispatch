import { color } from './status';

export function StatusBadge({ value }: { value: string }) {
  return (
    <span
      className="rounded px-2 py-1 text-[10px] font-semibold"
      style={{ color: color(value), background: color(value) + '20' }}
    >
      {value}
    </span>
  );
}
