import type { Assignment } from '../../assignments/types';
import { Panel } from '../../../shared/Panel';
import { color, short } from '../../../shared/status';

export function EventList({ items }: { items: Assignment[] }) {
  const events = items
    .flatMap((a) => [
      {
        id: a.id + 'a',
        time: a.assigned_at,
        status: 'ACTIVE',
        text: `${short(a.technician_id)} → ${short(a.job_id)}`,
      },
      ...(a.released_at
        ? [
            {
              id: a.id + 'r',
              time: a.released_at,
              status: a.release_reason ?? 'RELEASED',
              text: `${short(a.technician_id)} · ${short(a.job_id)}`,
            },
          ]
        : []),
    ])
    .sort((a, b) => b.time.localeCompare(a.time))
    .slice(0, 20);

  return (
    <Panel title="Recent activity">
      <p className="px-4 pt-3 text-xs text-slate-400">Based on assignment history</p>
      <div className="max-h-[440px] overflow-auto p-4">
        {events.map((e) => (
          <div key={e.id} className="border-b border-slate-800 py-3 text-xs">
            <div className="flex justify-between gap-2">
              <b style={{ color: color(e.status) }}>{e.status}</b>
              <span className="text-slate-400">{new Date(e.time).toLocaleTimeString()}</span>
            </div>
            <p className="mt-1 text-slate-300">{e.text}</p>
          </div>
        ))}
        {!events.length && <p className="text-slate-400">No activity</p>}
      </div>
    </Panel>
  );
}
