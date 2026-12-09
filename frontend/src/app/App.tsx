import { Sidebar } from './Sidebar';
import { useUI } from './store';
import { useTechnicians } from '../features/technicians/api';
import { useJobs } from '../features/jobs/api';
import { useAssignments } from '../features/assignments/api';
import { Dashboard } from '../features/dashboard/Dashboard';
import { TechnicianTable } from '../features/technicians/components/TechnicianTable';
import { JobTable } from '../features/jobs/components/JobTable';
import { AssignmentTable } from '../features/assignments/components/AssignmentTable';
import { EventList } from '../features/events/components/EventList';

export default function App() {
  const page = useUI((s) => s.page);
  const t = useTechnicians(),
    j = useJobs(),
    a = useAssignments();
  const queries = [t, j, a];
  const loading = queries.some((q) => q.isPending);
  const error = queries.find((q) => q.isError)?.error;

  return (
    <div className="min-h-screen lg:flex">
      <Sidebar />
      <main className="min-w-0 flex-1 p-4 lg:p-6">
        <header className="mb-6 flex flex-wrap items-center justify-between gap-3">
          <div>
            <h1 className="text-2xl font-semibold">
              {page === 'Dashboard' ? 'Technical Dispatch Simulator' : page}
            </h1>
            <p className="mt-1 text-sm text-slate-400">
              Monitor technicians, jobs, and assignments
            </p>
          </div>
          <div className="rounded-full border border-teal-700/50 bg-teal-900/30 px-3 py-1.5 text-xs text-teal-300">
            {import.meta.env.VITE_DEMO !== 'false'
              ? '● Demo data'
              : error
                ? 'Connection error'
                : loading
                  ? 'Connecting…'
                  : '● Refreshing every 3 s'}
          </div>
        </header>
        {loading ? (
          <p>Loading…</p>
        ) : error ? (
          <div className="panel p-4 text-red-300">
            {error.message}
            <button className="ml-4 underline" onClick={() => queries.forEach((q) => q.refetch())}>
              Retry
            </button>
          </div>
        ) : page === 'Dashboard' ? (
          <Dashboard technicians={t.data ?? []} jobs={j.data ?? []} assignments={a.data ?? []} />
        ) : page === 'Technicians' ? (
          <TechnicianTable items={t.data ?? []} />
        ) : page === 'Jobs' ? (
          <JobTable items={j.data ?? []} />
        ) : page === 'Assignments' ? (
          <AssignmentTable items={a.data ?? []} />
        ) : (
          <EventList items={a.data ?? []} />
        )}
      </main>
    </div>
  );
}
