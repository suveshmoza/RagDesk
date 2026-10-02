'use client';

import { createContext, useContext, useState, type ReactNode } from 'react';
import { createPortal } from 'react-dom';

type Slots = { start: HTMLElement | null; actions: HTMLElement | null };

const TopBarContext = createContext<Slots>({ start: null, actions: null });

export function useTopBarSlots() {
  const [start, setStart] = useState<HTMLElement | null>(null);
  const [actions, setActions] = useState<HTMLElement | null>(null);
  return { slots: { start, actions }, setStart, setActions };
}

export function TopBarProvider({ slots, children }: { slots: Slots; children: ReactNode }) {
  return <TopBarContext.Provider value={slots}>{children}</TopBarContext.Provider>;
}

/** Page content placed on the left of the top bar, after the shell's page title. */
export function TopBarStart({ children }: { children: ReactNode }) {
  const { start } = useContext(TopBarContext);
  return start ? createPortal(children, start) : null;
}

/** Page actions placed on the right of the top bar, before the theme toggle. */
export function TopBarActions({ children }: { children: ReactNode }) {
  const { actions } = useContext(TopBarContext);
  return actions ? createPortal(children, actions) : null;
}
