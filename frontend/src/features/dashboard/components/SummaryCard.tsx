import { color } from '../../../shared/status';
import type { LucideIcon } from 'lucide-react';

export function SummaryCard({
  title,
  values,
  icon: Icon,
}: {
  title: string;
  values: string[];
  icon: LucideIcon;
}) {
  const counts = Object.entries(
    values.reduce<Record<string, number>>((acc, v) => {
      acc[v] = (acc[v] || 0) + 1;

      return acc;
    }, {}),
  );

  return (
    <section className="panel p-4">
      <div className="flex items-center gap-2 text-slate-300">
        <Icon size={18} />
        {title}
      </div>
      <div className="my-2 text-4xl font-semibold">{values.length}</div>
      <div className="mb-3 flex h-2 overflow-hidden rounded bg-slate-800">
        {counts.map(([s, n]) => (
          <div key={s} style={{ width: `${(n / values.length) * 100}%`, background: color(s) }} />
        ))}
      </div>
      {counts.map(([s, n]) => (
        <div key={s} className="flex items-center gap-2 py-1 text-xs">
          <span className="size-2 rounded-full" style={{ background: color(s) }} />
          <span className="flex-1 text-slate-300">{s}</span>
          <b>{n}</b>
          <span className="w-14 text-right text-slate-400">
            {((n / values.length) * 100).toFixed(1)} %
          </span>
        </div>
      ))}
    </section>
  );
}
