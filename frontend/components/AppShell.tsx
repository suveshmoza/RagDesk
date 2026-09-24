'use client';

import { FilesIcon, LayoutDashboardIcon, MessageSquareIcon } from 'lucide-react';
import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';

import { AppSidebar } from '@/components/app-sidebar';
import type { NavMainItem } from '@/components/nav-main';
import { Button } from '@/components/ui/button';
import { Separator } from '@/components/ui/separator';
import { SidebarInset, SidebarProvider, SidebarTrigger } from '@/components/ui/sidebar';
import { Skeleton } from '@/components/ui/skeleton';
import type { User } from '@/lib/api';
import { useAuth } from '@/lib/auth-context';

type NavItem = NavMainItem & { roles: readonly User['role'][] };

const NAV: readonly NavItem[] = [
  { title: 'Chat', url: '/', icon: MessageSquareIcon, roles: ['admin', 'member'] },
  { title: 'Documents', url: '/admin/ingest', icon: FilesIcon, roles: ['admin'] },
  { title: 'Dashboard', url: '/dashboard', icon: LayoutDashboardIcon, roles: ['admin', 'member'] },
];

function isActive(pathname: string, url: string): boolean {
  return url === '/' ? pathname === '/' : pathname.startsWith(url);
}

function allows(item: NavItem, role: User['role']): boolean {
  return item.roles.some((allowed) => allowed === role);
}

function displayName(email: string): string {
  const local = email.split('@')[0] ?? email;
  return local.length > 0 ? local : email;
}

export function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  if (pathname === '/login') {
    return children;
  }
  return <AppFrame pathname={pathname}>{children}</AppFrame>;
}

function AppFrame({ pathname, children }: { pathname: string; children: React.ReactNode }) {
  const router = useRouter();
  const { user, org, loading, logout } = useAuth();
  const items = user
    ? NAV.filter((item) => allows(item, user.role))
    : NAV.filter((item) => item.url === '/');
  const current = NAV.find((item) => isActive(pathname, item.url));

  async function onLogout() {
    await logout();
    router.push('/login');
  }

  return (
    <SidebarProvider>
      <a
        href='#main'
        className='sr-only focus:not-sr-only focus:absolute focus:left-4 focus:top-4 focus:z-50'
      >
        <Button
          variant='secondary'
          size='sm'
        >
          Skip to content
        </Button>
      </a>
      <AppSidebar
        team={{
          name: org?.name ?? 'RagDesk',
          plan: user ? user.role : 'Sign in',
        }}
        items={items}
        user={
          user
            ? {
                name: displayName(user.email),
                email: user.email,
              }
            : null
        }
        onLogout={() => void onLogout()}
      />
      <SidebarInset>
        <header className='flex h-14 shrink-0 items-center gap-2 border-b px-4'>
          <SidebarTrigger className='-ml-1' />
          <Separator
            orientation='vertical'
            className='mr-2 data-[orientation=vertical]:h-4'
          />
          <span className='text-sm font-medium'>{current?.title ?? 'RagDesk'}</span>
          <div className='ml-auto'>
            {loading ? (
              <Skeleton className='h-8 w-24' />
            ) : user ? null : (
              <Button
                variant='outline'
                size='sm'
                nativeButton={false}
                render={<Link href='/login' />}
              >
                Sign in
              </Button>
            )}
          </div>
        </header>
        <main
          id='main'
          className='flex flex-1 flex-col gap-6 p-4 md:p-6'
        >
          {children}
        </main>
        <footer className='border-t px-4 py-3 text-xs text-muted-foreground'>
          Self-hostable RAG support bot · MIT
        </footer>
      </SidebarInset>
    </SidebarProvider>
  );
}
