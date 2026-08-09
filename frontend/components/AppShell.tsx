'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useId, useState } from 'react';

const nav = [
  { href: '/', label: 'Chat' },
  { href: '/admin/ingest', label: 'Documents' },
  { href: '/dashboard', label: 'Dashboard' },
] as const;

export function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const [open, setOpen] = useState(false);
  const menuId = useId();

  return (
    <div className='flex min-h-full flex-col'>
      <a
        href='#main'
        className='sr-only focus:not-sr-only focus:absolute focus:left-4 focus:top-4 focus:z-50 focus:rounded focus:bg-white focus:px-3 focus:py-2'
      >
        Skip to content
      </a>
      <header className='border-b border-line/60 bg-panel backdrop-blur-md'>
        <div className='mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-4 sm:px-6'>
          <Link
            href='/'
            className='font-[family-name:var(--font-display)] text-2xl tracking-tight text-ink no-underline'
          >
            RagDesk
          </Link>

          <button
            type='button'
            className='inline-flex items-center rounded border border-line bg-white/70 px-3 py-2 text-sm text-ink md:hidden'
            aria-expanded={open}
            aria-controls={menuId}
            onClick={() => setOpen((v) => !v)}
          >
            Menu
          </button>

          <nav
            aria-label='Primary'
            className='hidden md:block'
          >
            <ul className='flex items-center gap-6'>
              {nav.map((item) => {
                const active =
                  item.href === '/' ? pathname === '/' : pathname.startsWith(item.href);
                return (
                  <li key={item.href}>
                    <Link
                      href={item.href}
                      className={
                        active
                          ? 'font-semibold text-signal-ink no-underline'
                          : 'text-ink-muted no-underline hover:text-ink'
                      }
                      aria-current={active ? 'page' : undefined}
                    >
                      {item.label}
                    </Link>
                  </li>
                );
              })}
            </ul>
          </nav>
        </div>

        {open ? (
          <nav
            id={menuId}
            aria-label='Mobile primary'
            className='border-t border-line/60 md:hidden'
          >
            <ul className='mx-auto flex max-w-6xl flex-col px-4 py-2 sm:px-6'>
              {nav.map((item) => {
                const active =
                  item.href === '/' ? pathname === '/' : pathname.startsWith(item.href);
                return (
                  <li key={item.href}>
                    <Link
                      href={item.href}
                      className='block py-3 text-ink no-underline'
                      aria-current={active ? 'page' : undefined}
                      onClick={() => setOpen(false)}
                    >
                      {item.label}
                    </Link>
                  </li>
                );
              })}
            </ul>
          </nav>
        ) : null}
      </header>

      <main
        id='main'
        className='mx-auto w-full max-w-6xl flex-1 px-4 py-10 sm:px-6'
      >
        {children}
      </main>

      <footer className='border-t border-line/50 px-4 py-6 text-sm text-ink-muted sm:px-6'>
        <div className='mx-auto max-w-6xl'>Self-hostable RAG support bot · MIT</div>
      </footer>
    </div>
  );
}
