import type { ReactNode } from 'react';

import { cn } from '@/lib/utils';

export function Track({
  value,
  fill = 'bg-pri',
  className,
}: {
  value: number;
  fill?: string;
  className?: string;
}) {
  const width = `${Math.round(Math.min(1, Math.max(0, value)) * 100)}%`;
  return (
    <span
      aria-hidden
      className={cn('block h-1.5 min-w-15 flex-1 overflow-hidden rounded-full bg-line', className)}
    >
      <span
        className={cn('block h-full rounded-full', fill)}
        style={{ width }}
      />
    </span>
  );
}

export function CardHead({
  id,
  title,
  description,
  children,
}: {
  id?: string;
  title: string;
  description?: ReactNode;
  children?: ReactNode;
}) {
  return (
    <div className='mb-4 flex items-start justify-between gap-3 *:last:not-first:shrink-0'>
      <div className='min-w-0'>
        <h2
          id={id}
          className='font-heading text-card-title font-semibold'
        >
          {title}
        </h2>
        {description ? <p className='mt-0.75 text-meta text-mute'>{description}</p> : null}
      </div>
      {children}
    </div>
  );
}

export function Swatch({ className }: { className: string }) {
  return (
    <span
      aria-hidden
      className={cn('size-2.5 shrink-0 rounded-[3px]', className)}
    />
  );
}
