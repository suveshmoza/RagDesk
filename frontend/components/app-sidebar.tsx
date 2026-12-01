'use client';

import { BrandLogo } from '@/components/brand-logo';
import { NavMain, type NavMainItem } from '@/components/nav-main';
import { NavUser } from '@/components/nav-user';
import { SidebarContent, SidebarFooter, SidebarHeader } from '@/components/ui/sidebar';

export function AppSidebar({
  items,
  user,
  onLogout,
}: {
  items: readonly NavMainItem[];
  user: {
    name: string;
    email: string;
  } | null;
  onLogout: () => void;
}) {
  return (
    <>
      <SidebarHeader className='px-2.5 pt-1 pb-6.5'>
        <BrandLogo withWordmark />
      </SidebarHeader>
      <SidebarContent className='px-1.5'>
        <NavMain items={items} />
      </SidebarContent>
      {user ? (
        <SidebarFooter className='px-1.5 pt-4'>
          <NavUser
            user={user}
            onLogout={onLogout}
          />
        </SidebarFooter>
      ) : null}
    </>
  );
}
