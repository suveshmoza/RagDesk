'use client';

import {
  FileIcon,
  LayoutDashboardIcon,
  MenuIcon,
  MessageCircleIcon,
  Code2Icon,
} from 'lucide-react';
import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';

import { AppSidebar } from '@/components/app-sidebar';
import { type NavMainItem } from '@/components/nav-main';
import { ThemeToggle } from '@/components/theme-toggle';
import { TopBarProvider, useTopBarSlots } from '@/components/top-bar';
import { Button } from '@/components/ui/button';
import { Sidebar, SidebarInset, SidebarProvider, useSidebar } from '@/components/ui/sidebar';
import { Skeleton } from '@/components/ui/skeleton';
import type { User } from '@/lib/api';
import { useAuth } from '@/lib/auth-context';

type NavItem = NavMainItem & {
  roles: readonly User['role'][];
};

const NAV: readonly NavItem[] = [
  {
    title: 'Chat',
    url: '/',
    icon: MessageCircleIcon,
    roles: ['admin', 'member'],
  },
  {
    title: 'Documents',
    url: '/admin/documents',
    icon: FileIcon,
    roles: ['admin'],
  },
  {
    title: 'Embed',
    url: '/admin/embed',
    icon: Code2Icon,
    roles: ['admin'],
  },
  { title: 'Dashboard', url: '/dashboard', icon: LayoutDashboardIcon, roles: ['admin', 'member'] },
];

function allows(item: NavItem, role: User['role']): boolean {
  return item.roles.some((allowed) => allowed === role);
}

function displayName(email: string): string {
  const local = email.split('@')[0] ?? email;
  return local.length > 0 ? local : email;
}

export function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  if (pathname === '/login' || pathname === '/embed' || pathname.startsWith('/embed/')) {
    return children;
  }
  return <AppFrame>{children}</AppFrame>;
}

function AppFrame({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const { user, loading, logout } = useAuth();
  const { slots, setStart, setActions } = useTopBarSlots();

  const items = user
    ? NAV.filter((item) => allows(item, user.role))
    : NAV.filter((item) => item.url === '/');
  const sidebarUser = user ? { name: displayName(user.email), email: user.email } : null;

  async function onLogout() {
    await logout();
    router.push('/login');
  }

  return (
    <TopBarProvider slots={slots}>
      <a
        href='#main'
        className='sr-only rounded-full bg-surf px-4 py-2 font-medium shadow-pop focus:not-sr-only focus:fixed focus:top-4 focus:left-4 focus:z-50'
      >
        Skip to content
      </a>
      <SidebarProvider className='gap-2 bg-shell p-3 has-data-[layout=fill]:h-dvh has-data-[layout=fill]:overflow-hidden max-nav:p-2.5'>
        <Sidebar>
          <AppSidebar
            items={items}
            user={sidebarUser}
            onLogout={() => void onLogout()}
          />
        </Sidebar>
        <SidebarInset
          id='main'
          className='min-h-0 bg-transparent'
        >
          <ShellHeader
            loading={loading}
            signedIn={user !== null}
            setStart={setStart}
            setActions={setActions}
          />
          <div className='flex min-h-0 min-w-0 flex-1 flex-col'>{children}</div>
        </SidebarInset>
      </SidebarProvider>
    </TopBarProvider>
  );
}

function ShellHeader({
  loading,
  signedIn,
  setStart,
  setActions,
}: {
  loading: boolean;
  signedIn: boolean;
  setStart: (node: HTMLElement | null) => void;
  setActions: (node: HTMLElement | null) => void;
}) {
  const { openMobile, toggleSidebar } = useSidebar();

  return (
    <header className='flex min-h-15 items-center gap-2.5 px-1.5 pt-1.5 pb-3.5'>
      <Button
        variant='surface'
        size='round'
        className='nav:hidden'
        aria-label='Open menu'
        aria-expanded={openMobile}
        onClick={toggleSidebar}
      >
        <MenuIcon strokeWidth={1.7} />
      </Button>
      <div
        ref={setStart}
        className='contents'
      />
      <span className='flex-1' />
      <div
        ref={setActions}
        className='contents'
      />
      {loading ? (
        <Skeleton className='h-10 w-24 rounded-full' />
      ) : signedIn ? null : (
        <Button
          variant='surface'
          size='pill'
          nativeButton={false}
          render={<Link href='/login' />}
        >
          Sign in
        </Button>
      )}
      <ThemeToggle />
    </header>
  );
}
