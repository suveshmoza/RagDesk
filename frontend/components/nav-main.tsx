'use client';

import type { LucideIcon } from 'lucide-react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';

import {
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from '@/components/ui/sidebar';

export type NavMainItem = {
  title: string;
  url: string;
  icon: LucideIcon;
};

export function pathActive(pathname: string, url: string): boolean {
  return url === '/' ? pathname === '/' : pathname.startsWith(url);
}

const ITEM =
  'relative h-auto gap-3 rounded-xl px-3 py-2.5 font-medium text-mute hover:bg-hover hover:text-ink data-active:bg-surf data-active:font-semibold data-active:text-ink data-active:shadow-nav-active data-active:before:absolute data-active:before:inset-y-2.5 data-active:before:-left-1.5 data-active:before:w-1 data-active:before:rounded-full data-active:before:bg-pri data-active:[&_svg]:text-pri [&_svg]:size-4.5!';

export function NavMain({ items }: { items: readonly NavMainItem[] }) {
  const pathname = usePathname();
  const { setOpenMobile } = useSidebar();

  return (
    <SidebarGroup className='p-0'>
      <SidebarGroupLabel className='h-auto px-3 pb-2 text-xs font-semibold text-mute'>
        Platform
      </SidebarGroupLabel>
      <SidebarGroupContent>
        <nav aria-label='Primary'>
          <SidebarMenu className='gap-0.5'>
            {items.map((item) => {
              const active = pathActive(pathname, item.url);
              return (
                <SidebarMenuItem key={item.url}>
                  <SidebarMenuButton
                    render={
                      <Link
                        href={item.url}
                        onClick={() => setOpenMobile(false)}
                      />
                    }
                    isActive={active}
                    aria-current={active ? 'page' : undefined}
                    className={ITEM}
                  >
                    <item.icon
                      aria-hidden
                      strokeWidth={1.7}
                    />
                    <span>{item.title}</span>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              );
            })}
          </SidebarMenu>
        </nav>
      </SidebarGroupContent>
    </SidebarGroup>
  );
}
