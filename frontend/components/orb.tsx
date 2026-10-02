import type { LucideIcon } from 'lucide-react';

import { cn } from '@/lib/utils';

const SIZES = {
  md: { box: 'size-15 rounded-[20px]', icon: 'size-6.5' },
  lg: { box: 'size-18 rounded-3xl', icon: 'size-7.5' },
} as const;

export function Orb({
  icon: Icon,
  size = 'lg',
  className,
}: {
  icon: LucideIcon;
  size?: keyof typeof SIZES;
  className?: string;
}) {
  return (
    <div
      aria-hidden
      className={cn(
        'grid place-items-center bg-grad-orb text-on-grad shadow-orb',
        SIZES[size].box,
        className,
      )}
    >
      <Icon
        strokeWidth={1.7}
        className={SIZES[size].icon}
      />
    </div>
  );
}
