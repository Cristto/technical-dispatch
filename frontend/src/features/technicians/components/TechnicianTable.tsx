import type { Technician } from '../types';
import { DataTable } from '../../../shared/DataTable';
import { Panel } from '../../../shared/Panel';
import { StatusBadge } from '../../../shared/StatusBadge';
import { short } from '../../../shared/status';

export function TechnicianTable({ items }: { items: Technician[] }) {
  return (
    <Panel title={`Technicians (${items.length})`}>
      <DataTable
        headers={['ID', 'Name', 'Status', 'Accepts jobs']}
        rows={items.map((t) => [
          short(t.id),
          t.name,
          <StatusBadge value={t.status} />,
          t.accepting_jobs ? 'Yes' : 'No',
        ])}
      />
    </Panel>
  );
}
