import type { ReactNode } from 'react';

export function Panel({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="panel min-w-0">
      <h2 className="border-b border-slate-800 px-4 py-3 font-semibold">{title}</h2>
      {children}
    </section>
  );
}
