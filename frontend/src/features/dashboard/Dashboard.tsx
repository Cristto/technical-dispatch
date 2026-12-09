import { Users, Briefcase, Link2 } from 'lucide-react';
import { SummaryCard } from './components/SummaryCard';
import { OperationMap } from '../map/components/OperationMap';
import { EventList } from '../events/components/EventList';
import { TechnicianTable } from '../technicians/components/TechnicianTable';
import { JobTable } from '../jobs/components/JobTable';
import { AssignmentTable } from '../assignments/components/AssignmentTable';
import type { Technician } from '../technicians/types';
import type { Job } from '../jobs/types';
import type { Assignment } from '../assignments/types';

export function Dashboard({
  technicians,
  jobs,
  assignments,
}: {
  technicians: Technician[];
  jobs: Job[];
  assignments: Assignment[];
}) {
  return (
    <div className="space-y-4">
      <div className="grid gap-4 md:grid-cols-3">
        <SummaryCard title="Technicians" icon={Users} values={technicians.map((t) => t.status)} />
        <SummaryCard title="Jobs" icon={Briefcase} values={jobs.map((j) => j.status)} />
        <SummaryCard
          title="Assignments (history)"
          icon={Link2}
          values={assignments.map((a) => a.release_reason ?? 'ACTIVE')}
        />
      </div>
      <div className="grid gap-4 xl:grid-cols-[minmax(0,2.4fr)_minmax(0,1fr)]">
        <OperationMap technicians={technicians} jobs={jobs} assignments={assignments} />
        <EventList items={assignments} />
      </div>
      <div className="grid gap-4 xl:grid-cols-3">
        <TechnicianTable items={technicians} />
        <JobTable items={jobs} />
        <AssignmentTable items={assignments} />
      </div>
    </div>
  );
}
