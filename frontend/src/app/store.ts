import { create } from 'zustand';

export type Page = 'Dashboard' | 'Technicians' | 'Jobs' | 'Assignments' | 'Events';

export const useUI = create<{
  page: Page;
  setPage: (page: Page) => void;
  showHistory: boolean;
  toggleHistory: () => void;
}>((set) => ({
  page: 'Dashboard',
  setPage: (page) => set({ page }),
  showHistory: false,
  toggleHistory: () => set((s) => ({ showHistory: !s.showHistory })),
}));
