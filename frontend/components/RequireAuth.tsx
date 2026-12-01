'use client';

import { usePathname, useRouter } from 'next/navigation';
import { useEffect } from 'react';

import { Spinner } from '@/components/ui/spinner';
import { useAuth } from '@/lib/auth-context';

/** Redirect anonymous users to /login?next=… (no open redirects). */
export function RequireAuth({ children }: { children: React.ReactNode }) {
  const { user, loading } = useAuth();
  const router = useRouter();
  const pathname = usePathname();

  useEffect(() => {
    if (loading) return;
    if (!user) {
      const next = pathname.startsWith('/') && !pathname.startsWith('//') ? pathname : '/';
      router.replace(`/login?next=${encodeURIComponent(next)}`);
    }
  }, [loading, user, router, pathname]);

  if (loading) {
    return (
      <p className='flex items-center gap-2 text-sm text-muted-foreground'>
        <Spinner />
        Checking session…
      </p>
    );
  }
  if (!user) {
    return null;
  }
  return <>{children}</>;
}

export function RequireAdmin({ children }: { children: React.ReactNode }) {
  const { user, loading } = useAuth();
  const router = useRouter();
  const pathname = usePathname();

  useEffect(() => {
    if (loading) return;
    if (!user) {
      const next = pathname.startsWith('/') && !pathname.startsWith('//') ? pathname : '/';
      router.replace(`/login?next=${encodeURIComponent(next)}`);
      return;
    }
    if (user.role !== 'admin') {
      router.replace('/forbidden');
    }
  }, [loading, user, router, pathname]);

  if (loading || !user || user.role !== 'admin') {
    return (
      <p className='flex items-center gap-2 text-sm text-muted-foreground'>
        <Spinner />
      </p>
    );
  }
  return <>{children}</>;
}
