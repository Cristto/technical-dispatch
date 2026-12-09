import { LayoutDashboard, Users, Briefcase, Link2, Activity, Wrench } from 'lucide-react';
import { useUI, type Page } from './store';

const nav = [
  { name: 'Dashboard', icon: LayoutDashboard },
  { name: 'Technicians', icon: Users },
  { name: 'Jobs', icon: Briefcase },
  { name: 'Assignments', icon: Link2 },
  { name: 'Events', icon: Activity },
] as const;

export function Sidebar() {
  const { page, setPage } = useUI();

  return (
    <aside className="border-b border-slate-800 bg-slate-800 p-4 lg:min-h-screen lg:w-56 lg:border-b-0 lg:border-r">
      <div className="mb-8 flex items-center gap-3 text-lg font-bold">
        <Wrench className="text-teal-400" />
        Technical
        <br />
        Dispatch
      </div>
      <nav className="flex flex-wrap gap-2 lg:flex-col">
        {nav.map(({ name, icon: Icon }) => (
          <button
            key={name}
            onClick={() => setPage(name as Page)}
            className={`flex cursor-pointer items-center gap-3 rounded-lg px-3 py-3 text-left text-sm transition-colors ${page === name ? 'bg-teal-500/15 text-teal-300 hover:bg-teal-500/25' : 'text-slate-400 hover:bg-slate-700'}`}
          >
            <Icon size={18} />
            {name}
          </button>
        ))}
      </nav>
    </aside>
  );
}
