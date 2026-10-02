'use client';

import { ChevronsUpDownIcon, LogOutIcon } from 'lucide-react';

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';

export function NavUser({
  user,
  onLogout,
}: {
  user: {
    name: string;
    email: string;
  };
  onLogout: () => void;
}) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        aria-label={`Account: ${user.email}`}
        className='flex w-full items-center gap-2.5 rounded-input bg-surf p-2.5 text-left hover:bg-hover data-popup-open:bg-hover'
      >
        <span
          aria-hidden
          className='grid size-8.5 shrink-0 place-items-center rounded-full bg-grad-avatar font-bold text-on-grad'
        >
          {user.name.slice(0, 1).toUpperCase()}
        </span>
        <span className='min-w-0 flex-1'>
          <b className='block truncate font-semibold'>{user.name}</b>
          <small className='block truncate text-xs leading-tight text-mute'>{user.email}</small>
        </span>
        <ChevronsUpDownIcon
          aria-hidden
          className='size-4 shrink-0 text-mute'
        />
      </DropdownMenuTrigger>
      <DropdownMenuContent
        side='top'
        align='start'
        sideOffset={6}
        className='w-(--anchor-width) min-w-48 flex flex-col gap-1'
      >
        <DropdownMenuItem
          onClick={onLogout}
          className='h-8 px-2.5'
        >
          <LogOutIcon />
          Sign out
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
