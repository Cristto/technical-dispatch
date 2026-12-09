import type { Assignment } from '../types';
import { DataTable } from '../../../shared/DataTable';
import { Panel } from '../../../shared/Panel';
import { StatusBadge } from '../../../shared/StatusBadge';
import { short } from '../../../shared/status';
import { useUI } from '../../../app/store';

export function AssignmentTable({ items }: { items: Assignment[] }) {
  const { showHistory, toggleHistory } = useUI();
  const visible = showHistory ? items : items.filter((a) => a.released_at === null);

  return (
    <Panel title={`Assignments (${visible.length})`}>
      <label className="flex gap-2 px-3 py-2 text-xs text-slate-300">
        <input type="checkbox" checked={showHistory} onChange={toggleHistory} /> Include history
      </label>
      <DataTable
        headers={['Job', 'Technician', 'Status']}
        rows={visible.map((a) => [
          short(a.job_id),
          short(a.technician_id),
          <StatusBadge value={a.release_reason ?? 'ACTIVE'} />,
        ])}
      />
    </Panel>
  );
}
