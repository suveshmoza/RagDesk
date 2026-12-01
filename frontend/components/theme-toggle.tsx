'use client';

import { MoonIcon, SunIcon } from 'lucide-react';
import { useTheme } from 'next-themes';
import { useEffect, useRef, useSyncExternalStore } from 'react';

import { Button } from '@/components/ui/button';

const CROSS_FADE_MS = 350;

const noopSubscribe = () => () => {};

function useHydrated(): boolean {
  return useSyncExternalStore(
    noopSubscribe,
    () => true,
    () => false,
  );
}

export function ThemeToggle({ className }: { className?: string }) {
  const { resolvedTheme, setTheme } = useTheme();
  const hydrated = useHydrated();
  const dark = hydrated && resolvedTheme === 'dark';
  const fadeTimer = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (fadeTimer.current != null) {
        window.clearTimeout(fadeTimer.current);
        fadeTimer.current = null;
      }
      document.documentElement.classList.remove('theme-transition');
    };
  }, []);

  function toggle() {
    const root = document.documentElement;
    if (!window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      root.classList.add('theme-transition');
      if (fadeTimer.current != null) {
        window.clearTimeout(fadeTimer.current);
      }
      fadeTimer.current = window.setTimeout(() => {
        root.classList.remove('theme-transition');
        fadeTimer.current = null;
      }, CROSS_FADE_MS);
    }
    setTheme(dark ? 'light' : 'dark');
  }

  return (
    <Button
      type='button'
      variant='surface'
      size='round'
      aria-label={dark ? 'Switch to light mode' : 'Switch to dark mode'}
      title={dark ? 'Light mode' : 'Dark mode'}
      onClick={toggle}
      className={className}
    >
      {dark ? <SunIcon strokeWidth={1.7} /> : <MoonIcon strokeWidth={1.7} />}
    </Button>
  );
}
