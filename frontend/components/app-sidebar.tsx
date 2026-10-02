'use client';

import { SparkleIcon } from 'lucide-react';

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
        <div className='flex items-center gap-2.5 font-heading text-[19px] font-bold text-ink'>
          <span
            aria-hidden
            className='grid size-8 place-items-center rounded-[10px] bg-grad-logo text-on-grad'
          >
            <SparkleIcon
              strokeWidth={1.7}
              className='size-4'
            />
          </span>
          RagDesk
        </div>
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
