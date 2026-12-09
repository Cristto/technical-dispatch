import type { Job } from '../types';
import { DataTable } from '../../../shared/DataTable';
import { Panel } from '../../../shared/Panel';
import { StatusBadge } from '../../../shared/StatusBadge';
import { short } from '../../../shared/status';

export function JobTable({ items }: { items: Job[] }) {
  return (
    <Panel title={`Jobs (${items.length})`}>
      <DataTable
        headers={['ID', 'Required technicians', 'Status']}
        rows={items.map((j) => [
          short(j.id),
          j.required_technicians,
          <StatusBadge value={j.status} />,
        ])}
      />
    </Panel>
  );
}
